//! The `profile` section (Go-owned): the `developer_profile.yaml` location.

use serde::{Deserialize, Serialize};

use crate::settings::orchestrator_params::strict::strict_string;

/// The `profile` section (Go-owned): the `developer_profile.yaml` location.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct ProfileSection {
    /// Path to the profile file; relative paths resolve against the config
    /// file's directory. Person-owned `targets`/`discretion` live there,
    /// never in `config.yaml`.
    #[serde(default = "default_profile_path", deserialize_with = "strict_string")]
    pub path: String,
}

impl Default for ProfileSection {
    fn default() -> Self {
        Self {
            path: default_profile_path(),
        }
    }
}

fn default_profile_path() -> String {
    "developer_profile.yaml".to_string()
}
