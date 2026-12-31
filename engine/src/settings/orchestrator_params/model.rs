//! The `model` section (Rust-owned): endpoint, credentials reference, the
//! default model id, and per-task overrides. The reasoning-effort vocabularies
//! live in the domain (`crate::domain::model::reasoning`); the sampling/reasoning
//! value objects live in `crate::domain::model::inference`.

use serde::{Deserialize, Serialize};

use crate::domain::model::inference::{ModelSettings, ReasoningSetting, SamplingParams};
use crate::domain::vocabulary::task_type::TaskType;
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

// `TaskOverride` carries the six sampling params INLINE (flat under the task
// in the YAML, with `deny_unknown_fields`): serde's `deny_unknown_fields` is
// inert under `#[serde(flatten)]`, so the resolved-request VO
// (`crate::domain::model::inference::SamplingParams`) can't be flattened in — the
// flat YAML + strict unknown-key rejection require real inline fields. The
// config→domain mapping is `TaskOverride::to_model_settings`.

/// One `model.tasks.<task>` override: an optional model-id override, the
/// sampling params (the same six, inline), and the optional reasoning
/// setting. `model.tasks` beats the prompt-file bundle; the prompt-file
/// bundle beats `model.default_model`.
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

impl TaskOverride {
    /// Maps this config-side override into the domain [`ModelSettings`] the
    /// resolver consumes: the flat sampling fields become the nested VO, and
    /// the model id + reasoning carry over.
    #[must_use]
    pub fn to_model_settings(&self) -> ModelSettings {
        ModelSettings {
            model: self.model.clone(),
            sampling: SamplingParams {
                temperature: self.temperature,
                top_p: self.top_p,
                top_k: self.top_k,
                min_p: self.min_p,
                presence_penalty: self.presence_penalty,
                repetition_penalty: self.repetition_penalty,
            },
            reasoning: self.reasoning.clone(),
        }
    }
}

// `ReasoningSetting` is a DOMAIN type (`crate::domain::model::inference`) — domain
// forbids serde (the architecture purity scan), so settings supplies its
// serialization HERE, replicating the wire shape (`{ effort: <strict string> }`,
// unknown keys rejected). The `LocationPolicyValue` pattern: settings depends
// on the domain type and gives it serde, without serde in domain.
impl<'de> Deserialize<'de> for ReasoningSetting {
    fn deserialize<D>(deserializer: D) -> Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        #[derive(Deserialize)]
        #[serde(deny_unknown_fields)]
        struct Wire {
            #[serde(deserialize_with = "strict_string")]
            effort: String,
        }
        Wire::deserialize(deserializer).map(|wire| ReasoningSetting {
            effort: wire.effort,
        })
    }
}

impl Serialize for ReasoningSetting {
    fn serialize<S>(&self, serializer: S) -> Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        #[derive(Serialize)]
        struct Wire<'a> {
            effort: &'a str,
        }
        Wire {
            effort: &self.effort,
        }
        .serialize(serializer)
    }
}

fn default_endpoint() -> String {
    "http://127.0.0.1:8080/v1".to_string()
}
