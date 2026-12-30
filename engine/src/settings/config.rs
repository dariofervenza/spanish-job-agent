//! The settings layer's config entities: the engine binary's typed settings
//! ([`EngineSettings`]), the shared [`SettingsError`] + [`LogLevel`], and
//! the loaders — [`load_engine_settings`] (the engine binary's startup
//! loader: strict whole-file validation + typed materialization) and
//! [`load_config`] (feature #3's strict whole-file loader against the
//! [`crate::settings::orchestrator_params`] contract).

use std::fmt;
use std::fs;
use std::path::Path;

use serde::{de::DeserializeOwned, Deserialize, Serialize};

use crate::settings::orchestrator_params;

/// Typed settings for the engine binary.
#[derive(Clone, Debug)]
pub struct EngineSettings {
    /// Address the gRPC server binds to, in `host:port` form.
    pub listen: String,
    /// Level for operational logs (stderr); the CLI contract output
    /// (health `ok`, `error:` diagnostics) is not logged.
    pub log_level: LogLevel,
}

impl EngineSettings {
    /// Materializes the engine's typed runtime view from a validated strict
    /// `Config` — only the keys the engine binary consumes:
    /// `rust_engine.listen` + the shared `logging.level` (spec #3's
    /// ownership split).
    ///
    /// The full typed materializer (model/prompts fields + the no-accessor
    /// tests) is #1's follow-up per builder decision 1 — no consumer exists
    /// yet.
    #[must_use]
    pub fn from_config(config: &orchestrator_params::Config) -> Self {
        Self {
            listen: config.rust_engine.listen.clone(),
            log_level: config.logging.level,
        }
    }
}

/// An operational logging level (never the CLI contract output).
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Deserialize, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum LogLevel {
    Debug,
    #[default]
    Info,
    Warn,
    Error,
}

/// Why the engine configuration could not be loaded.
#[derive(Clone, Debug)]
pub enum SettingsError {
    /// The configuration file could not be read.
    Read {
        /// Human-readable description of the read failure.
        message: String,
    },
    /// The configuration file was read, but the engine section is missing or invalid.
    Invalid {
        /// Human-readable description of the invalid configuration.
        message: String,
    },
}

impl fmt::Display for SettingsError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Read { message } => write!(formatter, "failed to read config file: {message}"),
            Self::Invalid { message } => write!(formatter, "invalid configuration: {message}"),
        }
    }
}

impl std::error::Error for SettingsError {}

/// Loading YAML into typed values: the two steps every YAML-consuming
/// loader performs — read the file, parse the body — with the `fs` /
/// `serde_yaml` calls in one home. Errors are RAW (`io::Error`,
/// `serde_yaml::Error`): each caller maps them to its OWN domain error
/// (`SettingsError` for config, `PromptError` for the prompt loader) — the
/// two domains must not share an error type, so the trait stays neutral.
pub(crate) trait ParseYaml: DeserializeOwned {
    /// Reads the YAML file at `path` into a String.
    fn read_yaml(path: &Path) -> Result<String, std::io::Error> {
        fs::read_to_string(path)
    }

    /// Parses the YAML `body` into `Self`.
    fn parse_yaml(body: &str) -> Result<Self, serde_yaml::Error> {
        serde_yaml::from_str(body)
    }
}

impl<T: DeserializeOwned> ParseYaml for T {}

/// Loads and strictly validates the WHOLE `config.yaml` at `path`, then
/// materializes the engine binary's typed settings ([`EngineSettings`]).
///
/// # Errors
///
/// Returns [`SettingsError::Read`] when the file cannot be read, and
/// [`SettingsError::Invalid`] when the YAML is malformed or violates the
/// strict schema (unknown section/key, wrong type, missing required field,
/// out-of-range value) — each error names the field path and never contains
/// a secret value.
pub fn load_engine_settings(path: &Path) -> Result<EngineSettings, SettingsError> {
    let config = load_config(path)?;
    Ok(EngineSettings::from_config(&config))
}

/// Loads and strictly validates the WHOLE `config.yaml` at `path` against
/// the shared schema ([`crate::settings::orchestrator_params::Config`]) — the same
/// contract both binaries enforce (feature #3). Relative paths inside the
/// file resolve against the config file's directory in the consumers; this
/// loader only parses and validates.
///
/// # Errors
///
/// Returns [`SettingsError::Read`] when the file cannot be read, and
/// [`SettingsError::Invalid`] when the YAML is malformed or violates the
/// strict schema (unknown section/key, wrong type, missing required field) —
/// each error names the field path and never contains a secret value.
pub fn load_config(path: &Path) -> Result<orchestrator_params::Config, SettingsError> {
    let body =
        orchestrator_params::Config::read_yaml(path).map_err(|error| SettingsError::Read {
            message: error.to_string(),
        })?;
    let config = orchestrator_params::Config::parse(&body)?;
    log::info!("config loaded from {}", path.display());
    Ok(config)
}
