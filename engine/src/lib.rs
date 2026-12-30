//! The Rust engine foundation: the seven-layer DDD scaffold serving the
//! gRPC `NormalizationService` over a pure domain, port-backed
//! infrastructure, an application dispatcher, typed settings, and the `di`
//! composition root.

pub mod api;
pub mod application;
pub mod di;
pub mod domain;
pub mod dto;
pub mod infrastructure;
pub mod settings;

/// Generated from `proto/normalization.proto` (the single source of truth).
///
/// The codegen artifact carries per-item `#[allow(clippy::all)]`, but
/// `clippy::pedantic` is a separate group the generated code cannot satisfy;
/// the allow below covers generated code only — no hand-written code in this
/// crate uses any lint ignore.
pub mod grpc {
    #![allow(clippy::pedantic)]

    tonic::include_proto!("engine.v1");
}
