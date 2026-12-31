//! Model-client acceptance tests against the local fake OpenAI-compatible server.
//! No live model/network/strata in this suite (repo no-mocks rule).
#[path = "support/fake_strata.rs"]
pub mod fake_strata;

use base_engine::domain::error::DomainError;
use base_engine::domain::model::completions::CompletionRequest;
use base_engine::domain::model::inference::ReasoningSetting;
use base_engine::domain::model::messages::{Message, MessageRole, ToolCall, ToolDefinition};
use base_engine::infrastructure::model::model_client::StrataModelClient;
use base_engine::settings::orchestrator_params::model::ModelSection;
use base_engine::settings::secret::SecretRef;
use fake_strata::Resp;
use std::time::Duration;

const CANNED: &str = r#"{"id":"c1","object":"chat.completion","created":0,"model":"qwen4","choices":[{"index":0,"message":{"role":"assistant","content":"Hello from strata","refusal":null},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}"#;

fn client_at(url: &str) -> StrataModelClient {
    StrataModelClient::new(url, None, Duration::from_secs(5), Duration::from_millis(10)).unwrap()
}

fn request() -> CompletionRequest {
    CompletionRequest {
        model: "qwen4".into(),
        messages: vec![
            Message {
                role: MessageRole::System,
                content: "sys".into(),
                tool_call_id: None,
                tool_calls: vec![],
            },
            Message {
                role: MessageRole::User,
                content: "hi".into(),
                tool_call_id: None,
                tool_calls: vec![],
            },
        ],
        ..Default::default()
    }
}

#[tokio::test]
async fn successful_completion_yields_content_finish_reason_and_usage() {
    // Acceptance 1.
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());
    let completion = client.complete(request()).await.unwrap();
    assert_eq!(completion.content, "Hello from strata");
    assert_eq!(completion.finish_reason.as_deref(), Some("stop"));
    let usage = completion.usage.expect("usage reported");
    assert_eq!(usage.prompt_tokens, Some(10));
    assert_eq!(usage.completion_tokens, Some(5));
    assert_eq!(usage.total_tokens, Some(15));
    assert_eq!(completion.tool_calls, vec![]);
}

#[tokio::test]
async fn unset_sampling_params_are_absent_as_keys() {
    // Acceptance 4 (first half): unset params are ABSENT as keys, not null.
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());
    client.complete(request()).await.unwrap();
    let captured = fake.last();
    assert_eq!(captured.method, "POST");
    assert_eq!(captured.path, "/v1/chat/completions");
    let body: serde_json::Value = serde_json::from_str(&captured.body).unwrap();
    assert_eq!(body["model"], "qwen4");
    for key in [
        "temperature",
        "top_p",
        "top_k",
        "min_p",
        "presence_penalty",
        "repetition_penalty",
        "reasoning",
        "max_tokens",
        "tools",
    ] {
        assert!(
            body.get(key).is_none(),
            "unset {key} must be absent as a key"
        );
    }
    assert_eq!(body["stream"], false);
    assert_eq!(body["messages"].as_array().unwrap().len(), 2);
    assert_eq!(body["messages"][0]["role"], "system");
    assert_eq!(body["messages"][1]["role"], "user");
}

#[tokio::test]
async fn set_params_go_on_the_wire_and_two_inputs_make_two_bodies() {
    // Acceptance 4 (second half): only SET params on the wire; two different
    // resolved inputs produce two different captured bodies.
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());

    let mut a = request();
    a.sampling.temperature = Some(0.1);
    a.sampling.top_k = Some(40);
    a.max_tokens = Some(50000);
    a.reasoning = Some(ReasoningSetting {
        effort: "medium".into(),
    });
    client.complete(a).await.unwrap();

    let mut b = request();
    b.model = "qwen4-large".into();
    b.sampling.top_p = Some(0.9);
    b.sampling.presence_penalty = Some(-1.5);
    client.complete(b).await.unwrap();

    let captured = fake.captured();
    let body_a: serde_json::Value = serde_json::from_str(&captured[0].body).unwrap();
    let body_b: serde_json::Value = serde_json::from_str(&captured[1].body).unwrap();
    assert_eq!(body_a["temperature"], 0.1);
    assert_eq!(body_a["top_k"], 40);
    assert_eq!(body_a["max_tokens"], 50000);
    // Assumed reasoning wire shape (Step 0 probe): adjust to the confirmed shape.
    assert_eq!(body_a["reasoning"]["effort"], "medium");
    assert!(body_a.get("top_p").is_none());
    assert_eq!(body_b["model"], "qwen4-large");
    assert_eq!(body_b["top_p"], 0.9);
    assert_eq!(body_b["presence_penalty"], -1.5);
    assert!(body_b.get("temperature").is_none());
    assert_ne!(body_a, body_b);
}

// --- error mapping (acceptance 5; acceptance 8's "provably enforced") ---

// Shared assertion helper: every typed error is meaningful and leaks no
// internals (no endpoint host, no paths, no credentials).
fn assert_meaningful_and_clean(err: &DomainError) {
    let text = err.to_string();
    assert_ne!(text, "");
    assert!(
        !text.contains("127.0.0.1"),
        "error must not leak the endpoint: {text}"
    );
}

#[tokio::test]
async fn http_5xx_maps_to_model_unavailable() {
    let fake = fake_strata::start(vec![Resp::status(
        503,
        r#"{"error":{"message":"overloaded"}}"#,
    )]);
    let err = client_at(fake.url()).complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::ModelUnavailable { .. }));
    assert_meaningful_and_clean(&err);
    assert!(err.to_string().contains("503"));
    // sanitized endpoint-error summary (OQ-10)
    assert!(err.to_string().contains("overloaded"));
}

#[tokio::test]
async fn connection_refused_maps_to_model_unavailable() {
    let client = client_at(&fake_strata::closed_url());
    let err = client.complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::ModelUnavailable { .. }));
    assert_meaningful_and_clean(&err);
}

#[tokio::test]
async fn timeout_maps_to_model_timeout_and_is_configurable() {
    // Acceptance 5 (delay case) + acceptance 8: the timeout is a constructor
    // parameter (configurable) and provably enforced (2s fake delay > 200ms).
    let fake = fake_strata::start(vec![Resp::json(CANNED).delayed(2_000)]);
    let client = StrataModelClient::new(
        fake.url(),
        None,
        Duration::from_millis(200),
        Duration::from_millis(10),
    )
    .unwrap();
    let err = client.complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::ModelTimeout { .. }));
    assert_meaningful_and_clean(&err);
}

#[tokio::test]
async fn malformed_body_maps_to_invalid_model_output() {
    let fake = fake_strata::start(vec![Resp::json("{ not json")]);
    let err = client_at(fake.url()).complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::InvalidModelOutput { .. }));
    assert_meaningful_and_clean(&err);
}

#[tokio::test]
async fn missing_required_fields_map_to_invalid_model_output() {
    // 200 + valid JSON but no `choices` (shape validation — settled OQ-7).
    let fake = fake_strata::start(vec![Resp::json(r#"{"id":"x"}"#)]);
    let err = client_at(fake.url()).complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::InvalidModelOutput { .. }));
    assert_meaningful_and_clean(&err);
}

#[tokio::test]
async fn refusal_maps_to_model_refused() {
    // Wire-detection signal: choices[0].message.refusal (the fake mirrors it;
    // strata itself never sends refusal — see the feature-5 ledger probe).
    let canned = r#"{"choices":[{"index":0,"message":{"role":"assistant","content":null,"refusal":"I can't help with that."},"finish_reason":"stop"}]}"#;
    let fake = fake_strata::start(vec![Resp::json(canned)]);
    let err = client_at(fake.url()).complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::ModelRefused { .. }));
    assert!(err.to_string().contains("I can't help with that."));
    assert_meaningful_and_clean(&err);
}

#[tokio::test]
async fn http_429_maps_to_rate_limited_not_refused() {
    // The SETTLED taxonomy: 429 is the fifth first-class error, never folded
    // into model_refused, never a generic INTERNAL.
    let fake = fake_strata::start(vec![Resp::status(
        429,
        r#"{"error":{"message":"slow down"}}"#,
    )]);
    let err = client_at(fake.url()).complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::RateLimited { .. }));
    assert!(!matches!(err, DomainError::ModelRefused { .. }));
    assert_meaningful_and_clean(&err);
}

#[tokio::test]
async fn other_4xx_maps_to_invalid_model_output_with_sanitized_summary() {
    // A non-429 4xx stays OUT of the retryable classes and carries a sanitized
    // endpoint summary so wire mismatches are diagnosable overnight.
    let fake = fake_strata::start(vec![Resp::status(
        400,
        r#"{"error":{"type":"invalid_request_error","message":"top_k out of range"}}"#,
    )]);
    let err = client_at(fake.url()).complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::InvalidModelOutput { .. }));
    assert!(err.to_string().contains("top_k out of range"));
    assert_meaningful_and_clean(&err);
}

// --- bounded retries (OQ-4: only 429/5xx, bounded, typed, no secret leakage) ---

#[tokio::test]
async fn transient_503_then_200_succeeds() {
    let fake = fake_strata::start(vec![Resp::status(503, "{}"), Resp::json(CANNED)]);
    let client = client_at(fake.url());
    let completion = client.complete(request()).await.unwrap();
    assert_eq!(completion.content, "Hello from strata");
    assert_eq!(fake.captured().len(), 2); // retried once, then succeeded
}

#[tokio::test]
async fn retries_are_bounded_and_end_typed() {
    // The queue repeats the last response -> always 429 -> bounded attempts, typed end.
    let fake = fake_strata::start(vec![Resp::status(429, "{}")]);
    let client = client_at(fake.url());
    let err = client.complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::RateLimited { .. }));
    assert_eq!(fake.captured().len(), 3); // 1 attempt + 2 retries — bounded
}

#[tokio::test]
async fn timeouts_are_not_retried() {
    // A timeout is not a 429/5xx status: exactly ONE request reaches the server.
    let fake = fake_strata::start(vec![Resp::json(CANNED).delayed(2_000)]);
    let client = StrataModelClient::new(
        fake.url(),
        None,
        Duration::from_millis(200),
        Duration::from_millis(10),
    )
    .unwrap();
    let err = client.complete(request()).await.unwrap_err();
    assert!(matches!(err, DomainError::ModelTimeout { .. }));
    assert_eq!(fake.captured().len(), 1); // not retried
}

// --- streaming (acceptance 2) + the streaming×tool-call delta-assembly clause ---
use base_engine::domain::ports::AbstractModelClient; // for the port method (stream)

#[tokio::test]
async fn streamed_deltas_concatenate_to_the_canned_content() {
    let frames = [
        r#"{"choices":[{"index":0,"delta":{"content":"Hello"},"finish_reason":null}]}"#,
        r#"{"choices":[{"index":0,"delta":{"content":" from strata"},"finish_reason":null}]}"#,
        r#"{"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}"#,
        "[DONE]",
    ];
    let fake = fake_strata::start(vec![Resp::sse(&frames)]);
    let client = client_at(fake.url());
    let mut deltas: Vec<String> = Vec::new();
    let completion = client
        .stream(request(), &mut |delta| deltas.push(delta))
        .await
        .unwrap();
    // Order + no loss: concatenated deltas equal the canned content; the returned
    // Completion matches the unary contract.
    assert_eq!(deltas.concat(), "Hello from strata");
    assert_eq!(completion.content, "Hello from strata");
    assert_eq!(completion.finish_reason.as_deref(), Some("stop"));
    // The wire body requested streaming (assumed shape — Step 0 probe).
    let body: serde_json::Value = serde_json::from_str(&fake.last().body).unwrap();
    assert_eq!(body["stream"], true);
    assert_eq!(body["stream_options"]["include_usage"], true);
}

#[tokio::test]
async fn tool_call_deltas_assemble_per_index() {
    // The review's unflagged seam: tool-call arguments arrive FRAGMENTED across
    // chunks; assembly per index is part of the streaming contract.
    let frames = [
        r#"{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"get_weather","arguments":""}}]}}]}"#,
        r#"{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"ci"}}]}}]}"#,
        r#"{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"ty\":\"mad\"}"}}]}}]}"#,
        r#"{"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}"#,
        "[DONE]",
    ];
    let fake = fake_strata::start(vec![Resp::sse(&frames)]);
    let client = client_at(fake.url());
    let completion = client.stream(request(), &mut |_| {}).await.unwrap();
    assert_eq!(completion.tool_calls.len(), 1);
    let call = &completion.tool_calls[0];
    assert_eq!(call.id, "call_1");
    assert_eq!(call.function_name, "get_weather");
    // Verbatim fragments concatenated.
    assert_eq!(call.arguments_json, r#"{"city":"mad"}"#);
    assert_eq!(completion.finish_reason.as_deref(), Some("tool_calls"));
}

#[tokio::test]
async fn mid_stream_connection_drop_maps_to_model_unavailable() {
    let frames = [r#"{"choices":[{"index":0,"delta":{"content":"partial"}}]}"#];
    let fake = fake_strata::start(vec![Resp::sse(&frames).close_early()]);
    let client = client_at(fake.url());
    let err = client.stream(request(), &mut |_| {}).await.unwrap_err();
    assert!(matches!(err, DomainError::ModelUnavailable { .. }));
}

#[tokio::test]
async fn malformed_stream_chunk_maps_to_invalid_model_output() {
    let frames = ["{ not json", "[DONE]"];
    let fake = fake_strata::start(vec![Resp::sse(&frames)]);
    let client = client_at(fake.url());
    let err = client.stream(request(), &mut |_| {}).await.unwrap_err();
    assert!(matches!(err, DomainError::InvalidModelOutput { .. }));
}

#[tokio::test]
async fn streaming_path_is_not_retried() {
    // A 503 on the stream path: one request, typed error immediately — partial
    // deltas can never be un-emitted, so the retry loop is unary-only.
    let fake = fake_strata::start(vec![Resp::status(503, "{}")]);
    let client = client_at(fake.url());
    let err = client.stream(request(), &mut |_| {}).await.unwrap_err();
    assert!(matches!(err, DomainError::ModelUnavailable { .. }));
    assert_eq!(fake.captured().len(), 1);
}

// --- tool-calling passthrough (acceptance 3) ---

#[tokio::test]
async fn tools_are_carried_on_the_wire() {
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());
    let mut req = request();
    req.tools = vec![ToolDefinition {
        name: "get_weather".into(),
        description: Some("Weather by city".into()),
        parameters_json:
            r#"{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}"#
                .into(),
    }];
    client.complete(req).await.unwrap();
    let body: serde_json::Value = serde_json::from_str(&fake.last().body).unwrap();
    assert_eq!(body["tools"][0]["type"], "function");
    assert_eq!(body["tools"][0]["function"]["name"], "get_weather");
    assert_eq!(
        body["tools"][0]["function"]["description"],
        "Weather by city"
    );
    // parameters_json is embedded as a JSON object (parsed once, at the wire edge).
    assert_eq!(body["tools"][0]["function"]["parameters"]["type"], "object");
    assert_eq!(
        body["tools"][0]["function"]["parameters"]["required"][0],
        "city"
    );
}

#[tokio::test]
async fn response_tool_calls_surface_verbatim() {
    let canned = r#"{"choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_abc","type":"function","function":{"name":"get_weather","arguments":"{\"city\": \"Madrid\"}"}}]},"finish_reason":"tool_calls"}]}"#;
    let fake = fake_strata::start(vec![Resp::json(canned)]);
    let client = client_at(fake.url());
    let completion = client.complete(request()).await.unwrap();
    assert_eq!(completion.content, ""); // empty/absent content when only tool calls
    assert_eq!(completion.tool_calls.len(), 1);
    let call = &completion.tool_calls[0];
    assert_eq!(call.id, "call_abc");
    assert_eq!(call.function_name, "get_weather");
    // VERBATIM: the exact arguments string, internal whitespace preserved.
    assert_eq!(call.arguments_json, r#"{"city": "Madrid"}"#);
    assert_eq!(completion.finish_reason.as_deref(), Some("tool_calls"));
}

// --- no arbitrary limits (acceptance 7; requirement 6) ---

#[tokio::test]
async fn multi_megabyte_payload_reaches_the_server_intact() {
    // Representative of the 1M-window context: a few MB of message content
    // must pass through UNTRUNCATED.
    let big: String = "offer context ".repeat(200_000); // ~2.8 MB
    let mut req = request();
    req.messages.push(Message {
        role: MessageRole::User,
        content: big.clone(),
        tool_call_id: None,
        tool_calls: vec![],
    });
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());
    client.complete(req).await.unwrap();
    let body: serde_json::Value = serde_json::from_str(&fake.last().body).unwrap();
    let received = body["messages"][2]["content"]
        .as_str()
        .expect("content intact");
    assert_eq!(received.len(), big.len()); // ASCII: byte length == char length
    assert!(received.starts_with("offer context "));
    assert!(received.ends_with("offer context ")); // not truncated at either end
}

#[tokio::test]
async fn max_tokens_50000_is_forwarded_unclamped() {
    // qwen4 serves 50K output; max_tokens is caller-configurable — no
    // client-side ceiling below the endpoint's.
    let mut req = request();
    req.max_tokens = Some(50_000);
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());
    client.complete(req).await.unwrap();
    let body: serde_json::Value = serde_json::from_str(&fake.last().body).unwrap();
    assert_eq!(body["max_tokens"], 50000);
}

// --- owner amendments (2026-12-31): reasoning_content capture + thinking toggle ---

#[tokio::test]
async fn reasoning_content_is_captured() {
    // strata returns the chain-of-thought in a separate `reasoning_content`
    // field (probe-confirmed); the client captures it for observability.
    let canned = r#"{"choices":[{"index":0,"message":{"role":"assistant","content":"391","reasoning_content":"17*23 = 17*20 + 17*3 = 340+51"},"finish_reason":"stop"}]}"#;
    let fake = fake_strata::start(vec![Resp::json(canned)]);
    let client = client_at(fake.url());
    let completion = client.complete(request()).await.unwrap();
    assert_eq!(completion.content, "391");
    assert_eq!(
        completion.reasoning_content.as_deref(),
        Some("17*23 = 17*20 + 17*3 = 340+51")
    );
}

#[tokio::test]
async fn reasoning_content_absent_is_none() {
    // CANNED carries no reasoning_content field -> None.
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());
    let completion = client.complete(request()).await.unwrap();
    assert_eq!(completion.reasoning_content, None);
}

#[tokio::test]
async fn enable_thinking_false_reaches_chat_template_kwargs() {
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());
    let mut req = request();
    req.enable_thinking = Some(false);
    client.complete(req).await.unwrap();
    let body: serde_json::Value = serde_json::from_str(&fake.last().body).unwrap();
    assert_eq!(body["chat_template_kwargs"]["enable_thinking"], false);
}

#[tokio::test]
async fn enable_thinking_unset_is_absent_from_the_wire() {
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());
    client.complete(request()).await.unwrap();
    let body: serde_json::Value = serde_json::from_str(&fake.last().body).unwrap();
    assert!(body.get("chat_template_kwargs").is_none());
}

#[tokio::test]
async fn streamed_reasoning_content_accumulates() {
    // strata streams reasoning_content deltas BEFORE content deltas (probe);
    // the accumulator concatenates reasoning separately from content, and
    // on_delta receives ONLY the answer.
    let frames = [
        r#"{"choices":[{"index":0,"delta":{"reasoning_content":"think"},"finish_reason":null}]}"#,
        r#"{"choices":[{"index":0,"delta":{"reasoning_content":"ing"},"finish_reason":null}]}"#,
        r#"{"choices":[{"index":0,"delta":{"content":"answer"},"finish_reason":"stop"}]}"#,
        "[DONE]",
    ];
    let fake = fake_strata::start(vec![Resp::sse(&frames)]);
    let client = client_at(fake.url());
    let mut deltas: Vec<String> = Vec::new();
    let completion = client
        .stream(request(), &mut |d| deltas.push(d))
        .await
        .unwrap();
    assert_eq!(deltas.concat(), "answer");
    assert_eq!(completion.content, "answer");
    assert_eq!(completion.reasoning_content.as_deref(), Some("thinking"));
}

// --- api_key (acceptance 6 + review finding 4) ---
// Each test uses a UNIQUELY-named env var: cargo runs tests in parallel threads
// and std::env mutation is process-global (edition 2021: set_var/remove_var are
// safe fns).
const SENTINEL_ENV: &str = "JA_TEST_STRATA_KEY";
const SENTINEL_VALUE: &str = "sentinel-DO-NOT-LEAK-9f3a";

#[tokio::test]
async fn api_key_ref_sets_bearer_header_at_point_of_use() {
    std::env::set_var(SENTINEL_ENV, SENTINEL_VALUE);
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = StrataModelClient::new(
        fake.url(),
        Some(SENTINEL_ENV),
        Duration::from_secs(5),
        Duration::from_millis(10),
    )
    .unwrap();
    client.complete(request()).await.unwrap();
    assert_eq!(
        fake.last().headers.get("authorization").map(String::as_str),
        Some("Bearer sentinel-DO-NOT-LEAK-9f3a")
    );
}

#[tokio::test]
async fn empty_api_key_sends_no_authorization_header() {
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = StrataModelClient::new(
        fake.url(),
        None,
        Duration::from_secs(5),
        Duration::from_millis(10),
    )
    .unwrap();
    client.complete(request()).await.unwrap();
    assert!(!fake.last().headers.contains_key("authorization"));
}

#[tokio::test]
async fn sentinel_value_never_appears_in_errors_or_output() {
    std::env::set_var(SENTINEL_ENV, SENTINEL_VALUE);
    let fake = fake_strata::start(vec![Resp::status(503, "{}")]);
    let client = StrataModelClient::new(
        fake.url(),
        Some(SENTINEL_ENV),
        Duration::from_secs(5),
        Duration::from_millis(10),
    )
    .unwrap();
    let err = client.complete(request()).await.unwrap_err();
    // The resolved value appears in NO error text (and NO Debug output):
    assert!(!err.to_string().contains(SENTINEL_VALUE));
    assert!(!format!("{client:?}").contains(SENTINEL_VALUE));
    assert!(!format!("{client:?}").contains(SENTINEL_ENV));
}

#[test]
fn unset_or_empty_env_ref_fails_at_construction_without_leaking() {
    // A misconfigured deployment fails STARTUP (construction), sanitized —
    // field path named, value never, env NAME never.
    std::env::remove_var("JA_TEST_STRATA_MISSING");
    let err = StrataModelClient::new(
        "http://127.0.0.1:9/v1",
        Some("JA_TEST_STRATA_MISSING"),
        Duration::from_secs(5),
        Duration::from_millis(10),
    )
    .unwrap_err();
    assert!(matches!(err, DomainError::Validation { .. }));
    assert!(err.to_string().contains("model.api_key"));
    assert!(!err.to_string().contains("JA_TEST_STRATA_MISSING"));

    std::env::set_var("JA_TEST_STRATA_EMPTY", "");
    let err = StrataModelClient::new(
        "http://127.0.0.1:9/v1",
        Some("JA_TEST_STRATA_EMPTY"),
        Duration::from_secs(5),
        Duration::from_millis(10),
    )
    .unwrap_err();
    assert!(matches!(err, DomainError::Validation { .. }));
    assert_ne!(err.to_string(), "");
}

// --- di wiring (acceptance 9: constructed only in di; endpoint/api_key from settings) ---

fn model_section(endpoint: &str) -> ModelSection {
    ModelSection {
        endpoint: endpoint.into(),
        api_key: SecretRef::Unset,
        default_model: Some("qwen4".into()),
        ..Default::default()
    }
}

#[tokio::test]
async fn di_constructs_the_client_from_settings_and_it_reaches_the_fake() {
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let engine = base_engine::di::build(&model_section(fake.url())).unwrap();
    // Through the Arc<dyn AbstractModelClient> seam — the shape every capability uses.
    let completion = engine.model_client.complete(request()).await.unwrap();
    assert_eq!(completion.content, "Hello from strata");
    assert_eq!(fake.captured().len(), 1);
    let body: serde_json::Value = serde_json::from_str(&fake.last().body).unwrap();
    assert_eq!(body["model"], "qwen4"); // effective values only — never config semantics
}

#[test]
fn di_build_fails_fast_on_invalid_endpoint_or_unset_env_ref() {
    // `unwrap_err` would require `ComposedEngine: Debug`; `let Err(..) else`
    // extracts the error without that bound.
    let bad = model_section("not-a-url");
    let Err(err) = base_engine::di::build(&bad) else {
        panic!("expected a Validation error for an invalid endpoint");
    };
    assert!(matches!(err, DomainError::Validation { .. }));

    std::env::remove_var("JA_TEST_STRATA_MISSING_DI");
    let mut m = model_section("http://127.0.0.1:9/v1");
    m.api_key = SecretRef::Env("JA_TEST_STRATA_MISSING_DI".into());
    let Err(err) = base_engine::di::build(&m) else {
        panic!("expected a Validation error for an unset env ref");
    };
    assert!(err.to_string().contains("model.api_key"));
    assert!(!err.to_string().contains("JA_TEST_STRATA_MISSING_DI"));
}

// --- review-fix regressions (2026-12-31): the four Feature 5 review findings ---

#[tokio::test]
async fn multibyte_char_split_across_chunks_is_not_corrupted() {
    // Fix 1 (the must-fix): a multi-byte UTF-8 character can straddle two network
    // chunks. Decoding each chunk on its own replaced the split character with
    // U+FFFD ("ó" -> "??"). The client buffers RAW bytes and decodes only at event
    // boundaries, so "ó" (C3 B3) reassembles intact.
    let body =
        serde_json::json!({"choices": [{"index": 0, "delta": {"content": "AóB"}}]}).to_string();
    let event = format!("data: {body}\n\ndata: [DONE]\n\n");
    let bytes = event.as_bytes();
    // Split right between the two bytes of "ó" so the character straddles chunks.
    let split = bytes.windows(2).position(|w| w == [0xC3, 0xB3]).unwrap() + 1;
    let chunks = vec![bytes[..split].to_vec(), bytes[split..].to_vec()];
    let fake = fake_strata::start(vec![Resp::sse_raw(chunks).chunk_delay(50)]);
    let client = client_at(fake.url());
    let mut deltas = Vec::new();
    let completion = client
        .stream(request(), &mut |d| deltas.push(d))
        .await
        .unwrap();
    assert_eq!(completion.content, "AóB");
    assert!(!completion.content.contains('\u{FFFD}'));
    assert_eq!(deltas.concat(), "AóB");
}

#[tokio::test]
async fn healthy_slow_stream_outlives_the_total_timeout() {
    // Fix 2: reqwest's total `.timeout()` would kill this stream at the timeout
    // even though it is healthy (a delta keeps arriving). The idle `.read_timeout()`
    // resets per chunk, so a steady stream survives past the old total cap; only a
    // genuine stall (no bytes for `timeout`) would fail. 4 deltas + [DONE] at 200ms
    // spacing ≈ 800ms total — past the 600ms cap, with 200ms gaps well under it.
    let delta = |ch: &str| {
        serde_json::json!({"choices": [{"index": 0, "delta": {"content": ch}}]}).to_string()
    };
    let mut chunks: Vec<Vec<u8>> = ["a", "b", "c", "d"]
        .iter()
        .map(|c| format!("data: {}\n\n", delta(c)).into_bytes())
        .collect();
    chunks.push(b"data: [DONE]\n\n".to_vec());
    let fake = fake_strata::start(vec![Resp::sse_raw(chunks).chunk_delay(200)]);
    let client = StrataModelClient::new(
        fake.url(),
        None,
        Duration::from_millis(600),
        Duration::from_millis(10),
    )
    .unwrap();
    let mut deltas = Vec::new();
    let completion = client
        .stream(request(), &mut |d| deltas.push(d))
        .await
        .unwrap();
    assert_eq!(completion.content, "abcd");
}

#[tokio::test]
async fn tool_round_trip_carries_ids_on_the_wire() {
    // Fix 3: a multi-turn tool conversation must carry the assistant's prior
    // tool_calls and each tool result's tool_call_id. Without them strata's chat
    // template cannot correlate the result and silently drops it (probe-confirmed).
    // Assert the request wire body preserves both.
    let mut req = request();
    req.messages.push(Message {
        role: MessageRole::Assistant,
        content: String::new(),
        tool_call_id: None,
        tool_calls: vec![ToolCall {
            id: "call_1".into(),
            function_name: "get_weather".into(),
            arguments_json: "{}".into(),
        }],
    });
    req.messages.push(Message {
        role: MessageRole::Tool,
        content: "{\"temp\": 20}".into(),
        tool_call_id: Some("call_1".into()),
        tool_calls: vec![],
    });
    let fake = fake_strata::start(vec![Resp::json(CANNED)]);
    let client = client_at(fake.url());
    client.complete(req).await.unwrap();
    let body: serde_json::Value = serde_json::from_str(&fake.last().body).unwrap();
    let msgs = body["messages"].as_array().unwrap();
    assert_eq!(msgs[2]["role"], "assistant");
    assert_eq!(msgs[2]["tool_calls"][0]["id"], "call_1");
    assert_eq!(msgs[2]["tool_calls"][0]["type"], "function");
    assert_eq!(msgs[2]["tool_calls"][0]["function"]["name"], "get_weather");
    assert_eq!(msgs[2]["tool_calls"][0]["function"]["arguments"], "{}");
    assert_eq!(msgs[3]["role"], "tool");
    assert_eq!(msgs[3]["tool_call_id"], "call_1");
}

#[tokio::test]
async fn sse_data_field_without_a_space_is_parsed() {
    // Fix 4: the SSE spec allows `data:` with or without a leading space.
    // OpenAI/strata send `data: `, but a spec-conformant server sending `data:{...}`
    // must not be silently dropped. The first frame here uses `data:` (no space).
    let body =
        serde_json::json!({"choices": [{"index": 0, "delta": {"content": "hi"}}]}).to_string();
    let chunks: Vec<Vec<u8>> = vec![
        format!("data:{body}\n\n").into_bytes(),
        b"data: [DONE]\n\n".to_vec(),
    ];
    let fake = fake_strata::start(vec![Resp::sse_raw(chunks)]);
    let client = client_at(fake.url());
    let mut deltas = Vec::new();
    let completion = client
        .stream(request(), &mut |d| deltas.push(d))
        .await
        .unwrap();
    assert_eq!(completion.content, "hi");
    assert_eq!(deltas.concat(), "hi");
}
