//! Pure domain layer: aggregates, value objects, ports, and typed errors.
//! Synchronous and pure — no I/O, no async runtime, no serialization.

pub mod error;
pub mod job;
pub mod ports;
pub mod task_type;
