//! The normalization use case: parse raw JSON, normalize, and store.

use std::sync::Arc;

use crate::domain::error::DomainError;
use crate::domain::job::Job;
use crate::domain::ports::{AbstractJobStore, AbstractRawJobParser};

/// Normalizes raw job JSON payloads through the parser port and records
/// normalized jobs in the store port.
pub struct NormalizationUseCase {
    raw_job_parser: Arc<dyn AbstractRawJobParser>,
    job_store: Arc<dyn AbstractJobStore>,
}

impl NormalizationUseCase {
    /// Creates the use case from port-backed adapters.
    #[must_use]
    pub fn new(
        raw_job_parser: Arc<dyn AbstractRawJobParser>,
        job_store: Arc<dyn AbstractJobStore>,
    ) -> Self {
        Self {
            raw_job_parser,
            job_store,
        }
    }

    /// Normalizes many raw job JSON payloads, fail-fast/atomic: every job is
    /// parsed and normalized BEFORE any job is stored, so one invalid job
    /// fails the whole call and leaves the store untouched. On success the
    /// results align to the input order; an empty input yields an empty
    /// result (amended 2026-12-30: the single case is a one-element batch —
    /// there is no separate single-job path).
    ///
    /// # Errors
    ///
    /// Returns the first error encountered; nothing is stored when any job
    /// fails.
    pub fn normalize_jobs(&self, raw_job_jsons: &[String]) -> Result<Vec<Job>, DomainError> {
        let mut jobs = Vec::with_capacity(raw_job_jsons.len());
        for raw_job_json in raw_job_jsons {
            let raw = self.raw_job_parser.parse(raw_job_json)?;
            jobs.push(raw.normalize()?);
        }
        for job in &jobs {
            // Clone, don't move: the ack carries every job back to the gRPC
            // response AND the store keeps its own copy (dual ownership);
            // the two-loop split (normalize ALL, then store ALL) is what
            // makes the batch fail-fast/atomic. ~6 small allocations per
            // job — dwarfed by the parse that produced each Job.
            self.job_store.insert(job.clone());
        }
        Ok(jobs)
    }
}
