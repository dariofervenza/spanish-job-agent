//! Custom typed domain errors, raised at their source layer and propagated
//! up; the api layer maps them to transport statuses.

use std::fmt;

/// The fixed generic message for unexpected failures — never any inner
/// detail (paths, stack details, config values, credentials).
const GENERIC_UNEXPECTED: &str = "internal engine error";

/// A domain error raised by engine business logic.
///
/// Validation errors and the five model-failure categories are expected
/// business errors and carry meaningful messages for the caller;
/// [`DomainError::Unexpected`] carries no detail at all.
#[derive(Clone, Debug)]
pub enum DomainError {
    /// Input validation failed (e.g. normalization rules, invalid payloads).
    Validation {
        /// Meaningful, caller-safe description of what was invalid.
        message: String,
    },
    /// The model server is unreachable or down.
    ModelUnavailable {
        /// Meaningful, caller-safe description of the failure.
        message: String,
    },
    /// The model request exceeded its timeout.
    ModelTimeout {
        /// Meaningful, caller-safe description of the failure.
        message: String,
    },
    /// The model response could not be parsed or structured.
    InvalidModelOutput {
        /// Meaningful, caller-safe description of the failure.
        message: String,
    },
    /// The model refused the task.
    ModelRefused {
        /// Meaningful, caller-safe description of the refusal.
        message: String,
    },
    /// The model endpoint rate-limited the request (HTTP 429) — the settled
    /// fifth model error (#5 OQ-5), mapped to `RESOURCE_EXHAUSTED`, never
    /// folded into [`DomainError::ModelRefused`].
    RateLimited {
        /// Meaningful, caller-safe description of the failure.
        message: String,
    },
    /// An unexpected failure whose details must never reach the caller.
    Unexpected,
}

impl fmt::Display for DomainError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Validation { message }
            | Self::ModelUnavailable { message }
            | Self::ModelTimeout { message }
            | Self::InvalidModelOutput { message }
            | Self::ModelRefused { message }
            | Self::RateLimited { message } => write!(formatter, "{message}"),
            Self::Unexpected => write!(formatter, "{GENERIC_UNEXPECTED}"),
        }
    }
}

impl std::error::Error for DomainError {}
