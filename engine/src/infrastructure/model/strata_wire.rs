//! The single wire switch-point for strata: request encoding (only-set params),
//! response parsing, and a sanitized endpoint-error summary. All OQ-9 wire
//! decisions live here. Pure codec — typed errors, no I/O, no logging.

use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};

use crate::domain::error::DomainError;
use crate::domain::model::completions::{Completion, CompletionRequest, Usage};
use crate::domain::model::messages::{MessageRole, ToolCall, ToolDefinition};

// --- request wire DTOs (only-set params are absent as keys) ---

#[derive(Serialize)]
struct WireRequest {
    model: String,
    messages: Vec<WireMessage>,
    #[serde(skip_serializing_if = "Option::is_none")]
    temperature: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    top_p: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    top_k: Option<i64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    min_p: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    presence_penalty: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    repetition_penalty: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    reasoning: Option<WireReasoning>,
    #[serde(skip_serializing_if = "Option::is_none")]
    max_tokens: Option<i64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    tools: Option<Vec<WireTool>>,
    stream: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    stream_options: Option<WireStreamOptions>,
    #[serde(skip_serializing_if = "Option::is_none")]
    chat_template_kwargs: Option<WireChatTemplateKwargs>,
}

#[derive(Serialize)]
struct WireStreamOptions {
    include_usage: bool,
}

#[derive(Serialize)]
struct WireChatTemplateKwargs {
    enable_thinking: bool,
}

#[derive(Serialize)]
struct WireMessage {
    role: String,
    content: String,
}

#[derive(Serialize)]
struct WireReasoning {
    effort: String,
}

#[derive(Serialize)]
struct WireTool {
    #[serde(rename = "type")]
    tool_type: String,
    function: WireToolFunction,
}

#[derive(Serialize)]
struct WireToolFunction {
    name: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    description: Option<String>,
    parameters: serde_json::Value,
}

// --- response wire DTOs (unknown fields ignored — servers add fields) ---

#[derive(Deserialize)]
struct WireCompletion {
    choices: Vec<WireChoice>,
    #[serde(default)]
    usage: Option<WireUsage>,
}

#[derive(Deserialize)]
struct WireChoice {
    message: WireMessageOut,
    #[serde(default)]
    finish_reason: Option<String>,
}

#[derive(Deserialize)]
struct WireMessageOut {
    #[serde(default)]
    content: Option<String>,
    #[serde(default)]
    tool_calls: Option<Vec<WireToolCall>>,
    #[serde(default)]
    refusal: Option<String>,
    #[serde(default)]
    reasoning_content: Option<String>,
}

#[derive(Deserialize)]
struct WireToolCall {
    id: String,
    function: WireFunctionOut,
}

#[derive(Deserialize)]
struct WireFunctionOut {
    name: String,
    arguments: String,
}

#[derive(Deserialize)]
struct WireUsage {
    #[serde(default, rename = "prompt_tokens")]
    prompt: Option<u64>,
    #[serde(default, rename = "completion_tokens")]
    completion: Option<u64>,
    #[serde(default, rename = "total_tokens")]
    total: Option<u64>,
}

// --- the codec ---

/// Encodes the resolved request into the OpenAI-compatible chat-completions
/// body. Only SET sampling params are included (unset ones are absent as keys, so the
/// endpoint/model defaults apply). `stream` is always present. A tool's
/// `parameters_json` is parsed to a wire object here.
///
/// # Errors
/// [`DomainError::Validation`] when a tool's `parameters_json` is not valid
/// JSON (a caller bug, not a model failure).
pub(crate) fn encode_request(
    request: &CompletionRequest,
    stream: bool,
) -> Result<serde_json::Value, DomainError> {
    let wire = WireRequest {
        model: request.model.clone(),
        messages: request
            .messages
            .iter()
            .map(|m| WireMessage {
                role: role_wire(&m.role).to_string(),
                content: m.content.clone(),
            })
            .collect(),
        temperature: request.sampling.temperature,
        top_p: request.sampling.top_p,
        top_k: request.sampling.top_k,
        min_p: request.sampling.min_p,
        presence_penalty: request.sampling.presence_penalty,
        repetition_penalty: request.sampling.repetition_penalty,
        reasoning: request.reasoning.as_ref().map(|r| WireReasoning {
            effort: r.effort.clone(),
        }),
        max_tokens: request.max_tokens,
        tools: wire_tools(&request.tools)?,
        stream,
        stream_options: stream.then_some(WireStreamOptions {
            include_usage: true,
        }),
        chat_template_kwargs: request
            .enable_thinking
            .map(|enable| WireChatTemplateKwargs {
                enable_thinking: enable,
            }),
    };
    serde_json::to_value(wire).map_err(|_| DomainError::Unexpected)
}

fn wire_tools(tools: &[ToolDefinition]) -> Result<Option<Vec<WireTool>>, DomainError> {
    if tools.is_empty() {
        return Ok(None);
    }
    let mut out = Vec::with_capacity(tools.len());
    for tool in tools {
        let parameters: serde_json::Value =
            serde_json::from_str(&tool.parameters_json).map_err(|_| DomainError::Validation {
                message: "tool schema parameters must be valid JSON".into(),
            })?;
        out.push(WireTool {
            tool_type: "function".to_string(),
            function: WireToolFunction {
                name: tool.name.clone(),
                description: tool.description.clone(),
                parameters,
            },
        });
    }
    Ok(Some(out))
}

fn role_wire(role: &MessageRole) -> &'static str {
    match role {
        MessageRole::System => "system",
        MessageRole::User => "user",
        MessageRole::Assistant => "assistant",
        MessageRole::Tool => "tool",
    }
}

/// Deserializes + shape-validates a chat-completions response — parseability
/// and shape ONLY (settled OQ-7; semantics are capability-side). `content`
/// is empty when absent; `tool_calls` arguments are kept VERBATIM; unknown
/// fields are ignored.
///
/// # Errors
/// [`DomainError::InvalidModelOutput`] when the body is unparseable or is
/// missing the required `choices`/`message` shape.
pub(crate) fn parse_completion(body: &str) -> Result<Completion, DomainError> {
    let WireCompletion { choices, usage } =
        serde_json::from_str(body).map_err(|e| DomainError::InvalidModelOutput {
            message: format!("invalid model response: {e}"),
        })?;
    let Some(choice) = choices.into_iter().next() else {
        return Err(DomainError::InvalidModelOutput {
            message: "invalid model response: missing choices".into(),
        });
    };
    let WireChoice {
        message,
        finish_reason,
    } = choice;
    if let Some(text) = refusal_of(&message) {
        return Err(DomainError::ModelRefused {
            message: format!("model refused: {text}"),
        });
    }
    let WireMessageOut {
        content,
        tool_calls,
        reasoning_content,
        ..
    } = message;
    let tool_calls = tool_calls
        .unwrap_or_default()
        .into_iter()
        .map(|call| ToolCall {
            id: call.id,
            function_name: call.function.name,
            arguments_json: call.function.arguments,
        })
        .collect();
    let usage = usage.map(|u| Usage {
        prompt_tokens: u.prompt,
        completion_tokens: u.completion,
        total_tokens: u.total,
    });
    Ok(Completion {
        content: content.unwrap_or_default(),
        reasoning_content,
        tool_calls,
        finish_reason,
        usage,
    })
}

/// Returns the refusal text when the model returned a non-empty refusal — the
/// wire-detection signal for `ModelRefused` (strata itself never sends it; the
/// detector stays for OpenAI-compatible endpoints that do).
fn refusal_of(message: &WireMessageOut) -> Option<&str> {
    message.refusal.as_deref().filter(|r| !r.is_empty())
}

/// Best-effort extraction of an OpenAI-style error object
/// (`{"error":{"type","code","message"}}`) into a `type: message` summary,
/// truncated to 200 chars. `None` when the body is unparseable or carries no
/// error message. Sanitized — the server's own words, never headers/URL/creds.
pub(crate) fn error_summary(body: &str) -> Option<String> {
    #[derive(Deserialize)]
    struct WireError {
        #[serde(default)]
        error: Option<ErrorBody>,
    }
    #[derive(Deserialize)]
    struct ErrorBody {
        #[serde(default, rename = "type")]
        kind: Option<String>,
        #[serde(default)]
        message: Option<String>,
    }
    let parsed: WireError = serde_json::from_str(body).ok()?;
    let err = parsed.error?;
    let message = err.message?;
    let summary = match err.kind {
        Some(kind) => format!("{kind}: {message}"),
        None => message,
    };
    Some(summary.chars().take(200).collect())
}

// --- streaming: chunk DTOs + accumulator ---

#[derive(Deserialize)]
struct WireChunk {
    #[serde(default)]
    choices: Vec<WireChunkChoice>,
    #[serde(default)]
    usage: Option<WireUsage>,
}

#[derive(Deserialize)]
struct WireChunkChoice {
    #[serde(default)]
    delta: WireDelta,
    #[serde(default)]
    finish_reason: Option<String>,
}

#[derive(Deserialize, Default)]
struct WireDelta {
    #[serde(default)]
    content: Option<String>,
    #[serde(default)]
    tool_calls: Option<Vec<WireDeltaToolCall>>,
    #[serde(default)]
    reasoning_content: Option<String>,
}

#[derive(Deserialize)]
struct WireDeltaToolCall {
    index: usize,
    #[serde(default)]
    id: Option<String>,
    #[serde(default)]
    function: Option<WireDeltaFn>,
}

#[derive(Deserialize)]
struct WireDeltaFn {
    #[serde(default)]
    name: Option<String>,
    #[serde(default)]
    arguments: Option<String>,
}

fn parse_chunk(json: &str) -> Result<WireChunk, DomainError> {
    serde_json::from_str(json).map_err(|e| DomainError::InvalidModelOutput {
        message: format!("invalid model stream chunk: {e}"),
    })
}

/// Per-index accumulation buffer for streamed tool-call fragments.
#[derive(Default)]
struct ToolCallBuf {
    id: Option<String>,
    name: String,
    arguments: String,
}

/// Accumulates a streamed completion: content, `reasoning_content`, per-index
/// tool-call buffers, `finish_reason`, and usage. `absorb` parses one chunk,
/// folds it in, and returns that chunk's content fragment (if any) so the
/// caller streams it live. The streaming output contract equals the unary one:
/// `Completion.content` equals the concatenated content fragments;
/// `reasoning_content` concatenates likewise (None when empty/absent).
pub(crate) struct StreamAccumulator {
    content: String,
    reasoning_content: String,
    tool_calls: BTreeMap<usize, ToolCallBuf>,
    finish_reason: Option<String>,
    usage: Option<Usage>,
}

impl StreamAccumulator {
    #[must_use]
    pub(crate) fn new() -> Self {
        StreamAccumulator {
            content: String::new(),
            reasoning_content: String::new(),
            tool_calls: BTreeMap::new(),
            finish_reason: None,
            usage: None,
        }
    }

    /// Parses + folds one SSE chunk payload. Returns the content fragment
    /// (if any) for live streaming.
    ///
    /// # Errors
    /// [`DomainError::InvalidModelOutput`] when the chunk is unparseable.
    pub(crate) fn absorb(&mut self, chunk_json: &str) -> Result<Option<String>, DomainError> {
        let WireChunk { choices, usage } = parse_chunk(chunk_json)?;
        let mut fragment: Option<String> = None;
        for choice in choices {
            let WireChunkChoice {
                delta,
                finish_reason,
            } = choice;
            if let Some(reason) = finish_reason {
                self.finish_reason = Some(reason);
            }
            let WireDelta {
                content,
                tool_calls,
                reasoning_content,
            } = delta;
            if let Some(text) = content {
                self.content.push_str(&text);
                fragment = Some(text);
            }
            if let Some(reason) = reasoning_content {
                self.reasoning_content.push_str(&reason);
            }
            if let Some(calls) = tool_calls {
                for call in calls {
                    let buf = self.tool_calls.entry(call.index).or_default();
                    if buf.id.is_none() {
                        buf.id = call.id; // first id wins
                    }
                    if let Some(func) = call.function {
                        let WireDeltaFn { name, arguments } = func;
                        if let Some(n) = name {
                            buf.name.push_str(&n);
                        }
                        if let Some(a) = arguments {
                            buf.arguments.push_str(&a);
                        }
                    }
                }
            }
        }
        if let Some(u) = usage {
            self.usage = Some(Usage {
                prompt_tokens: u.prompt,
                completion_tokens: u.completion,
                total_tokens: u.total,
            });
        }
        Ok(fragment)
    }

    #[must_use]
    pub(crate) fn into_completion(self) -> Completion {
        let tool_calls = self
            .tool_calls
            .into_values()
            .map(|buf| ToolCall {
                id: buf.id.unwrap_or_default(),
                function_name: buf.name,
                arguments_json: buf.arguments,
            })
            .collect();
        Completion {
            content: self.content,
            reasoning_content: if self.reasoning_content.is_empty() {
                None
            } else {
                Some(self.reasoning_content)
            },
            tool_calls,
            finish_reason: self.finish_reason,
            usage: self.usage,
        }
    }
}
