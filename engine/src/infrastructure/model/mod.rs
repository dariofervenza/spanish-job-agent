//! The strata model client and its wire codec — the OpenAI-compatible
//! transport every AI capability reaches the model through. Async lives here.

pub mod model_client;
pub(crate) mod strata_wire;
pub(crate) mod wire_models;
