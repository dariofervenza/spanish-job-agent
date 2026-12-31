//! The prompt system: the value objects, the task→prompt→model resolution
//! policy, and the `{{var}}` contract. Pure domain — no I/O, no serde, no
//! logging (the loader in infrastructure does the file work; the resolver is
//! the only producer of a [`ResolvedPrompt`]).
//!
//! The resolution precedence (spec §prompt resolution): the model id is
//! `model.tasks.<task>.model` → the prompt file's `model.model` →
//! `model.default_model`; each sampling/reasoning param is
//! `model.tasks.<task>.<param>` → the prompt file's `model.<param>` → unset
//! (not sent — endpoint/model defaults apply). The config-side override and
//! the prompt-file bundle both arrive as [`ModelSettings`] (di maps the
//! settings schema into it); the templates + variables come from the prompt
//! file's [`PromptContent`].

use std::collections::HashMap;
use std::hash::BuildHasher;
use std::str::FromStr;

use crate::domain::model::inference::{ModelSettings, ReasoningSetting, SamplingParams};
use crate::domain::model::reasoning::reasoning_effort_wire_values;
use crate::domain::vocabulary::task_type::TaskType;

/// One prompt file's content (the parsed + validated `engine/prompts/<task>.yaml`):
/// the templates, the declared variables, and the optional authored model
/// bundle. The infrastructure loader produces it; the resolver consumes it.
#[derive(Clone, Debug)]
pub struct PromptContent {
    /// The task this content serves (the mapping key it was loaded for).
    pub task: TaskType,
    /// The system template (non-empty; `{{name}}` placeholders).
    pub system: String,
    /// The user template (non-empty; `{{name}}` placeholders).
    pub user: String,
    /// Every `{{name}}` the templates use must be declared here (typo guard);
    /// context assembly (a later feature) fills exactly this set.
    pub variables: Vec<String>,
    /// The optional authored model bundle (the task's prompt-file default).
    pub bundle: Option<ModelSettings>,
}

/// The resolved request a later model client (#5) sends: the effective model
/// id + sampling/reasoning (precedence applied), and the prompt file's
/// templates + declared variables.
#[derive(Debug)]
pub struct ResolvedPrompt {
    /// The effective model id (task override → bundle → default).
    pub model: String,
    /// The effective sampling params (override → bundle → unset).
    pub sampling: SamplingParams,
    /// The effective reasoning setting (override → bundle → unset), already
    /// validated against the effective model's vocabulary.
    pub reasoning: Option<ReasoningSetting>,
    /// The system template.
    pub system: String,
    /// The user template.
    pub user: String,
    /// The declared variables (the context-assembly fill contract).
    pub variables: Vec<String>,
}

/// The loaded, validated prompt set — one content per canonical task (a
/// loader fills all ten or fails the whole load). A pure container: the
/// infrastructure loader (through di) fills it; the resolver reads it.
#[derive(Debug, Default)]
pub struct PromptStore {
    files: HashMap<TaskType, PromptContent>,
}

impl PromptStore {
    /// The prompt content for `task`, if loaded.
    #[must_use]
    pub fn get(&self, task: TaskType) -> Option<&PromptContent> {
        self.files.get(&task)
    }

    /// The number of loaded contents (a loader's startup milestone logs it).
    #[must_use]
    pub fn len(&self) -> usize {
        self.files.len()
    }

    /// Whether no content is loaded.
    #[must_use]
    pub fn is_empty(&self) -> bool {
        self.files.is_empty()
    }

    /// Adds a validated content (the loader's fill seam).
    pub(crate) fn insert(&mut self, task: TaskType, content: PromptContent) {
        self.files.insert(task, content);
    }
}

/// A sanitized prompt-system error: names the task + the rule violated, never
/// a secret value. Template text stays out of messages (the logging rule's
/// no-template-text constraint applies to diagnostics too).
#[derive(Debug)]
pub enum PromptError {
    /// A mapped prompt file does not exist.
    MissingFile {
        /// The task whose file is missing.
        task: TaskType,
        /// The resolved path that could not be read.
        path: String,
    },
    /// A mapped prompt file is not valid YAML or lacks a required field.
    Malformed {
        /// The task whose file is malformed.
        task: TaskType,
        /// The serde message (syntax/type information, never a template).
        message: String,
    },
    /// The file's `task` does not equal the mapping key.
    TaskMismatch {
        /// The task whose mapping key points here.
        task: TaskType,
        /// The task id the file declares instead.
        declared: String,
    },
    /// `system` or `user` is empty.
    EmptyTemplate {
        /// The task whose template is empty.
        task: TaskType,
        /// Which template (`system` or `user`).
        field: &'static str,
    },
    /// A `{{name}}` placeholder is not declared in `variables`.
    UndeclaredPlaceholder {
        /// The task whose template carries the placeholder.
        task: TaskType,
        /// The undeclared placeholder name.
        name: String,
    },
    /// The store lacks the task (a loader fills all ten; this guards the seam).
    NotLoaded {
        /// The task absent from the store.
        task: TaskType,
    },
    /// The winning reasoning effort is not served by the effective model
    /// (fail-closed — builder decision 6 extended to the bundle tier).
    InvalidReasoning {
        /// The task whose resolved request carries the effort.
        task: TaskType,
        /// The effort wire spelling that was rejected.
        effort: String,
        /// The effective model id that does not serve it.
        model: String,
    },
}

impl std::fmt::Display for PromptError {
    fn fmt(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::MissingFile { task, path } => {
                write!(formatter, "prompt file for task {task} is missing: {path}")
            }
            Self::Malformed { task, message } => {
                write!(formatter, "prompt file for task {task} is malformed: {message}")
            }
            Self::TaskMismatch { task, declared } => write!(
                formatter,
                "prompt file for task {task} declares task {declared:?} (must match the mapping key)"
            ),
            Self::EmptyTemplate { task, field } => {
                write!(formatter, "prompt file for task {task} has an empty {field} template")
            }
            Self::UndeclaredPlaceholder { task, name } => write!(
                formatter,
                "prompt for task {task} uses {{{{{name}}}}} which is not declared in variables"
            ),
            Self::NotLoaded { task } => {
                write!(formatter, "prompt file for task {task} is not loaded")
            }
            Self::InvalidReasoning { task, effort, model } => write!(
                formatter,
                "prompt for task {task}: reasoning effort {effort:?} is not served by model {model:?}"
            ),
        }
    }
}

impl std::error::Error for PromptError {}

/// The structural checks a prompt must pass (spec §prompt-file structure):
/// the file's declared `task` equals the mapping key, `system`/`user` are
/// non-empty, and every `{{name}}` in the templates is declared in
/// `variables`. Pure — the infrastructure loader calls it after parsing.
///
/// # Errors
///
/// A [`PromptError`] naming the task + the rule violated.
pub fn validate_prompt(
    task: TaskType,
    declared_task: &str,
    system: &str,
    user: &str,
    variables: &[String],
) -> Result<(), PromptError> {
    if TaskType::from_str(declared_task).ok() != Some(task) {
        return Err(PromptError::TaskMismatch {
            task,
            declared: declared_task.to_string(),
        });
    }
    if system.trim().is_empty() {
        return Err(PromptError::EmptyTemplate {
            task,
            field: "system",
        });
    }
    if user.trim().is_empty() {
        return Err(PromptError::EmptyTemplate {
            task,
            field: "user",
        });
    }
    let mut names = placeholders(system);
    names.extend(placeholders(user));
    for name in names {
        if !variables.contains(&name) {
            return Err(PromptError::UndeclaredPlaceholder { task, name });
        }
    }
    Ok(())
}

/// Extracts the `{{name}}` placeholder names from a template — a simple scan
/// (builder decision 7: sufficient for the typo-guard contract; exact
/// escaping/whitespace handling is deferred with the template grammar).
fn placeholders(template: &str) -> Vec<String> {
    let mut names = Vec::new();
    let mut rest = template;
    while let Some(start) = rest.find("{{") {
        rest = &rest[start + 2..];
        let end = rest.find("}}").unwrap_or(rest.len());
        names.push(rest[..end].to_string());
        rest = &rest[end..];
    }
    names
}

/// Resolves the task's effective model/params per the fixed precedence (spec
/// §prompt resolution). `content` is the prompt file's content, `task_override`
/// the config-side override for the task (if any), `default_model` the
/// `model.default_model` fallback (validated non-empty at load).
///
/// # Errors
///
/// [`PromptError::InvalidReasoning`] when the winning reasoning effort is not
/// served by the effective model (fail-closed — builder decision 6 extended to
/// the prompt-bundle tier, which only the resolver can check: it is the place
/// that knows the effective model).
#[must_use = "a resolved prompt that is never sent is a bug"]
pub fn resolve(
    task: TaskType,
    content: &PromptContent,
    task_override: Option<&ModelSettings>,
    default_model: &str,
) -> Result<ResolvedPrompt, PromptError> {
    let bundle = content.bundle.as_ref();

    // Model id: override → bundle → default (required, validated at load).
    // A whitespace-only model id is not a real id either — trim it so it falls
    // back to the default, matching the config side's strict (trimmed) model.
    let model = task_override
        .and_then(|t| t.model.clone())
        .or_else(|| bundle.and_then(|b| b.model.clone()))
        .filter(|m| !m.trim().is_empty())
        .unwrap_or_else(|| default_model.to_string());

    // Sampling: override → bundle → unset, per param.
    let sampling = SamplingParams {
        temperature: task_override
            .and_then(|t| t.sampling.temperature)
            .or_else(|| bundle.and_then(|b| b.sampling.temperature)),
        top_p: task_override
            .and_then(|t| t.sampling.top_p)
            .or_else(|| bundle.and_then(|b| b.sampling.top_p)),
        top_k: task_override
            .and_then(|t| t.sampling.top_k)
            .or_else(|| bundle.and_then(|b| b.sampling.top_k)),
        min_p: task_override
            .and_then(|t| t.sampling.min_p)
            .or_else(|| bundle.and_then(|b| b.sampling.min_p)),
        presence_penalty: task_override
            .and_then(|t| t.sampling.presence_penalty)
            .or_else(|| bundle.and_then(|b| b.sampling.presence_penalty)),
        repetition_penalty: task_override
            .and_then(|t| t.sampling.repetition_penalty)
            .or_else(|| bundle.and_then(|b| b.sampling.repetition_penalty)),
    };

    // Reasoning: override → bundle → unset; the winner must be served by the
    // effective model — a bundle model can shift the effective model away from
    // the load-time check, so the resolver re-checks the winner fail-closed.
    let reasoning = task_override
        .and_then(|t| t.reasoning.clone())
        .or_else(|| bundle.and_then(|b| b.reasoning.clone()));
    if let Some(reasoning) = &reasoning {
        let served = reasoning_effort_wire_values(&model).unwrap_or(&[]);
        if !served.contains(&reasoning.effort.as_str()) {
            return Err(PromptError::InvalidReasoning {
                task,
                effort: reasoning.effort.clone(),
                model,
            });
        }
    }

    Ok(ResolvedPrompt {
        model,
        sampling,
        reasoning,
        system: content.system.clone(),
        user: content.user.clone(),
        variables: content.variables.clone(),
    })
}

/// Substitutes `{{name}}` from `values` in both templates. A declared variable
/// with no value is left as-is (full fail-fast-on-missing is #7's context
/// assembly — spec §prompt resolution).
#[must_use]
pub fn render(
    prompt: &ResolvedPrompt,
    values: &HashMap<String, String, impl BuildHasher>,
) -> (String, String) {
    (
        substitute(&prompt.system, values),
        substitute(&prompt.user, values),
    )
}

/// One template's `{{name}}` substitution: a declared name present in `values`
/// becomes its value; everything else (undeclared name, value-less declaration,
/// unterminated `{{`) is emitted verbatim.
fn substitute(template: &str, values: &HashMap<String, String, impl BuildHasher>) -> String {
    let mut out = String::with_capacity(template.len());
    let mut rest = template;
    while let Some(start) = rest.find("{{") {
        out.push_str(&rest[..start]);
        rest = &rest[start + 2..];
        let end = rest.find("}}").unwrap_or(rest.len());
        let name = &rest[..end];
        if let Some(value) = values.get(name) {
            out.push_str(value);
        } else {
            out.push_str("{{");
            out.push_str(name);
            out.push_str("}}");
        }
        rest = &rest[end..];
    }
    out.push_str(rest);
    out
}
