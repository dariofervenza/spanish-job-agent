//! The `smtp` section (Go-owned): the sender configuration.

use serde::{Deserialize, Serialize};

use crate::settings::orchestrator_params::strict::strict_string;
use crate::settings::secret::SecretRef;

/// The `smtp` section (Go-owned): the sender configuration. `enabled: true`
/// requires host + username/password refs + `from`.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct SmtpSection {
    /// Whether the approval workflow may send (the only send path, #21).
    #[serde(default)]
    pub enabled: bool,
    /// The SMTP host.
    #[serde(default = "default_smtp_host", deserialize_with = "strict_string")]
    pub host: String,
    /// The SMTP port (STARTTLS default 587), 1–65535.
    #[serde(default = "default_smtp_port")]
    pub port: u16,
    /// The SMTP username secret reference.
    #[serde(default)]
    pub username: SecretRef,
    /// The SMTP password secret reference (Gmail app password).
    #[serde(default)]
    pub password: SecretRef,
    /// The sender address — a plain string, not a secret reference.
    #[serde(default, deserialize_with = "strict_string")]
    pub from: String,
}

impl Default for SmtpSection {
    fn default() -> Self {
        Self {
            enabled: false,
            host: default_smtp_host(),
            port: default_smtp_port(),
            username: SecretRef::default(),
            password: SecretRef::default(),
            from: String::new(),
        }
    }
}

fn default_smtp_host() -> String {
    "smtp.gmail.com".to_string()
}

fn default_smtp_port() -> u16 {
    587
}
