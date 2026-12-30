//! The `logging` section (both binaries; HANDOFF §2 amendment): operational
//! logging goes to stderr — stdout stays the CLI contract channel.

use serde::{Deserialize, Serialize};

use crate::settings::config::LogLevel;

/// The `logging` section (both binaries; HANDOFF §2 amendment): operational
/// logging goes to stderr — stdout stays the CLI contract channel.
#[derive(Debug, Default, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct LoggingSection {
    /// The log level; invalid values fail startup naming `logging.level`.
    #[serde(default)]
    pub level: LogLevel,
}
