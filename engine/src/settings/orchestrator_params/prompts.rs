//! The `prompts` section (Rust-owned): the task → prompt-file mapping.

use serde::{Deserialize, Serialize};

use crate::domain::vocabulary::task_type::TaskType;
use crate::settings::orchestrator_params::strict::strict_string;

/// The `prompts` section (Rust-owned): one entry per canonical task, each a
/// non-empty path to the prompt YAML (filename = task id). Required map —
/// every `TaskType` must have an entry; unknown task keys are rejected.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct PromptsSection {
    /// The `extract_offer` prompt file entry.
    pub extract_offer: PromptEntry,
    /// The `extract_company` prompt file entry.
    pub extract_company: PromptEntry,
    /// The `evaluate_offer` prompt file entry.
    pub evaluate_offer: PromptEntry,
    /// The `score_offer` prompt file entry.
    pub score_offer: PromptEntry,
    /// The `research_company` prompt file entry.
    pub research_company: PromptEntry,
    /// The `draft_email` prompt file entry.
    pub draft_email: PromptEntry,
    /// The `classify` prompt file entry.
    pub classify: PromptEntry,
    /// The `propose_actions` prompt file entry.
    pub propose_actions: PromptEntry,
    /// The `detect_language` prompt file entry.
    pub detect_language: PromptEntry,
    /// The `identify_contacts` prompt file entry.
    pub identify_contacts: PromptEntry,
}

impl PromptsSection {
    /// The entry for `task` (the loader's + the validator's lookup seam;
    /// the fixed-key struct guarantees every canonical task has one).
    #[must_use]
    pub fn get(&self, task: TaskType) -> Option<&PromptEntry> {
        match task {
            TaskType::ExtractOffer => Some(&self.extract_offer),
            TaskType::ExtractCompany => Some(&self.extract_company),
            TaskType::EvaluateOffer => Some(&self.evaluate_offer),
            TaskType::ScoreOffer => Some(&self.score_offer),
            TaskType::ResearchCompany => Some(&self.research_company),
            TaskType::DraftEmail => Some(&self.draft_email),
            TaskType::Classify => Some(&self.classify),
            TaskType::ProposeActions => Some(&self.propose_actions),
            TaskType::DetectLanguage => Some(&self.detect_language),
            TaskType::IdentifyContacts => Some(&self.identify_contacts),
        }
    }
}

/// One `prompts.<task>` entry: the path to the task's prompt YAML, relative
/// paths resolving against the config file's directory.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct PromptEntry {
    /// Path to the prompt YAML file.
    #[serde(deserialize_with = "strict_string")]
    pub file: String,
}
