//! The conversation value objects for the model-client port: message roles,
//! messages, and tool schemas/calls. Pure data — no serde, no HTTP, no
//! async-runtime imports (domain purity, spec #1).

/// The speaker of a message in a chat-completions conversation.
#[derive(Clone, Debug)]
pub enum MessageRole {
    /// System-level instruction.
    System,
    /// The user (or the assembling capability) turn.
    User,
    /// A prior assistant turn.
    Assistant,
    /// A tool-result turn.
    Tool,
}

/// One message in the ordered conversation.
#[derive(Clone, Debug)]
pub struct Message {
    /// Who speaks.
    pub role: MessageRole,
    /// The message text.
    pub content: String,
    /// `tool` role only: the id of the tool call this result answers. `OpenAI`
    /// requires it on a tool message, and strata's chat template drops a tool
    /// result it cannot correlate with a call (probe-confirmed) — without it the
    /// round-trip silently fails. `None` for every other role.
    pub tool_call_id: Option<String>,
    /// `assistant` role only: the tool calls the assistant requested, echoed
    /// back on the next turn so the model sees its own prior calls. Empty for
    /// every other role.
    pub tool_calls: Vec<ToolCall>,
}

/// An OpenAI-style function/tool schema the model may call.
#[derive(Clone, Debug)]
pub struct ToolDefinition {
    /// The function name.
    pub name: String,
    /// Optional human-readable description.
    pub description: Option<String>,
    /// The parameter schema as a raw JSON-Schema string; parsed to a wire
    /// object only in infrastructure.
    pub parameters_json: String,
}

/// One tool call the model returned. Arguments are kept VERBATIM as the
/// endpoint serialized them — never re-serialized.
#[derive(Clone, Debug, PartialEq)]
pub struct ToolCall {
    /// The endpoint-assigned call id.
    pub id: String,
    /// The function name.
    pub function_name: String,
    /// The raw JSON arguments string, verbatim.
    pub arguments_json: String,
}
