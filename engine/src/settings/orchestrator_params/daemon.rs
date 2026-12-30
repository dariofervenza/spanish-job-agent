//! The `daemon` section (Go-owned): research-loop scheduling + caps (#17)
//! and the outreach cooldown (#19).

use serde::{Deserialize, Serialize};

/// The `daemon` section (Go-owned): research-loop scheduling + caps (#17)
/// and the outreach cooldown (#19). Missing → all defaults materialize.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct DaemonSection {
    /// Minimum delay between cycle starts, seconds; 0 disables the delay.
    #[serde(default = "default_cycle_interval_seconds")]
    pub cycle_interval_seconds: i64,
    /// Maximum cycles per run; 0 = unlimited.
    #[serde(default)]
    pub max_cycles: i64,
    /// Maximum wall-clock duration per run, seconds; 0 = unlimited.
    #[serde(default)]
    pub max_duration_seconds: i64,
    /// Per-portal retries per cycle for retryable failures (0–5).
    #[serde(default = "default_max_retries")]
    pub max_retries: i64,
    /// Per-run draft cap.
    #[serde(default = "default_max_drafts_per_run")]
    pub max_drafts_per_run: i64,
    /// Per-run action-proposal cap.
    #[serde(default = "default_max_proposals_per_run")]
    pub max_proposals_per_run: i64,
    /// Minimum confidence to auto-execute a gated proposal (0–1).
    #[serde(default = "default_proposal_confidence_floor")]
    pub proposal_confidence_floor: f64,
    /// No re-outreach to a contact/company within this window, days.
    #[serde(default = "default_outreach_cooldown_days")]
    pub outreach_cooldown_days: i64,
}

impl Default for DaemonSection {
    fn default() -> Self {
        Self {
            cycle_interval_seconds: default_cycle_interval_seconds(),
            max_cycles: 0,
            max_duration_seconds: 0,
            max_retries: default_max_retries(),
            max_drafts_per_run: default_max_drafts_per_run(),
            max_proposals_per_run: default_max_proposals_per_run(),
            proposal_confidence_floor: default_proposal_confidence_floor(),
            outreach_cooldown_days: default_outreach_cooldown_days(),
        }
    }
}

fn default_cycle_interval_seconds() -> i64 {
    1800
}

fn default_max_retries() -> i64 {
    2
}

fn default_max_drafts_per_run() -> i64 {
    10
}

fn default_max_proposals_per_run() -> i64 {
    25
}

fn default_proposal_confidence_floor() -> f64 {
    0.6
}

fn default_outreach_cooldown_days() -> i64 {
    30
}
