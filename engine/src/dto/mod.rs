//! Input DTOs (commands, queries, events) and return DTOs (acks).
//! Pure data contracts shared by `api` and `application`; no business logic.

use crate::domain::job::Job;

/// A command the engine handles.
#[derive(Debug)]
pub enum Command {
    /// Normalize many raw job JSON payloads (fail-fast/atomic; the single
    /// case is a one-element batch — amended 2026-12-30).
    NormalizeJobs(NormalizeJobsCommand),
}

/// Normalize many raw jobs; one invalid job fails the whole call.
#[derive(Debug)]
pub struct NormalizeJobsCommand {
    /// The raw jobs as JSON strings, in the order results must align to.
    pub raw_job_jsons: Vec<String>,
}

/// An event the engine handles.
#[derive(Debug)]
pub enum Event {
    /// Placeholder; the first real event replaces it in a later feature.
    None,
}

/// A query the engine handles (read-only; queries mutate nothing).
#[derive(Debug)]
pub enum Query {
    /// Placeholder; the first real query replaces it in a later feature.
    None,
}

/// An ack the engine returns.
#[derive(Debug)]
pub enum Ack {
    /// Many jobs normalized, aligned to input order.
    NormalizeJobs(NormalizeJobsAck),
}

/// The result of normalizing many jobs.
#[derive(Debug)]
pub struct NormalizeJobsAck {
    /// The normalized jobs, aligned to the input order.
    pub jobs: Vec<Job>,
}
