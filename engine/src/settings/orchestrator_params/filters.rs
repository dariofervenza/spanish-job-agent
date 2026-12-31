//! The `filters` section (Go-owned): the deterministic filter configuration.

use std::str::FromStr;

use serde::{Deserialize, Serialize};

use crate::domain::vocabulary::location_policy::LocationPolicyValue;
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
    /// The score an offer must reach to be draft-eligible (0–10 — the
    /// offer-score scale; owner override of the spec's 0–100).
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
/// exactly one of `anywhere`, `only_area`, `spain`, `eu` — the geographic
/// scope that work mode's offers must fall in. (Owner directive superseded
/// spec §filters' two-value list; the spec is provisional — see ledger.)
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

// `LocationPolicyValue` is a DOMAIN type (`src/domain/location_policy.rs`) —
// domain forbids serde (the architecture purity scan), so its serialization
// is provided HERE (settings) via strum's FromStr/Display. This is the
// "domain type + settings-supplied serialization" pattern: settings depends
// on the domain type and gives it serde, without putting serde in domain.
impl<'de> Deserialize<'de> for LocationPolicyValue {
    fn deserialize<D>(deserializer: D) -> Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        let s = <String as Deserialize>::deserialize(deserializer)?;
        Self::from_str(&s).map_err(serde::de::Error::custom)
    }
}

impl Serialize for LocationPolicyValue {
    fn serialize<S>(&self, serializer: S) -> Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        serializer.serialize_str(&self.to_string())
    }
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
    7.0
}
