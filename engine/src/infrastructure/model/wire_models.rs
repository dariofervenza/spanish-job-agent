//! The strata wire models: the request, response, and stream DTOs of the
//! OpenAI-compatible chat-completions protocol. Pure data — serde derives
//! only, no logic, no I/O. The codec that encodes and parses these lives in
//! [`super::strata_wire`].

use serde::{Deserialize, Serialize};

// --- request wire DTOs (only-set params are absent as keys) ---

#[derive(Serialize)]
pub(crate) struct WireRequest {
    pub(crate) model: String,
    pub(crate) messages: Vec<WireMessage>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) temperature: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) top_p: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) top_k: Option<i64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) min_p: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) presence_penalty: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) repetition_penalty: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) reasoning: Option<WireReasoning>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) max_tokens: Option<i64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) tools: Option<Vec<WireTool>>,
    pub(crate) stream: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) stream_options: Option<WireStreamOptions>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) chat_template_kwargs: Option<WireChatTemplateKwargs>,
}

#[derive(Serialize)]
pub(crate) struct WireStreamOptions {
    pub(crate) include_usage: bool,
}

#[derive(Serialize)]
pub(crate) struct WireChatTemplateKwargs {
    pub(crate) enable_thinking: bool,
}

#[derive(Serialize)]
pub(crate) struct WireMessage {
    pub(crate) role: String,
    pub(crate) content: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) tool_call_id: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) tool_calls: Option<Vec<WireAssistantToolCall>>,
}

/// An assistant `tool_calls` entry on the request side (the model's prior call,
/// echoed back so the chat template can render the tool turn): `{id, type, function}`.
#[derive(Serialize)]
pub(crate) struct WireAssistantToolCall {
    pub(crate) id: String,
    #[serde(rename = "type")]
    pub(crate) tool_type: String,
    pub(crate) function: WireToolCallFn,
}

#[derive(Serialize)]
pub(crate) struct WireToolCallFn {
    pub(crate) name: String,
    pub(crate) arguments: String,
}

#[derive(Serialize)]
pub(crate) struct WireReasoning {
    pub(crate) effort: String,
}

#[derive(Serialize)]
pub(crate) struct WireTool {
    #[serde(rename = "type")]
    pub(crate) tool_type: String,
    pub(crate) function: WireToolFunction,
}

#[derive(Serialize)]
pub(crate) struct WireToolFunction {
    pub(crate) name: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub(crate) description: Option<String>,
    pub(crate) parameters: serde_json::Value,
}

// --- response wire DTOs (unknown fields ignored — servers add fields) ---

#[derive(Deserialize)]
pub(crate) struct WireCompletion {
    pub(crate) choices: Vec<WireChoice>,
    #[serde(default)]
    pub(crate) usage: Option<WireUsage>,
}

#[derive(Deserialize)]
pub(crate) struct WireChoice {
    pub(crate) message: WireMessageOut,
    #[serde(default)]
    pub(crate) finish_reason: Option<String>,
}

#[derive(Deserialize)]
pub(crate) struct WireMessageOut {
    #[serde(default)]
    pub(crate) content: Option<String>,
    #[serde(default)]
    pub(crate) tool_calls: Option<Vec<WireToolCall>>,
    #[serde(default)]
    pub(crate) refusal: Option<String>,
    #[serde(default)]
    pub(crate) reasoning_content: Option<String>,
}

#[derive(Deserialize)]
pub(crate) struct WireToolCall {
    pub(crate) id: String,
    pub(crate) function: WireFunctionOut,
}

#[derive(Deserialize)]
pub(crate) struct WireFunctionOut {
    pub(crate) name: String,
    pub(crate) arguments: String,
}

#[derive(Deserialize)]
pub(crate) struct WireUsage {
    #[serde(default, rename = "prompt_tokens")]
    pub(crate) prompt: Option<u64>,
    #[serde(default, rename = "completion_tokens")]
    pub(crate) completion: Option<u64>,
    #[serde(default, rename = "total_tokens")]
    pub(crate) total: Option<u64>,
}

// --- stream chunk DTOs ---

#[derive(Deserialize)]
pub(crate) struct WireChunk {
    #[serde(default)]
    pub(crate) choices: Vec<WireChunkChoice>,
    #[serde(default)]
    pub(crate) usage: Option<WireUsage>,
}

#[derive(Deserialize)]
pub(crate) struct WireChunkChoice {
    #[serde(default)]
    pub(crate) delta: WireDelta,
    #[serde(default)]
    pub(crate) finish_reason: Option<String>,
}

#[derive(Deserialize, Default)]
pub(crate) struct WireDelta {
    #[serde(default)]
    pub(crate) content: Option<String>,
    #[serde(default)]
    pub(crate) tool_calls: Option<Vec<WireDeltaToolCall>>,
    #[serde(default)]
    pub(crate) reasoning_content: Option<String>,
}

#[derive(Deserialize)]
pub(crate) struct WireDeltaToolCall {
    pub(crate) index: usize,
    #[serde(default)]
    pub(crate) id: Option<String>,
    #[serde(default)]
    pub(crate) function: Option<WireDeltaFn>,
}

#[derive(Deserialize)]
pub(crate) struct WireDeltaFn {
    #[serde(default)]
    pub(crate) name: Option<String>,
    #[serde(default)]
    pub(crate) arguments: Option<String>,
}
