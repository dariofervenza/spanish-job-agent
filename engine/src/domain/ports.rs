//! Domain ports: the behaviors infrastructure implements for the domain.

use crate::domain::error::DomainError;
use crate::domain::job::{Job, RawJob};

/// Parses a raw job JSON payload into domain [`RawJob`] values.
pub trait AbstractRawJobParser: Send + Sync {
    /// Parses one raw job JSON string.
    ///
    /// # Errors
    ///
    /// Returns [`DomainError::Validation`] for malformed JSON, invalid field
    /// types, or non-object roots.
    fn parse(&self, raw_job_json: &str) -> Result<RawJob, DomainError>;
}

/// The transient, in-memory store of normalized jobs.
///
/// The store is not persistent and is lost on process exit; Rust stays
/// stateless with respect to durable storage (Go owns SQLite).
pub trait AbstractJobStore: Send + Sync {
    /// Appends a normalized job to the store.
    fn insert(&self, job: Job);

    /// Returns the job at `index`, or `None` when the index is out of bounds.
    fn get(&self, index: usize) -> Option<Job>;

    /// Returns the number of jobs in the store.
    fn len(&self) -> usize;

    /// Returns `true` when the store contains no jobs.
    fn is_empty(&self) -> bool;
}
