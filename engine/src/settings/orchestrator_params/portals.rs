//! The `portals` section (Go-owned): portal accounts + rate limits.

use serde::{Deserialize, Serialize};

use crate::settings::secret::SecretRef;

/// The `portals` section (Go-owned): exactly the four known portals;
/// unknown portal names are rejected. Missing portal → materialized
/// defaults (disabled, unset credentials, conservative rate limits).
#[derive(Debug, Default, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct PortalsSection {
    /// The `InfoJobs` portal settings.
    #[serde(default)]
    pub infojobs: Portal,
    /// The `Tecnoempleo` portal settings.
    #[serde(default)]
    pub tecnoempleo: Portal,
    /// The `Indeed` portal settings.
    #[serde(default)]
    pub indeed: Portal,
    /// The `LinkedIn` portal settings.
    #[serde(default)]
    pub linkedin: Portal,
}

/// One portal's settings: the enabled toggle, the credential secret refs,
/// and the bot-avoidance rate limits.
#[derive(Debug, Default, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct Portal {
    /// Whether the connector may run; `true` requires both credential refs.
    #[serde(default)]
    pub enabled: bool,
    /// The portal account credential references.
    #[serde(default)]
    pub credentials: Credentials,
    /// The token-bucket + spacing + daily-cap rate limits.
    #[serde(default)]
    pub rate_limit: RateLimit,
}

/// A portal account's credentials: secret-grammar refs only ("" unset or
/// `env:NAME`); literal values are rejected. The exact per-portal shape may
/// be extended by connector specs as a deliberate schema change.
#[derive(Debug, Default, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct Credentials {
    /// The username secret reference.
    #[serde(default)]
    pub username: SecretRef,
    /// The password secret reference.
    #[serde(default)]
    pub password: SecretRef,
}

/// One portal's bot-avoidance rate limits (defaults are conservative
/// starting points; exact numbers are product-owner tuning per portal).
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct RateLimit {
    /// Token-bucket refill rate (requests per minute, > 0).
    #[serde(default = "default_requests_per_minute")]
    pub requests_per_minute: i64,
    /// Token-bucket capacity (≥ 1).
    #[serde(default = "default_burst")]
    pub burst: i64,
    /// Lower bound between requests, seconds (≥ 0).
    #[serde(default = "default_min_spacing_seconds")]
    pub min_spacing_seconds: i64,
    /// Upper bound between requests, seconds (≥ `min_spacing_seconds`).
    #[serde(default = "default_max_spacing_seconds")]
    pub max_spacing_seconds: i64,
    /// Extra uniform random delay, seconds, in [0, `jitter_seconds`] (≥ 0).
    #[serde(default = "default_jitter_seconds")]
    pub jitter_seconds: i64,
    /// Maximum requests per portal per day (≥ 1).
    #[serde(default = "default_daily_cap")]
    pub daily_cap: i64,
}

impl Default for RateLimit {
    fn default() -> Self {
        Self {
            requests_per_minute: default_requests_per_minute(),
            burst: default_burst(),
            min_spacing_seconds: default_min_spacing_seconds(),
            max_spacing_seconds: default_max_spacing_seconds(),
            jitter_seconds: default_jitter_seconds(),
            daily_cap: default_daily_cap(),
        }
    }
}

fn default_requests_per_minute() -> i64 {
    2
}

fn default_burst() -> i64 {
    5
}

fn default_min_spacing_seconds() -> i64 {
    30
}

fn default_max_spacing_seconds() -> i64 {
    120
}

fn default_jitter_seconds() -> i64 {
    30
}

fn default_daily_cap() -> i64 {
    200
}
