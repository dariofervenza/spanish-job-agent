//! The settings layer's config entities: the engine binary's typed settings
//! ([`EngineSettings`]), the shared [`SettingsError`] + [`LogLevel`], and
//! the two loaders — [`load_settings`] (#1's provisional engine-section
//! loader) and [`load_config`] (feature #3's strict whole-file loader
//! against the [`crate::settings::orchestrator_params`] contract).

use std::fmt;
use std::fs;
use std::path::Path;

use serde::{de::DeserializeOwned, Deserialize, Serialize};

use crate::settings::orchestrator_params;
use crate::settings::orchestrator_params::logging::LoggingSection;
use crate::settings::validation::validate_listen;

/// Typed settings for the engine binary.
#[derive(Clone, Debug)]
pub struct EngineSettings {
    /// Address the gRPC server binds to, in `host:port` form.
    pub listen: String,
    /// Level for operational logs (stderr); the CLI contract output
    /// (health `ok`, `error:` diagnostics) is not logged.
    pub log_level: LogLevel,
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

/// Types that can be parsed from a YAML config body. The default method is
/// the single home for the serde-error → [`SettingsError::Invalid`] mapping:
/// every loader gets it through the blanket impl, so the mapping is never
/// duplicated at a call site.
pub(crate) trait ParseYaml: DeserializeOwned {
    /// Parses the YAML `body` into `Self`.
    ///
    /// # Errors
    ///
    /// [`SettingsError::Invalid`] when the body is malformed or violates
    /// the target type — the serde message names the field path.
    fn parse_yaml(body: &str) -> Result<Self, SettingsError> {
        serde_yaml::from_str(body).map_err(|error| SettingsError::Invalid {
            message: error.to_string(),
        })
    }
}

impl<T: DeserializeOwned> ParseYaml for T {}

#[derive(Deserialize)]
struct ConfigFile {
    // #1's lenient loader keeps its own listen-only section: the schema's
    // `RustEngineSection` defaults `listen` (the schema never omits a
    // field), while this loader MUST fail when `listen` is absent — the
    // engine may not silently pick a bind address. The duplicate private
    // `LoggingSection` is gone: the schema's type is used directly.
    rust_engine: RustEngineSection,
    #[serde(default)]
    logging: LoggingSection,
}

#[derive(Deserialize)]
struct RustEngineSection {
    listen: String,
}

/// Loads the engine's `rust_engine` and `logging` sections from the YAML
/// file at `path`.
///
/// Unknown top-level sections (for example `model` and `prompts`) are ignored
/// until their consumers land.
///
/// # Errors
///
/// Returns [`SettingsError::Read`] when the file cannot be read, and
/// [`SettingsError::Invalid`] when the `rust_engine` section is missing,
/// malformed, or carries an invalid `listen` address or `logging.level`.
pub fn load_settings(path: &Path) -> Result<EngineSettings, SettingsError> {
    let body = fs::read_to_string(path).map_err(|error| SettingsError::Read {
        message: error.to_string(),
    })?;
    let file = ConfigFile::parse_yaml(&body)?;
    validate_listen(&file.rust_engine.listen, true)?;
    let log_level = file.logging.level;
    Ok(EngineSettings {
        listen: file.rust_engine.listen,
        log_level,
    })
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
    let body = fs::read_to_string(path).map_err(|error| SettingsError::Read {
        message: error.to_string(),
    })?;
    let config = orchestrator_params::Config::parse(&body)?;
    log::info!("config loaded from {}", path.display());
    Ok(config)
}
