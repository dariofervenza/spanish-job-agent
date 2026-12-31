//! The `env:` secret grammar (spec #3): secret-typed config fields store a
//! reference, never a value. Only `""` (unset) or `env:NAME` is accepted;
//! literal secret values are rejected. References are never resolved,
//! retrieved, or logged by settings — the owning infrastructure adapter
//! (connector, SMTP, model client) fetches the referenced env var at point
//! of use, and the fetched value never reaches config echoes, logs, prompts,
//! storage, or output.
//!
//! Serialization IS redaction: [`Serialize`] always emits the display form
//! (`""` or `[redacted]`), so no serialization path can leak an env-var
//! name — and the name is never echoed anywhere; only `[redacted]` is.

use std::fmt;

use serde::de::{self, Visitor};
use serde::{Deserialize, Deserializer, Serialize, Serializer};

use crate::settings::config::SettingsError;

/// A secret-typed config field's value: unset, or a reference to an env var
/// resolved only at point of use.
#[derive(Clone, Debug, Default)]
pub enum SecretRef {
    /// Unset (`""` in the config).
    #[default]
    Unset,
    /// An `env:NAME` reference; `NAME` is fetched by the owning adapter at
    /// point of use and is never stored, echoed, or logged here.
    Env(String),
}

impl SecretRef {
    /// Parses a raw config string: `""` → [`SecretRef::Unset`], or
    /// `env:NAME` with a non-empty `NAME` over `[A-Za-z_][A-Za-z0-9_]*` →
    /// [`SecretRef::Env`]. Anything else — a literal value, `env:` with an
    /// empty or invalid suffix — is an error.
    ///
    /// # Errors
    ///
    /// The sanitized message states the rule violated — it never quotes the
    /// rejected value nor echoes any env-var name.
    pub fn parse(raw: &str) -> Result<SecretRef, SettingsError> {
        parse_reference(raw).map_err(|rule| SettingsError::Invalid {
            message: rule.to_string(),
        })
    }
}

/// Renders a secret for display: unset is `""`, a set reference is
/// `[redacted]`. Never resolves the reference; never emits the env-var name.
#[must_use]
pub fn redact(secret: &SecretRef) -> &'static str {
    match secret {
        SecretRef::Unset => "",
        SecretRef::Env(_) => "[redacted]",
    }
}

impl<'de> Deserialize<'de> for SecretRef {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        deserializer.deserialize_any(SecretRefVisitor)
    }
}

/// String-only visitor: the parse error is raised inside the deserializer
/// call, so `serde_yaml` prefixes it with the dotted field path.
struct SecretRefVisitor;

impl Visitor<'_> for SecretRefVisitor {
    type Value = SecretRef;

    fn expecting(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str("an unset (\"\") or env:NAME secret reference")
    }

    fn visit_str<E: de::Error>(self, value: &str) -> Result<SecretRef, E> {
        parse_reference(value).map_err(de::Error::custom)
    }
}

impl Serialize for SecretRef {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        // Serialization IS redaction: no echo path can leak an env-var name
        // (nor a resolved value — settings never holds one).
        serializer.serialize_str(redact(self))
    }
}

/// The grammar itself, shared by the public [`SecretRef::parse`] and the
/// deserializer. Error messages are rules, never input echoes.
fn parse_reference(raw: &str) -> Result<SecretRef, &'static str> {
    if raw.is_empty() {
        return Ok(SecretRef::Unset);
    }
    let Some(name) = raw.strip_prefix("env:") else {
        return Err("invalid secret reference: expected \"\" (unset) or env:NAME");
    };
    let mut chars = name.chars();
    match chars.next() {
        Some(first) if first.is_ascii_alphabetic() || first == '_' => {}
        _ => {
            return Err("invalid secret reference: env:NAME must start with a letter or underscore")
        }
    }
    if chars.any(|c| !(c.is_ascii_alphanumeric() || c == '_')) {
        return Err(
            "invalid secret reference: env:NAME allows only letters, digits, and underscores",
        );
    }
    Ok(SecretRef::Env(name.to_string()))
}
