//! gRPC contract tests against a server wired by hand (di wiring is added in
//! the second half). Amended 2026-12-30: ONE list-only RPC — the single case
//! is a one-element batch.
use base_engine::api::normalization::NormalizationServiceImpl;
use base_engine::application::dispatcher::Dispatcher;
use base_engine::application::normalization::NormalizationUseCase;
use base_engine::di::{build, serve};
use base_engine::domain::ports::AbstractJobStore;
use base_engine::grpc::normalization_service_client::NormalizationServiceClient;
use base_engine::grpc::NormalizeJobsRequest;
use base_engine::infrastructure::grpc_server::start;
use base_engine::infrastructure::in_memory_job_store::InMemoryJobStore;
use base_engine::infrastructure::json_job_parser::JsonJobParser;
use base_engine::settings::config::{EngineSettings, LogLevel};
use base_engine::settings::orchestrator_params::model::ModelSection;
use std::sync::Arc;
use tonic::transport::Channel;
use tonic::Code;

const SAMPLE: &str = include_str!("../samples/job.json");

#[tokio::test]
async fn round_trips_one_job() {
    let dispatcher = Dispatcher::new(NormalizationUseCase::new(
        Arc::new(JsonJobParser),
        Arc::new(InMemoryJobStore::new()),
    ));
    let (addr, _handle) = start("127.0.0.1:0", NormalizationServiceImpl { dispatcher })
        .await
        .unwrap();
    let mut client = NormalizationServiceClient::connect(format!("http://{addr}"))
        .await
        .unwrap();

    let response = client
        .normalize_jobs(NormalizeJobsRequest {
            raw_job_jsons: vec![SAMPLE.to_string()],
        })
        .await
        .unwrap()
        .into_inner();
    assert_eq!(response.jobs.len(), 1);
    let job = &response.jobs[0];
    assert_eq!(job.company, "Example SL");
    assert_eq!(job.position, "Backend Developer");
    assert_eq!(job.location.as_deref(), Some("Vigo"));
    assert_eq!(job.salary.as_deref(), Some("30000-35000 EUR/year"));
    assert_eq!(
        job.required_knowledge,
        vec!["Go".to_string(), "SQL".to_string()]
    );
    assert_eq!(
        job.technologies,
        vec!["Go".to_string(), "PostgreSQL".to_string()]
    );
}

// --- di-wired contract tests (acceptance criteria 2 and 3) ---

// Starts a di-wired server on an ephemeral port and returns the store handle
// (cloned before `serve` consumes the engine) plus a connected client. The
// settings are built directly: the strict schema rejects port 0 in a config
// file (spec §rust_engine, 1-65535), and this test needs an ephemeral bind.
fn test_model_section() -> ModelSection {
    // Port 9 (discard) — never dialed by normalization tests; the model client
    // is constructed by di but unused here.
    ModelSection {
        endpoint: "http://127.0.0.1:9/v1".to_string(),
        ..Default::default()
    }
}

async fn started() -> (
    Arc<dyn AbstractJobStore>,
    NormalizationServiceClient<Channel>,
) {
    let settings = EngineSettings {
        listen: "127.0.0.1:0".to_string(),
        log_level: LogLevel::Info,
    };
    let engine = build(&test_model_section()).unwrap();
    let store: Arc<dyn AbstractJobStore> = Arc::clone(&engine.job_store);
    let (addr, _handle) = serve(engine, &settings).await.unwrap();
    let client = NormalizationServiceClient::connect(format!("http://{addr}"))
        .await
        .unwrap();
    (store, client)
}

#[tokio::test]
async fn worked_example_round_trips_over_grpc() {
    let (_store, mut client) = started().await;
    let response = client
        .normalize_jobs(NormalizeJobsRequest {
            raw_job_jsons: vec![SAMPLE.to_string()],
        })
        .await
        .unwrap()
        .into_inner();
    assert_eq!(response.jobs.len(), 1);
    let job = &response.jobs[0];
    assert_eq!(job.company, "Example SL");
    assert_eq!(job.position, "Backend Developer");
    assert_eq!(job.location.as_deref(), Some("Vigo"));
    assert_eq!(job.salary.as_deref(), Some("30000-35000 EUR/year"));
    assert_eq!(
        job.required_knowledge,
        vec!["Go".to_string(), "SQL".to_string()]
    );
    assert_eq!(
        job.technologies,
        vec!["Go".to_string(), "PostgreSQL".to_string()]
    );
}

#[tokio::test]
async fn batch_is_fail_fast_atomic() {
    let (store, mut client) = started().await;
    let result = client
        .normalize_jobs(NormalizeJobsRequest {
            raw_job_jsons: vec![
                r#"{"company":"Acme","position":"Dev"}"#.into(),
                "{ not json".into(),
                r#"{"company":"Beta","position":"Ops"}"#.into(),
            ],
        })
        .await;
    let status = result.unwrap_err();
    assert_eq!(status.code(), Code::InvalidArgument);
    // No partial results AND no partial store writes.
    assert_eq!(store.len(), 0);
}

#[tokio::test]
async fn batch_results_align_to_input_order_over_grpc() {
    let (_store, mut client) = started().await;
    let response = client
        .normalize_jobs(NormalizeJobsRequest {
            raw_job_jsons: vec![
                r#"{"company":"Acme","position":"Dev"}"#.into(),
                r#"{"company":"Beta","position":"Ops"}"#.into(),
            ],
        })
        .await
        .unwrap()
        .into_inner();
    assert_eq!(response.jobs.len(), 2);
    assert_eq!(response.jobs[0].company, "Acme");
    assert_eq!(response.jobs[1].company, "Beta");
}

#[tokio::test]
async fn empty_batch_returns_empty_response() {
    // Amended contract clause: N=0 succeeds with an empty result.
    let (store, mut client) = started().await;
    let response = client
        .normalize_jobs(NormalizeJobsRequest {
            raw_job_jsons: vec![],
        })
        .await
        .unwrap()
        .into_inner();
    assert_eq!(response.jobs.len(), 0);
    assert_eq!(store.len(), 0);
}

#[tokio::test]
async fn oversized_request_fails_instead_of_buffering() {
    // Review finding 2 (corrected): tonic's server enforces a default 4 MiB
    // received-message frame limit and rejects oversized frames with
    // OUT_OF_RANGE *before* buffering the body — the OOM path is closed by
    // default. This test pins that behavior; portal-scale batches are
    // hundreds of KB.
    let (_store, mut client) = started().await;
    let huge = "x".repeat(17 * 1024 * 1024);
    let result = client
        .normalize_jobs(NormalizeJobsRequest {
            raw_job_jsons: vec![huge],
        })
        .await;
    let status = result.unwrap_err();
    assert_eq!(status.code(), Code::OutOfRange);
}

#[tokio::test]
async fn store_keeps_normalized_record_via_di_port() {
    let (store, mut client) = started().await;
    client
        .normalize_jobs(NormalizeJobsRequest {
            raw_job_jsons: vec![SAMPLE.to_string()],
        })
        .await
        .unwrap();
    let stored = store.get(0).unwrap();
    assert_eq!(stored.company, "Example SL");
    assert_eq!(
        stored.required_knowledge,
        vec!["Go".to_string(), "SQL".to_string()]
    );
}

#[tokio::test]
async fn fixtures_produce_error_status_with_no_payload() {
    let (_store, mut client) = started().await;
    for fixture in [
        "malformed",
        "missing_required",
        "invalid_type",
        "non_object",
    ] {
        let raw = std::fs::read_to_string(format!("tests/fixtures/{fixture}.json")).unwrap();
        let result = client
            .normalize_jobs(NormalizeJobsRequest {
                raw_job_jsons: vec![raw],
            })
            .await;
        let status = result.unwrap_err();
        assert_eq!(status.code(), Code::InvalidArgument, "fixture {fixture}");
        assert_ne!(status.message(), "");
    }
}
