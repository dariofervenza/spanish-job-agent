//! The `filters` section (Go-owned): the deterministic filter configuration.

use serde::{Deserialize, Serialize};

use crate::settings::orchestrator_params::strict::{strict_string_list, strict_string_list_opt};

/// The `filters` section (Go-owned): the deterministic filter configuration
/// carried over from superseded Features 3/4. Execution semantics are a
/// later feature; this is schema + validation only.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct FiltersSection {
    /// The areas hybrid/on-site offers must be in; empty matches none.
    /// Required — an empty array is valid, an absent key is not.
    #[serde(default, deserialize_with = "strict_string_list_opt")]
    pub allowed_areas: Option<Vec<String>>,
    /// How each work mode is treated by the location filter. Required.
    #[serde(default)]
    pub location_policy: Option<LocationPolicy>,
    /// Job-type restriction; missing/empty means no restriction.
    #[serde(default, deserialize_with = "strict_string_list")]
    pub job_types: Vec<String>,
    /// The score an offer must reach to be draft-eligible (0–100).
    #[serde(default = "default_draft_score_bar")]
    pub draft_score_bar: f64,
    /// The per-category discard lists.
    #[serde(default)]
    pub discard: DiscardSection,
}

impl Default for FiltersSection {
    fn default() -> Self {
        Self {
            allowed_areas: None,
            location_policy: None,
            job_types: Vec::new(),
            draft_score_bar: default_draft_score_bar(),
            discard: DiscardSection::default(),
        }
    }
}

/// `filters.location_policy`: all three work modes are required, each
/// exactly `allow_anywhere` or `allowed_area_only`.
#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct LocationPolicy {
    /// Policy for remote offers.
    pub remote: LocationPolicyValue,
    /// Policy for hybrid offers.
    pub hybrid: LocationPolicyValue,
    /// Policy for on-site offers.
    pub on_site: LocationPolicyValue,
}

/// How one work mode is treated by the deterministic location filter.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Deserialize, Serialize)]
#[serde(rename_all = "snake_case")]
pub enum LocationPolicyValue {
    /// The offer matches regardless of location.
    AllowAnywhere,
    /// The offer matches only inside the allowed areas.
    AllowedAreaOnly,
}

/// `filters.discard`: exactly the five categories; unknown categories are
/// rejected. Present strings are trimmed; order and duplicates preserved.
#[derive(Debug, Default, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct DiscardSection {
    /// Substring-matched salary discard terms.
    #[serde(default, deserialize_with = "strict_string_list")]
    pub salary: Vec<String>,
    /// Substring-matched location discard terms.
    #[serde(default, deserialize_with = "strict_string_list")]
    pub location: Vec<String>,
    /// Substring-matched position discard terms.
    #[serde(default, deserialize_with = "strict_string_list")]
    pub position: Vec<String>,
    /// Exact-matched required-knowledge discard terms.
    #[serde(default, deserialize_with = "strict_string_list")]
    pub required_knowledge: Vec<String>,
    /// Exact-matched technology discard terms.
    #[serde(default, deserialize_with = "strict_string_list")]
    pub technologies: Vec<String>,
}

fn default_draft_score_bar() -> f64 {
    70.0
}
