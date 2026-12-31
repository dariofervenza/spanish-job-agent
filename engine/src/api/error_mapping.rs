//! Maps typed domain errors to gRPC status codes per the contract table:
//! validation → `INVALID_ARGUMENT`; `model_unavailable` → `UNAVAILABLE`;
//! `model_timeout` → `DEADLINE_EXCEEDED`; `invalid_model_output` and
//! `model_refused` → `INTERNAL` (meaningful message); `rate_limited` →
//! `RESOURCE_EXHAUSTED` (the settled fifth model error, #5 OQ-5); unexpected
//! infrastructure error → `INTERNAL` (generic message, never internals).

use crate::domain::error::DomainError;
use tonic::Code;
use tonic::Status;

/// The fixed generic message for unexpected failures. A constant, so the
/// message provably contains no internals (paths, stack details, config
/// values, credentials). Kept as the test-pinned expectation; the live path
/// renders the domain's own fixed message via `Display`, so the two cannot
/// silently diverge without a test failure (review finding 4).
pub const GENERIC_UNEXPECTED_MESSAGE: &str = "internal engine error";

/// Maps one domain error to its gRPC status.
#[must_use]
pub fn to_status(error: &DomainError) -> Status {
    match error {
        DomainError::Validation { message } => Status::new(Code::InvalidArgument, message.clone()),
        DomainError::ModelUnavailable { message } => {
            Status::new(Code::Unavailable, message.clone())
        }
        DomainError::ModelTimeout { message } => {
            Status::new(Code::DeadlineExceeded, message.clone())
        }
        // Both carry meaningful messages but share the INTERNAL code.
        DomainError::InvalidModelOutput { message } | DomainError::ModelRefused { message } => {
            Status::new(Code::Internal, message.clone())
        }
        DomainError::RateLimited { message } => {
            Status::new(Code::ResourceExhausted, message.clone())
        }
        DomainError::Unexpected => Status::new(Code::Internal, error.to_string()),
    }
}
