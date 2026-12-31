//! The file-backed prompt source: reads + structurally validates every prompt
//! file, implementing the domain's [`AbstractPromptSource`] port. The fs I/O +
//! serde parsing live here; the structural rules ([`validate_prompt`]) and the
//! resolution policy are domain ([`crate::domain::prompt`]).
//!
//! Decoupled from settings (strict hexagonal): di resolves each task's prompt
//! path and hands the source a plain `task -> path` map, and the file's
//! `model:` bundle is parsed by this module's OWN wire struct (mirroring the
//! config override's shape) rather than reusing settings' `TaskOverride`. The
//! cost is a duplicated sampling-field list + reading YAML directly instead of
//! through the settings `ParseYaml` trait; the benefit is that infrastructure
//! imports NO settings type.

use std::collections::HashMap;
use std::fs;
use std::path::PathBuf;

use serde::Deserialize;

use crate::domain::model::inference::{ModelSettings, ReasoningSetting, SamplingParams};
use crate::domain::ports::AbstractPromptSource;
use crate::domain::prompt::{validate_prompt, PromptContent, PromptError};
use crate::domain::vocabulary::task_type::TaskType;

/// One parsed prompt file (`engine/prompts/<task>.yaml`). Owned by this module
/// (not settings): the `model` bundle is [`BundleWire`].
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct PromptFileWire {
    /// The task id this file declares — must match the mapping key.
    task: String,
    /// The optional per-task model bundle (the authored task default).
    #[serde(default)]
    model: Option<BundleWire>,
    /// The system template (non-empty; `{{name}}` placeholders).
    system: String,
    /// The user template (non-empty; `{{name}}` placeholders).
    user: String,
    /// Every `{{name}}` the templates use must be declared here (typo guard).
    variables: Vec<String>,
}

/// The prompt file's `model:` bundle — the same flat shape as a config task
/// override, defined HERE (not reused from settings) so infrastructure imports
/// no settings type. The sampling fields mirror `TaskOverride`'s inline six.
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct BundleWire {
    /// Model-id override.
    #[serde(default)]
    model: Option<String>,
    /// Sampling temperature.
    #[serde(default)]
    temperature: Option<f64>,
    /// Nucleus sampling.
    #[serde(default)]
    top_p: Option<f64>,
    /// Top-k.
    #[serde(default)]
    top_k: Option<i64>,
    /// Min-p.
    #[serde(default)]
    min_p: Option<f64>,
    /// Presence penalty.
    #[serde(default)]
    presence_penalty: Option<f64>,
    /// Repetition penalty.
    #[serde(default)]
    repetition_penalty: Option<f64>,
    /// Reasoning setting — the domain type; settings supplies its serde, so
    /// this module still imports no settings type (trait resolution finds it).
    #[serde(default)]
    reasoning: Option<ReasoningSetting>,
}

/// Maps the flat bundle wire into the domain [`ModelSettings`] (nested sampling).
fn bundle_to_model_settings(bundle: BundleWire) -> ModelSettings {
    ModelSettings {
        model: bundle.model,
        sampling: SamplingParams {
            temperature: bundle.temperature,
            top_p: bundle.top_p,
            top_k: bundle.top_k,
            min_p: bundle.min_p,
            presence_penalty: bundle.presence_penalty,
            repetition_penalty: bundle.repetition_penalty,
        },
        reasoning: bundle.reasoning,
    }
}

/// The file-backed prompt source: reads + parses + structurally validates each
/// task's prompt file, returning the domain [`PromptContent`]. di resolves the
/// `task -> path` map (from the config) and hands it in — di is the only place
/// infrastructure is instantiated.
pub struct FilePromptSource {
    paths: HashMap<TaskType, PathBuf>,
}

impl FilePromptSource {
    /// Builds a source over a resolved `task -> prompt-file path` map.
    #[must_use]
    pub fn new(paths: HashMap<TaskType, PathBuf>) -> Self {
        Self { paths }
    }
}

impl AbstractPromptSource for FilePromptSource {
    fn load(&self, task: TaskType) -> Result<PromptContent, PromptError> {
        let path = self
            .paths
            .get(&task)
            .ok_or(PromptError::NotLoaded { task })?;
        let body = fs::read_to_string(path).map_err(|_| PromptError::MissingFile {
            task,
            path: path.display().to_string(),
        })?;
        let file: PromptFileWire =
            serde_yaml::from_str(&body).map_err(|error| PromptError::Malformed {
                task,
                message: error.to_string(),
            })?;
        validate_prompt(task, &file.task, &file.system, &file.user, &file.variables)?;
        log::debug!("loaded {task} from {}", path.display());
        Ok(PromptContent {
            task,
            system: file.system,
            user: file.user,
            variables: file.variables,
            bundle: file.model.map(bundle_to_model_settings),
        })
    }
}
