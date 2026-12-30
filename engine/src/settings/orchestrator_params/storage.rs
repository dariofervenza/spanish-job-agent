//! The `storage` section (Go-owned): the single SQLite database location.

use serde::{Deserialize, Serialize};

use crate::settings::orchestrator_params::strict::strict_string_opt;

/// The `storage` section (Go-owned): the single SQLite database location.
#[derive(Debug, Default, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct StorageSection {
    /// Path to the SQLite database file; required, non-empty, relative
    /// paths resolving against the config file's directory.
    #[serde(default, deserialize_with = "strict_string_opt")]
    pub path: Option<String>,
}
