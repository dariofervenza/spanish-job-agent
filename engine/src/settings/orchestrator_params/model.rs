//! The `model` section (Rust-owned): endpoint, credentials reference, the
//! default model id, per-task overrides, and the reasoning-effort
//! vocabularies of the models the endpoint serves.

use serde::{Deserialize, Serialize};
use strum::VariantNames;

use crate::domain::task_type::TaskType;
use crate::settings::orchestrator_params::strict::{strict_string, strict_string_opt};
use crate::settings::secret::SecretRef;

/// The `model` section (Rust-owned): endpoint, credentials reference, the
/// default model id, and per-task overrides. No `enabled` toggle — the
/// model is the engine's brain.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct ModelSection {
    /// Base URL of the OpenAI-compatible server (strata).
    #[serde(default = "default_endpoint", deserialize_with = "strict_string")]
    pub endpoint: String,
    /// Secret-grammar reference ("" unset, or `env:NAME`); never logged,
    /// never echoed — fetched only at point of use by the model client.
    #[serde(default)]
    pub api_key: SecretRef,
    /// The model id as served by the endpoint; required, non-empty.
    #[serde(default, deserialize_with = "strict_string_opt")]
    pub default_model: Option<String>,
    /// Per-task model/param overrides; keys must be known task ids.
    #[serde(default)]
    pub tasks: ModelTasks,
}

impl Default for ModelSection {
    fn default() -> Self {
        Self {
            endpoint: default_endpoint(),
            api_key: SecretRef::default(),
            default_model: None,
            tasks: ModelTasks::default(),
        }
    }
}

/// `model.tasks`: per-task overrides, one optional entry per canonical task.
/// Unknown task keys are rejected by the struct's `deny_unknown_fields`.
#[derive(Debug, Default, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct ModelTasks {
    /// Override for `extract_offer`.
    #[serde(default)]
    pub extract_offer: Option<TaskOverride>,
    /// Override for `extract_company`.
    #[serde(default)]
    pub extract_company: Option<TaskOverride>,
    /// Override for `evaluate_offer`.
    #[serde(default)]
    pub evaluate_offer: Option<TaskOverride>,
    /// Override for `score_offer`.
    #[serde(default)]
    pub score_offer: Option<TaskOverride>,
    /// Override for `research_company`.
    #[serde(default)]
    pub research_company: Option<TaskOverride>,
    /// Override for `draft_email`.
    #[serde(default)]
    pub draft_email: Option<TaskOverride>,
    /// Override for `classify`.
    #[serde(default)]
    pub classify: Option<TaskOverride>,
    /// Override for `propose_actions`.
    #[serde(default)]
    pub propose_actions: Option<TaskOverride>,
    /// Override for `detect_language`.
    #[serde(default)]
    pub detect_language: Option<TaskOverride>,
    /// Override for `identify_contacts`.
    #[serde(default)]
    pub identify_contacts: Option<TaskOverride>,
}

impl ModelTasks {
    /// The override for `task`, if one is configured (the resolver's
    /// lookup seam; the fixed-key struct rejects unknown task ids).
    #[must_use]
    pub fn get(&self, task: TaskType) -> Option<&TaskOverride> {
        match task {
            TaskType::ExtractOffer => self.extract_offer.as_ref(),
            TaskType::ExtractCompany => self.extract_company.as_ref(),
            TaskType::EvaluateOffer => self.evaluate_offer.as_ref(),
            TaskType::ScoreOffer => self.score_offer.as_ref(),
            TaskType::ResearchCompany => self.research_company.as_ref(),
            TaskType::DraftEmail => self.draft_email.as_ref(),
            TaskType::Classify => self.classify.as_ref(),
            TaskType::ProposeActions => self.propose_actions.as_ref(),
            TaskType::DetectLanguage => self.detect_language.as_ref(),
            TaskType::IdentifyContacts => self.identify_contacts.as_ref(),
        }
    }
}

/// One `model.tasks.<task>` override: an optional model-id override, the
/// sampling params (each optional — unset params are simply not sent), and
/// the optional reasoning setting. `model.tasks` beats the prompt-file
/// bundle; the prompt-file bundle beats `model.default_model`.
#[derive(Debug, Default, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct TaskOverride {
    /// Model-id override for this task.
    #[serde(default, deserialize_with = "strict_string_opt")]
    pub model: Option<String>,
    /// Sampling temperature override (bounds validated on load).
    #[serde(default)]
    pub temperature: Option<f64>,
    /// Nucleus-sampling override.
    #[serde(default)]
    pub top_p: Option<f64>,
    /// Top-k override.
    #[serde(default)]
    pub top_k: Option<i64>,
    /// Min-p override.
    #[serde(default)]
    pub min_p: Option<f64>,
    /// Presence-penalty override.
    #[serde(default)]
    pub presence_penalty: Option<f64>,
    /// Repetition-penalty override.
    #[serde(default)]
    pub repetition_penalty: Option<f64>,
    /// Reasoning setting, used only if the deployed model supports it.
    #[serde(default)]
    pub reasoning: Option<ReasoningSetting>,
}

/// The `reasoning: { effort: ... }` override object.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct ReasoningSetting {
    /// The effort's wire spelling as written in the config; validated at
    /// load against the effective model's vocabulary (the concrete level
    /// type belongs to the model client, a later feature).
    #[serde(deserialize_with = "strict_string")]
    pub effort: String,
}

/// A model family's reasoning-effort vocabulary: the levels the deployed
/// API serves for the model and their wire spellings. The set and the
/// spellings are model-dependent — `qwen4`'s top level is `xhigh`,
/// `mistral5`'s is `max`, and `iq2_xs` serves a `medium` the others lack
/// — so each model the endpoint serves has its own concrete vocabulary
/// implementing this trait. Config validation checks `reasoning.effort`
/// against the effective model's vocabulary and fails on anything the
/// model does not serve (builder decision 6: never silently drop); the
/// model client (a later feature) sends a level's wire value.
pub trait ReasoningEffort {
    /// The wire values the model serves.
    fn wire_values() -> &'static [&'static str];
}

/// Reasoning levels for strata's `qwen4` (the blueprint's model): `low`,
/// `high`, `xhigh` — this model serves no `medium`.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, VariantNames)]
#[strum(serialize_all = "lowercase")]
pub enum Qwen4ReasoningEffort {
    /// Low effort.
    Low,
    /// High effort.
    High,
    /// Maximum effort — `qwen4`'s wire spelling is `xhigh`.
    XHigh,
}

impl ReasoningEffort for Qwen4ReasoningEffort {
    fn wire_values() -> &'static [&'static str] {
        Self::VARIANTS
    }
}

/// Reasoning levels for strata's `mistral5`: `low`, `high`, `max` — its
/// top level is spelled `max`, and it serves no `medium`.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, VariantNames)]
#[strum(serialize_all = "lowercase")]
pub enum Mistral5ReasoningEffort {
    /// Low effort.
    Low,
    /// High effort.
    High,
    /// Maximum effort — `mistral5`'s wire spelling is `max`.
    Max,
}

impl ReasoningEffort for Mistral5ReasoningEffort {
    fn wire_values() -> &'static [&'static str] {
        Self::VARIANTS
    }
}

/// Reasoning levels for strata's `iq2_xs` (the deployment's `qwen` model):
/// `low`, `medium`, `high`.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, VariantNames)]
#[strum(serialize_all = "lowercase")]
pub enum QwenReasoningEffort {
    /// Low effort.
    Low,
    /// Medium effort.
    Medium,
    /// High effort.
    High,
}

impl ReasoningEffort for QwenReasoningEffort {
    fn wire_values() -> &'static [&'static str] {
        Self::VARIANTS
    }
}

/// The reasoning-effort wire values for a model id the strata endpoint
/// serves (the model ids in the deployment's model list), or `None` when
/// the engine does not know the model — reasoning on an unknown model then
/// fails validation (fail-closed) rather than passing an unvalidated value
/// to the API. Model ids are data (config); this registry is the code-side
/// knowledge of which model serves which levels — extending it for a new
/// model is one enum + one arm.
pub(crate) fn reasoning_effort_wire_values(model_id: &str) -> Option<&'static [&'static str]> {
    match model_id {
        "qwen4" => Some(Qwen4ReasoningEffort::wire_values()),
        "mistral5" => Some(Mistral5ReasoningEffort::wire_values()),
        "iq2_xs" => Some(QwenReasoningEffort::wire_values()),
        _ => None,
    }
}

fn default_endpoint() -> String {
    "http://127.0.0.1:8080/v1".to_string()
}
