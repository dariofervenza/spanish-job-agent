//! The strict `config.yaml` schema: one sectioned file, parsed and validated
//! against the same contract in both binaries (this is the Rust reference
//! implementation of the shared schema, spec #3). One module per top-level
//! section (`model`, `prompts`, `portals`, `smtp`, `storage`, `rust_engine`,
//! `filters`, `daemon`, `profile`, `logging`), plus the strict-string
//! deserialization helpers (`strict`); the document root (`Config` +
//! `RedactedView`) lives in this file. The task registry (`TaskType`) is a
//! domain-layer concept — the schema keys off it.
//!
//! Every section struct rejects unknown keys (`deny_unknown_fields`), so a
//! stray top-level section, portal name, task id, or nested key fails
//! startup with an error naming the field path — which also mechanically
//! enforces the person-owned boundary: `targets`/`discretion` are NOT config
//! sections and are rejected by the same rule (they live in
//! `developer_profile.yaml`).
//!
//! Ownership is per key path (noted on every struct): the Rust engine
//! consumes `model`, `prompts`, and `rust_engine.listen`; the Go
//! orchestrator consumes `rust_engine.address`, `portals`, `smtp`,
//! `storage`, `filters`, `daemon`, and `profile`; `logging` is read by both
//! (the HANDOFF §2 amendment — the tenth top-level section). Both binaries
//! validate the WHOLE file, then materialize only their owned keys — the
//! typed per-binary settings structs are #1/#2's deliverable, not this
//! module's.
//!
//! Loading materializes every optional field's default (a loaded `Config`
//! never omits a field), rejects wrong-typed scalars that `serde_yaml` would
//! silently stringify (`default_model: 42` is an error, not `"42"`), and
//! enforces the required fields (no default) in a post-deserialization pass
//! whose errors name the dotted field path.

mod strict;

pub mod daemon;
pub mod filters;
pub mod logging;
pub mod model;
pub mod portals;
pub mod profile;
pub mod prompts;
pub mod rust_engine;
pub mod smtp;
pub mod storage;

use std::fmt;

use serde::{Deserialize, Serialize};
use strum::VariantArray as _;

use crate::domain::vocabulary::task_type::TaskType;
use crate::settings::config::{ParseYaml, SettingsError};
use crate::settings::orchestrator_params::daemon::DaemonSection;
use crate::settings::orchestrator_params::filters::FiltersSection;
use crate::settings::orchestrator_params::logging::LoggingSection;
use crate::settings::orchestrator_params::model::ModelSection;
use crate::settings::orchestrator_params::portals::PortalsSection;
use crate::settings::orchestrator_params::profile::ProfileSection;
use crate::settings::orchestrator_params::prompts::PromptsSection;
use crate::settings::orchestrator_params::rust_engine::RustEngineSection;
use crate::settings::orchestrator_params::smtp::SmtpSection;
use crate::settings::orchestrator_params::storage::StorageSection;
use crate::settings::validation::{
    invalid, is_http_url, validate_daemon, validate_listen, validate_portal, validate_prompts,
    validate_smtp, validate_task_override,
};

/// The whole validated `config.yaml`: nine schema sections plus `logging`
/// (the HANDOFF §2 amendment). Unknown top-level sections are rejected.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct Config {
    /// The model endpoint, default model id, per-task overrides, and the
    /// API-key secret reference (Rust-owned).
    #[serde(default)]
    pub model: ModelSection,
    /// The task → prompt-file mapping; an entry is required for EVERY
    /// canonical `TaskType` (Rust-owned).
    pub prompts: PromptsSection,
    /// Per-portal accounts + rate limits (Go-owned).
    #[serde(default)]
    pub portals: PortalsSection,
    /// The SMTP sender configuration (Go-owned).
    #[serde(default)]
    pub smtp: SmtpSection,
    /// The single SQLite database location (Go-owned).
    #[serde(default)]
    pub storage: StorageSection,
    /// The engine server described from two sides: `listen` (Rust binds)
    /// and `address` (Go dials) — key-level ownership split, no overlap.
    #[serde(default)]
    pub rust_engine: RustEngineSection,
    /// The deterministic filter configuration (Go-owned); execution is a
    /// later feature.
    #[serde(default)]
    pub filters: FiltersSection,
    /// The research-loop daemon scheduling + caps and the outreach
    /// cooldown (Go-owned).
    #[serde(default)]
    pub daemon: DaemonSection,
    /// The `developer_profile.yaml` location (Go-owned).
    #[serde(default)]
    pub profile: ProfileSection,
    /// Operational logging (both binaries read this; stderr only).
    #[serde(default)]
    pub logging: LoggingSection,
}

impl Config {
    /// Parses the whole file body and validates it against the strict
    /// schema: serde rejects unknown keys, wrong types, and malformed YAML
    /// (errors carry the field path); then the required-field pass runs.
    ///
    /// # Errors
    ///
    /// [`SettingsError::Invalid`] with a sanitized message naming the field
    /// path and the rule violated — never a secret value.
    pub(crate) fn parse(body: &str) -> Result<Self, SettingsError> {
        let config = Self::parse_yaml(body).map_err(|error| SettingsError::Invalid {
            message: error.to_string(),
        })?;
        config.validate()?;
        Ok(config)
    }

    /// The checks serde cannot express: required fields (absent → an error
    /// naming the dotted field path, which serde would report at the
    /// section instead) and, per the spec, the rules each section owns.
    fn validate(&self) -> Result<(), SettingsError> {
        match self.model.default_model.as_deref() {
            None => {
                return Err(invalid(
                    "model.default_model is required (a non-empty string)",
                ));
            }
            Some("") => {
                return Err(invalid("model.default_model must be a non-empty string"));
            }
            Some(_) => {}
        }
        match self.storage.path.as_deref() {
            None => return Err(invalid("storage.path is required (a non-empty string)")),
            Some("") => return Err(invalid("storage.path must be a non-empty string")),
            Some(_) => {}
        }
        if self.filters.allowed_areas.is_none() {
            return Err(invalid(
                "filters.allowed_areas is required (an array of strings; an empty array is valid)",
            ));
        }
        if self.filters.location_policy.is_none() {
            return Err(invalid(
                "filters.location_policy is required (remote, hybrid, on_site)",
            ));
        }

        // model.endpoint: a non-empty http/https URL (spec §model).
        if !is_http_url(&self.model.endpoint) {
            return Err(invalid(
                "model.endpoint must be a non-empty http:// or https:// URL",
            ));
        }
        // model.tasks.<task>: the model-id + sampling bounds + the reasoning
        // effort against the effective model's vocabulary (spec §model;
        // builder decision 6 — an unserved effort fails, never drops).
        for &task in TaskType::VARIANTS {
            if let Some(task_override) = self.model.tasks.get(task) {
                validate_task_override(task, task_override, self.model.default_model.as_deref())?;
            }
        }
        // prompts.<task>.file: a non-empty path (spec §prompts; presence and
        // unknown-key rejection are structural — the fixed-key section).
        validate_prompts(&self.prompts)?;
        // portals: rate-limit bounds + enabled gating (spec §portals).
        for (name, portal) in [
            ("infojobs", &self.portals.infojobs),
            ("tecnoempleo", &self.portals.tecnoempleo),
            ("indeed", &self.portals.indeed),
            ("linkedin", &self.portals.linkedin),
        ] {
            validate_portal(name, portal)?;
        }
        // smtp: port range + enabled gating (spec §smtp).
        validate_smtp(&self.smtp)?;
        // rust_engine: listen host:port (1–65535) + address URL (spec §rust_engine).
        validate_listen(&self.rust_engine.listen)?;
        if !is_http_url(&self.rust_engine.address) {
            return Err(invalid(
                "rust_engine.address must be a valid http:// or https:// URL",
            ));
        }
        // filters.draft_score_bar: 0–10 (owner scale = the offer-score
        // scale; the spec §filters said 0–100 — superseded).
        if !(0.0..=10.0).contains(&self.filters.draft_score_bar) {
            return Err(invalid(&format!(
                "filters.draft_score_bar is out of range: {} (expected 0 to 10)",
                self.filters.draft_score_bar
            )));
        }
        // daemon: the eight bounds (spec §daemon; plan-review R1).
        validate_daemon(&self.daemon)?;
        Ok(())
    }

    /// Returns a redacted `show`-style view of this config: every field
    /// appears with its materialized default, and every secret field renders
    /// redacted (unset `""`, set reference `[redacted]`); env-var names are
    /// never emitted. This is the display form the `config show` CLI (a
    /// later feature) must honor.
    #[must_use]
    pub fn default_view(&self) -> RedactedView<'_> {
        RedactedView { config: self }
    }
}

/// A redacted `show`-style view of a loaded [`Config`] (see
/// [`Config::default_view`]).
#[derive(Debug)]
pub struct RedactedView<'a> {
    config: &'a Config,
}

impl fmt::Display for RedactedView<'_> {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        // Serialization IS redaction ([`SecretRef`]'s `Serialize` emits the
        // display form), so the rendered view cannot leak a secret reference.
        match serde_yaml::to_string(self.config) {
            Ok(rendered) => formatter.write_str(&rendered),
            Err(_) => formatter.write_str("<config view unavailable>"),
        }
    }
}
