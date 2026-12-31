//! The model-client world: the request/response value objects a capability
//! sends and receives, the inference settings they carry, and the reasoning
//! vocabularies. Pure domain — no serde, no I/O, no async runtime.

pub mod completions;
pub mod inference;
pub mod messages;
pub mod reasoning;
