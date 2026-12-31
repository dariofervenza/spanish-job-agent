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
