//! Domain ports: the behaviors infrastructure implements for the domain.

use crate::domain::error::DomainError;
use crate::domain::job::{Job, RawJob};
use crate::domain::model::completions::{Completion, CompletionRequest};
use crate::domain::prompt::{PromptContent, PromptError};
use crate::domain::vocabulary::task_type::TaskType;

/// The model client: the one completion seam every AI capability reaches the
/// model through. The infrastructure adapter speaks the OpenAI-compatible
/// chat-completions protocol; the port carries plain value types only (no
/// serde/HTTP/runtime beyond the async signature itself).
#[async_trait::async_trait]
pub trait AbstractModelClient: Send + Sync {
    /// One unary completion for the resolved request.
    ///
    /// # Errors
    ///
    /// A typed [`DomainError`]: the model-error categories (unavailable,
    /// timeout, invalid output, refused, rate-limited) for transport/HTTP
    /// failures, [`DomainError::Validation`] for a caller-side request bug,
    /// [`DomainError::Unexpected`] for anything else.
    async fn complete(&self, request: CompletionRequest) -> Result<Completion, DomainError>;

    /// A streaming completion: content deltas are delivered to `on_delta` in
    /// arrival order as they come, and the accumulated [`Completion`] is
    /// returned (`content` equals the concatenated deltas).
    ///
    /// # Errors
    ///
    /// The same typed [`DomainError`] categories as [`Self::complete`]; a
    /// mid-stream failure raises the error after the deltas already emitted.
    async fn stream(
        &self,
        request: CompletionRequest,
        on_delta: &mut (dyn FnMut(String) + Send),
    ) -> Result<Completion, DomainError>;
}

/// The prompt source: supplies a task's prompt content. The infrastructure
/// loader reads the mapped `engine/prompts/<task>.yaml`; a later feature may
/// serve prompts from elsewhere behind the same port. The domain consumes it
/// through this trait (dependency inversion).
pub trait AbstractPromptSource: Send + Sync {
    /// Loads + structurally validates the prompt content for `task`.
    ///
    /// # Errors
    ///
    /// A [`PromptError`] naming the task + the rule: missing file, malformed
    /// YAML, `task` mismatch, empty `system`/`user`, or a `{{name}}`
    /// placeholder absent from `variables`.
    fn load(&self, task: TaskType) -> Result<PromptContent, PromptError>;
}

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
