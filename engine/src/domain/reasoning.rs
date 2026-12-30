//! The reasoning-effort vocabularies: which effort levels each deployed
//! model serves, and their wire spellings.
//!
//! Pure domain knowledge (no I/O, no serde): the set of levels and their
//! spellings are model-dependent — `qwen4`'s top level is `xhigh`,
//! `mistral5`'s is `max`, and `iq2_xs` serves a `medium` the others lack — so
//! each model the endpoint serves has its own concrete vocabulary implementing
//! [`ReasoningEffort`]. Config validation and the prompt resolver both check an
//! effort against the effective model's vocabulary and fail closed on anything
//! the model does not serve (builder decision 6: never silently drop); the
//! model client (a later feature) sends a level's wire value.

use strum::VariantNames;

/// A model family's reasoning-effort vocabulary: the levels the deployed API
/// serves for the model and their wire spellings.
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

/// Reasoning levels for strata's `mistral5`: `low`, `high`, `max` — its top
/// level is spelled `max`, and it serves no `medium`.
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

/// The reasoning-effort wire values for a model id the strata endpoint serves
/// (the model ids in the deployment's model list), or `None` when the engine
/// does not know the model — reasoning on an unknown model then fails
/// validation (fail-closed) rather than passing an unvalidated value to the
/// API. Model ids are data (config); this registry is the code-side knowledge
/// of which model serves which levels — extending it for a new model is one
/// enum + one arm.
#[must_use]
pub fn reasoning_effort_wire_values(model_id: &str) -> Option<&'static [&'static str]> {
    match model_id {
        "qwen4" => Some(Qwen4ReasoningEffort::wire_values()),
        "mistral5" => Some(Mistral5ReasoningEffort::wire_values()),
        "iq2_xs" => Some(QwenReasoningEffort::wire_values()),
        _ => None,
    }
}
