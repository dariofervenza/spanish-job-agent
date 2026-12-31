//! The completion value objects for the model-client port: the request the
//! brain sends and the completion it gets back. Pure data — no serde, no HTTP,
//! no async-runtime imports (domain purity, spec #1). The sampling/reasoning
//! value objects are the canonical ones from [`crate::domain::model::inference`]
//! (same layer — reused, not mirrored).

use crate::domain::model::inference::{ReasoningSetting, SamplingParams};
use crate::domain::model::messages::{Message, ToolCall, ToolDefinition};

/// One fully-resolved completion request: effective values only (resolved
/// model id, rendered messages, resolved params). The client never consumes
/// config semantics.
#[derive(Clone, Debug, Default)]
pub struct CompletionRequest {
    /// The resolved model id.
    pub model: String,
    /// The ordered conversation (system + user at minimum).
    pub messages: Vec<Message>,
    /// The sampling params (only the set ones reach the wire) — the canonical
    /// [`crate::domain::model::inference::SamplingParams`], shared with the resolver.
    pub sampling: SamplingParams,
    /// The optional reasoning setting — the effort's validated wire spelling
    /// ([`crate::domain::model::inference::ReasoningSetting`]).
    pub reasoning: Option<ReasoningSetting>,
    /// Whether the model should produce a chain-of-thought. `Some(false)`
    /// disables thinking (strata wire: `chat_template_kwargs.enable_thinking`),
    /// letting structured tasks (extraction/scoring/classify) save budget +
    /// latency; `None` → the endpoint default. An effective value sourced
    /// upstream (per-task config) — the client only passes it through.
    pub enable_thinking: Option<bool>,
    /// The optional output-token ceiling (caller-configurable; the client
    /// imposes no ceiling of its own).
    pub max_tokens: Option<i64>,
    /// The optional tool schemas.
    pub tools: Vec<ToolDefinition>,
}

/// Token counts when the endpoint reports them — per-field optional, since
/// a server may report only a subset.
#[derive(Clone, Debug, PartialEq)]
pub struct Usage {
    /// Prompt tokens.
    pub prompt_tokens: Option<u64>,
    /// Completion tokens.
    pub completion_tokens: Option<u64>,
    /// Total tokens.
    pub total_tokens: Option<u64>,
}

/// One completion result. `content` is empty when the model returned only
/// tool calls; `finish_reason` is the endpoint's own opaque string.
#[derive(Clone, Debug, PartialEq)]
pub struct Completion {
    /// The assistant text (empty when only tool calls were returned).
    pub content: String,
    /// The model's chain-of-thought when the endpoint reports it and thinking
    /// is enabled (strata: `reasoning_content`); `None` when thinking was
    /// disabled or none returned. Captured for observability/debug only —
    /// never logged (house rule: no model text in logs).
    pub reasoning_content: Option<String>,
    /// The tool calls, when any.
    pub tool_calls: Vec<ToolCall>,
    /// The endpoint-reported finish reason (verbatim, opaque).
    pub finish_reason: Option<String>,
    /// Token counts when reported.
    pub usage: Option<Usage>,
}
