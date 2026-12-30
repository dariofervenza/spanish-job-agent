//! Settings: loads the engine's section of the YAML `config.yaml` file into
//! typed values. A missing or invalid engine section fails startup with a
//! clear error, not a runtime surprise.

use std::fmt;
use std::fs;
use std::path::Path;

use serde::Deserialize;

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
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum LogLevel {
    Debug,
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

#[derive(Deserialize)]
struct ConfigFile {
    rust_engine: RustEngineSection,
    #[serde(default)]
    logging: LoggingSection,
}

#[derive(Deserialize)]
struct RustEngineSection {
    listen: String,
}

#[derive(Default, Deserialize)]
struct LoggingSection {
    level: Option<String>,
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
    let file: ConfigFile = serde_yaml::from_str(&body).map_err(|error| SettingsError::Invalid {
        message: error.to_string(),
    })?;
    validate_listen(&file.rust_engine.listen)?;
    let log_level = parse_log_level(file.logging.level.as_deref())?;
    Ok(EngineSettings {
        listen: file.rust_engine.listen,
        log_level,
    })
}

fn parse_log_level(value: Option<&str>) -> Result<LogLevel, SettingsError> {
    match value {
        None | Some("info") => Ok(LogLevel::Info),
        Some("debug") => Ok(LogLevel::Debug),
        Some("warn") => Ok(LogLevel::Warn),
        Some("error") => Ok(LogLevel::Error),
        Some(other) => Err(SettingsError::Invalid {
            message: format!(
                "logging.level is invalid ({other:?}): expected one of debug, info, warn, error"
            ),
        }),
    }
}

fn validate_listen(listen: &str) -> Result<(), SettingsError> {
    let invalid = |reason: &str| SettingsError::Invalid {
        message: format!("rust_engine.listen is invalid ({reason}): {listen:?}"),
    };
    let (host, port) = listen
        .rsplit_once(':')
        .ok_or_else(|| invalid("expected host:port"))?;
    if host.is_empty() {
        return Err(invalid("host is empty"));
    }
    // u16 parsing bounds the port to 0..=65535; 0 binds an ephemeral port
    // (tests use it), so it is accepted here and tightened by feature #3 later.
    if port.parse::<u16>().is_err() {
        return Err(invalid("port is not a number in 0..=65535"));
    }
    Ok(())
}
