//! The `rust_engine` section: one server from two sides — `listen` (Rust
//! binds, Rust-owned) and `address` (Go dials, Go-owned).

use serde::{Deserialize, Serialize};

use crate::settings::orchestrator_params::strict::strict_string;

/// The `rust_engine` section: one server from two sides — `listen` is
/// Rust's bind address (Rust-owned), `address` is what Go dials (Go-owned).
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct RustEngineSection {
    /// The address the engine binds, `host:port` (port 1–65535).
    #[serde(default = "default_listen", deserialize_with = "strict_string")]
    pub listen: String,
    /// The URL Go dials (a valid `http`/`https` URL).
    #[serde(default = "default_address", deserialize_with = "strict_string")]
    pub address: String,
}

impl Default for RustEngineSection {
    fn default() -> Self {
        Self {
            listen: default_listen(),
            address: default_address(),
        }
    }
}

fn default_listen() -> String {
    "0.0.0.0:50051".to_string()
}

fn default_address() -> String {
    "http://127.0.0.1:50051".to_string()
}
