//! The model-inference value objects: the sampling params, the reasoning
//! setting, and the per-task model settings shared by the config-side task
//! override and the prompt-file's authored bundle.
//!
//! Pure domain — no serde, no I/O. Where these cross the config boundary,
//! settings supplies the serialization (the `LocationPolicyValue` pattern);
//! the resolution policy in [`crate::domain::prompt`] consumes them.

/// The sampling params — the resolved request's effective values. Each is
/// optional; unset params are simply not sent (endpoint/model defaults apply;
/// spec §model). A pure value object: the settings config schema carries the
/// same six inline (flat YAML) and di maps them into this.
#[derive(Clone, Copy, Debug, Default, PartialEq)]
pub struct SamplingParams {
    /// Sampling temperature.
    pub temperature: Option<f64>,
    /// Nucleus sampling.
    pub top_p: Option<f64>,
    /// Top-k.
    pub top_k: Option<i64>,
    /// Min-p.
    pub min_p: Option<f64>,
    /// Presence penalty.
    pub presence_penalty: Option<f64>,
    /// Repetition penalty.
    pub repetition_penalty: Option<f64>,
}

/// The `reasoning: { effort: ... }` setting — the effort's wire spelling,
/// validated against the effective model's vocabulary before it is sent.
/// Serialization is supplied by settings (the domain stays serde-free).
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct ReasoningSetting {
    /// The effort's wire spelling (e.g. `high`); validated on resolve.
    pub effort: String,
}

/// One task's model settings: an optional model-id override, the sampling
/// params, and the optional reasoning setting. This is the shape BOTH the
/// config-side task override and the prompt-file's authored bundle share; the
/// resolver merges them by precedence.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct ModelSettings {
    /// The model-id override, if any.
    pub model: Option<String>,
    /// The sampling params.
    pub sampling: SamplingParams,
    /// The reasoning setting, if any.
    pub reasoning: Option<ReasoningSetting>,
}
