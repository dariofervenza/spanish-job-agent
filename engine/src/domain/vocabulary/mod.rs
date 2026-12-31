//! The domain's fixed vocabularies: the canonical AI-task registry and the
//! strum-derived value sets the model and the deterministic filters must
//! choose from (never invent). Pure domain — no serde, no I/O.

pub mod location_policy;
pub mod task_type;
pub mod taxonomy;
pub mod tech_stack;
