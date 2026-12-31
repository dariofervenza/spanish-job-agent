//! The section-validation rules of the strict config schema: the per-section
//! checks `Config::validate` delegates to — required-field naming, URL and
//! `host:port` shapes, rate-limit bounds, the enabled gates, the sampling
//! bounds, and the daemon caps. Every error names the dotted field path and
//! the rule violated, and never contains a secret value or env-var name.

use strum::VariantArray as _;

use crate::domain::model::reasoning::reasoning_effort_wire_values;
use crate::domain::vocabulary::task_type::TaskType;
use crate::settings::config::SettingsError;
use crate::settings::orchestrator_params::daemon::DaemonSection;
use crate::settings::orchestrator_params::model::TaskOverride;
use crate::settings::orchestrator_params::portals::{Portal, RateLimit};
use crate::settings::orchestrator_params::prompts::PromptsSection;
use crate::settings::orchestrator_params::smtp::SmtpSection;
use crate::settings::secret::SecretRef;
pub(crate) fn invalid(message: &str) -> SettingsError {
    SettingsError::Invalid {
        message: message.to_string(),
    }
}

/// The `prompts` section's value rule (spec §prompts): every entry's `file`
/// is a non-empty string. Presence + unknown-key rejection are structural
/// (the fixed-key `PromptsSection`); this pins the value. Empty-after-trim
/// is rejected, consistent with the filters lists.
pub(crate) fn validate_prompts(prompts: &PromptsSection) -> Result<(), SettingsError> {
    for &task in TaskType::VARIANTS {
        if let Some(entry) = prompts.get(task) {
            if entry.file.trim().is_empty() {
                return Err(invalid(&format!(
                    "prompts.{task}.file must be a non-empty string"
                )));
            }
        }
    }
    Ok(())
}

/// A conservative `http`/`https` URL check: scheme + non-empty rest, no
/// whitespace. The spec requires "a valid URL with scheme"; full URL
/// validation is a later concern.
pub(crate) fn is_http_url(value: &str) -> bool {
    let rest = value
        .strip_prefix("http://")
        .or_else(|| value.strip_prefix("https://"))
        .unwrap_or("");
    !rest.is_empty() && !rest.chars().any(char::is_whitespace)
}

/// `rust_engine.listen`: `host:port` with a non-empty host and a port in
/// 1–65535 (spec §`rust_engine`). #1's lenient loader — the only caller that
/// ever allowed ephemeral port 0 — is retired, so the strict schema is the
/// single contract. The value is not a secret, so the error may quote it.
pub(crate) fn validate_listen(listen: &str) -> Result<(), SettingsError> {
    let fail = |reason: &str| -> SettingsError {
        invalid(&format!(
            "rust_engine.listen is invalid ({reason}): {listen:?}"
        ))
    };
    let (host, port) = listen
        .rsplit_once(':')
        .ok_or_else(|| fail("expected host:port"))?;
    if host.is_empty() {
        return Err(fail("host is empty"));
    }
    let port: u16 = port.parse().map_err(|_| fail("port is not a number"))?;
    if port == 0 {
        return Err(fail("port must be 1-65535"));
    }
    Ok(())
}

/// One portal's rules: rate-limit bounds + the enabled gate (an enabled
/// portal requires both credential `env:` refs). Error messages quote the
/// field path and the rule — never a credential value or env-var name.
pub(crate) fn validate_portal(name: &str, portal: &Portal) -> Result<(), SettingsError> {
    let path = format!("portals.{name}");
    validate_rate_limit(&path, &portal.rate_limit)?;
    if portal.enabled {
        if !matches!(portal.credentials.username, SecretRef::Env(_)) {
            return Err(invalid(&format!(
                "{path} is enabled but credentials.username is not set (an env:NAME reference is required)"
            )));
        }
        if !matches!(portal.credentials.password, SecretRef::Env(_)) {
            return Err(invalid(&format!(
                "{path} is enabled but credentials.password is not set (an env:NAME reference is required)"
            )));
        }
    }
    Ok(())
}

/// Rate-limit sanity bounds (spec §portals): `requests_per_minute` > 0,
/// `burst` ≥ 1, spacings ≥ 0 with `max_spacing_seconds` ≥
/// `min_spacing_seconds`, `jitter_seconds` ≥ 0, `daily_cap` ≥ 1.
fn validate_rate_limit(path: &str, limit: &RateLimit) -> Result<(), SettingsError> {
    require_positive(
        &format!("{path}.rate_limit.requests_per_minute"),
        limit.requests_per_minute,
    )?;
    require_positive(&format!("{path}.rate_limit.burst"), limit.burst)?;
    require_non_negative(
        &format!("{path}.rate_limit.min_spacing_seconds"),
        limit.min_spacing_seconds,
    )?;
    if limit.max_spacing_seconds < limit.min_spacing_seconds {
        return Err(invalid(&format!(
            "{path}.rate_limit.max_spacing_seconds must be >= min_spacing_seconds"
        )));
    }
    require_non_negative(
        &format!("{path}.rate_limit.jitter_seconds"),
        limit.jitter_seconds,
    )?;
    require_positive(&format!("{path}.rate_limit.daily_cap"), limit.daily_cap)?;
    Ok(())
}

/// `smtp`: port 1–65535 (serde's `u16` rejects the upper overflow; 0 is
/// rejected here) + the enabled gate (host + username/password `env:` refs
/// + `from` all present and valid). Messages never quote secret values.
pub(crate) fn validate_smtp(smtp: &SmtpSection) -> Result<(), SettingsError> {
    if smtp.port == 0 {
        return Err(invalid("smtp.port must be between 1 and 65535"));
    }
    if smtp.enabled {
        if smtp.host.is_empty() {
            return Err(invalid("smtp is enabled but smtp.host is not set"));
        }
        if !matches!(smtp.username, SecretRef::Env(_)) {
            return Err(invalid(
                "smtp is enabled but smtp.username is not set (an env:NAME reference is required)",
            ));
        }
        if !matches!(smtp.password, SecretRef::Env(_)) {
            return Err(invalid(
                "smtp is enabled but smtp.password is not set (an env:NAME reference is required)",
            ));
        }
        if smtp.from.is_empty() {
            return Err(invalid("smtp is enabled but smtp.from is not set"));
        }
    }
    Ok(())
}

/// The daemon's eight bounds (spec §daemon; plan-review R1): non-negative
/// scheduling/caps/counters, `max_retries` 0–5, confidence floor 0–1.
pub(crate) fn validate_daemon(daemon: &DaemonSection) -> Result<(), SettingsError> {
    require_non_negative(
        "daemon.cycle_interval_seconds",
        daemon.cycle_interval_seconds,
    )?;
    require_non_negative("daemon.max_cycles", daemon.max_cycles)?;
    require_non_negative("daemon.max_duration_seconds", daemon.max_duration_seconds)?;
    require_range("daemon.max_retries", daemon.max_retries, 0, 5)?;
    require_non_negative("daemon.max_drafts_per_run", daemon.max_drafts_per_run)?;
    require_non_negative("daemon.max_proposals_per_run", daemon.max_proposals_per_run)?;
    if !(0.0..=1.0).contains(&daemon.proposal_confidence_floor) {
        return Err(invalid(&format!(
            "daemon.proposal_confidence_floor is out of range: {} (expected 0 to 1)",
            daemon.proposal_confidence_floor
        )));
    }
    require_non_negative(
        "daemon.outreach_cooldown_days",
        daemon.outreach_cooldown_days,
    )?;
    Ok(())
}

/// One `model.tasks.<task>` override: a non-empty model id + the sampling
/// bounds + the reasoning effort against the effective model's vocabulary
/// (spec §model; builder decision 6 — an effort the model does not serve
/// fails validation, never drops; the model client omits only UNSET
/// fields). `default_model` picks the vocabulary when the override names
/// no model of its own.
pub(crate) fn validate_task_override(
    task: TaskType,
    task_override: &TaskOverride,
    default_model: Option<&str>,
) -> Result<(), SettingsError> {
    let path = format!("model.tasks.{task}");
    if let Some(model) = &task_override.model {
        if model.is_empty() {
            return Err(invalid(&format!("{path}.model must be a non-empty string")));
        }
    }
    check_f64(
        &format!("{path}.temperature"),
        task_override.temperature,
        "0 to 2",
        |value| (0.0..=2.0).contains(&value),
    )?;
    check_f64(
        &format!("{path}.top_p"),
        task_override.top_p,
        "(0, 1]",
        |value| value > 0.0 && value <= 1.0,
    )?;
    check_i64_at_least(&format!("{path}.top_k"), task_override.top_k, 1)?;
    check_f64(
        &format!("{path}.min_p"),
        task_override.min_p,
        "0 to 1",
        |value| (0.0..=1.0).contains(&value),
    )?;
    check_f64(
        &format!("{path}.presence_penalty"),
        task_override.presence_penalty,
        "-2 to 2",
        |value| (-2.0..=2.0).contains(&value),
    )?;
    check_f64(
        &format!("{path}.repetition_penalty"),
        task_override.repetition_penalty,
        "0 to 2",
        |value| (0.0..=2.0).contains(&value),
    )?;
    if let Some(reasoning) = &task_override.reasoning {
        let effort_path = format!("{path}.reasoning.effort");
        let model_id = task_override
            .model
            .as_deref()
            .or(default_model)
            .unwrap_or_default();
        match reasoning_effort_wire_values(model_id) {
            None => {
                return Err(invalid(&format!(
                    "{effort_path}: model {model_id:?} has no known reasoning-effort vocabulary; remove the reasoning setting or add the model to the registry"
                )));
            }
            Some(values) if !values.contains(&reasoning.effort.as_str()) => {
                return Err(invalid(&format!(
                    "{effort_path}: {:?} is not served by model {model_id:?} (serves: {})",
                    reasoning.effort,
                    values.join(", ")
                )));
            }
            Some(_) => {}
        }
    }
    Ok(())
}

fn check_f64(
    path: &str,
    value: Option<f64>,
    rule: &str,
    in_range: impl Fn(f64) -> bool,
) -> Result<(), SettingsError> {
    match value {
        Some(value) if in_range(value) => Ok(()),
        Some(value) => Err(invalid(&format!(
            "{path} is out of range: {value} (expected {rule})"
        ))),
        None => Ok(()),
    }
}

fn check_i64_at_least(path: &str, value: Option<i64>, min: i64) -> Result<(), SettingsError> {
    match value {
        Some(value) if value >= min => Ok(()),
        Some(value) => Err(invalid(&format!("{path} must be >= {min}: {value}"))),
        None => Ok(()),
    }
}

fn require_non_negative(path: &str, value: i64) -> Result<(), SettingsError> {
    if value < 0 {
        return Err(invalid(&format!("{path} must be >= 0: {value}")));
    }
    Ok(())
}

fn require_positive(path: &str, value: i64) -> Result<(), SettingsError> {
    if value <= 0 {
        return Err(invalid(&format!("{path} must be > 0: {value}")));
    }
    Ok(())
}

fn require_range(path: &str, value: i64, min: i64, max: i64) -> Result<(), SettingsError> {
    if value < min || value > max {
        return Err(invalid(&format!(
            "{path} is out of range: {value} (expected {min} to {max})"
        )));
    }
    Ok(())
}
