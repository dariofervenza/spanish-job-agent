//! The dispatcher: one input DTO in, one ack DTO out.

use crate::application::normalization::NormalizationUseCase;
use crate::domain::error::DomainError;
use crate::dto::{Ack, Command, Event, NormalizeJobsAck, Query};

/// Routes commands to the normalization use case and wraps results in acks.
pub struct Dispatcher {
    normalization: NormalizationUseCase,
}

impl Dispatcher {
    /// Creates the dispatcher around the normalization use case.
    #[must_use]
    pub fn new(normalization: NormalizationUseCase) -> Self {
        Self { normalization }
    }

    /// Handles one command DTO and returns the resulting ack DTO.
    ///
    /// # Errors
    ///
    /// Propagates domain errors raised by the use case.
    pub fn handle_command(&self, command: Command) -> Result<Ack, DomainError> {
        match command {
            Command::NormalizeJobs(command) => {
                let jobs = self.normalization.normalize_jobs(&command.raw_job_jsons)?;
                Ok(Ack::NormalizeJobs(NormalizeJobsAck { jobs }))
            }
        }
    }

    /// Handles one event DTO.
    ///
    /// # Errors
    ///
    /// Always returns [`DomainError::Validation`]: no events are handled yet.
    pub fn handle_event(&self, _event: Event) -> Result<Ack, DomainError> {
        Err(DomainError::Validation {
            message: "no events are handled yet".into(),
        })
    }

    /// Handles one query DTO (read-only; queries mutate nothing).
    ///
    /// # Errors
    ///
    /// Always returns [`DomainError::Validation`]: no queries are handled yet.
    pub fn handle_query(&self, _query: Query) -> Result<Ack, DomainError> {
        Err(DomainError::Validation {
            message: "no queries are handled yet".into(),
        })
    }
}
