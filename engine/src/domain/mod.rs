//! Pure domain layer: aggregates, value objects, ports, and typed errors.
//! Synchronous and pure — no I/O, no async runtime, no serialization.

pub mod completions;
pub mod error;
pub mod inference;
pub mod job;
pub mod location_policy;
pub mod messages;
pub mod ports;
pub mod prompt;
pub mod reasoning;
pub mod task_type;
pub mod taxonomy;
pub mod tech_stack;
