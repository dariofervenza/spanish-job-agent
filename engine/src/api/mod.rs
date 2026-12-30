//! API layer: transport-only gRPC handlers and error mapping. Never imports
//! infrastructure; calls application and maps its errors to gRPC statuses.

pub mod error_mapping;
pub mod normalization;
