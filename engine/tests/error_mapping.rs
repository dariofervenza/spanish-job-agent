//! Error-mapping tests: each typed domain error maps to its table-documented status.
use base_engine::api::error_mapping::{to_status, GENERIC_UNEXPECTED_MESSAGE};
use base_engine::application::dispatcher::Dispatcher;
use base_engine::application::normalization::NormalizationUseCase;
use base_engine::domain::error::DomainError;
use base_engine::domain::job::RawJob;
use base_engine::domain::ports::AbstractRawJobParser;
use base_engine::dto::Command;
use base_engine::dto::NormalizeJobsCommand;
use base_engine::infrastructure::in_memory_job_store::InMemoryJobStore;
use std::sync::Arc;
use tonic::Code;

fn meaningful(variant: &DomainError, expected_code: Code) {
    let status = to_status(variant);
    assert_eq!(status.code(), expected_code);
    assert_ne!(status.message(), "");
}

#[test]
fn validation_maps_to_invalid_argument() {
    meaningful(
        &DomainError::Validation {
            message: "company must not be empty".into(),
        },
        Code::InvalidArgument,
    );
    assert_eq!(
        to_status(&DomainError::Validation {
            message: "company must not be empty".into(),
        })
        .message(),
        "company must not be empty"
    );
}

#[test]
fn model_categories_map_per_the_table() {
    meaningful(
        &DomainError::ModelUnavailable {
            message: "strata down".into(),
        },
        Code::Unavailable,
    );
    meaningful(
        &DomainError::ModelTimeout {
            message: "timed out".into(),
        },
        Code::DeadlineExceeded,
    );
    meaningful(
        &DomainError::InvalidModelOutput {
            message: "unparseable".into(),
        },
        Code::Internal,
    );
    meaningful(
        &DomainError::ModelRefused {
            message: "refused".into(),
        },
        Code::Internal,
    );
}

// A local fake port that fails in an "unexpected" way.
struct FailingParser;
impl AbstractRawJobParser for FailingParser {
    fn parse(&self, _raw_job_json: &str) -> Result<RawJob, DomainError> {
        Err(DomainError::Unexpected)
    }
}

#[test]
fn unexpected_infrastructure_failure_yields_generic_message() {
    let dispatcher = Dispatcher::new(NormalizationUseCase::new(
        Arc::new(FailingParser),
        Arc::new(InMemoryJobStore::new()),
    ));
    let error = dispatcher
        .handle_command(Command::NormalizeJobs(NormalizeJobsCommand {
            raw_job_jsons: vec!["{}".into()],
        }))
        .unwrap_err();
    let status = to_status(&error);
    assert_eq!(status.code(), Code::Internal);
    // The generic message is a fixed constant, so it provably contains no internals.
    assert_eq!(status.message(), GENERIC_UNEXPECTED_MESSAGE);
    assert_eq!(GENERIC_UNEXPECTED_MESSAGE, "internal engine error");
}

#[test]
fn rate_limited_maps_to_resource_exhausted() {
    // The settled fifth model error (#5 OQ-5 / #7 OQ-16): first-class, typed,
    // RESOURCE_EXHAUSTED — never folded into model_refused, never a generic INTERNAL.
    meaningful(
        &DomainError::RateLimited {
            message: "slow down".into(),
        },
        Code::ResourceExhausted,
    );
    assert_eq!(
        to_status(&DomainError::RateLimited {
            message: "slow down".into()
        })
        .message(),
        "slow down"
    );
}
