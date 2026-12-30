//! The location-policy vocabulary — the geographic scope a work mode's
//! offers must fall in (the deterministic location filter's policy values).
//!
//! A DOMAIN type (pure business vocabulary), like `TaskType`: strum-derived,
//! NO serde — domain forbids serialization (the architecture purity scan
//! enforces it). Settings supplies the serialization: the manual
//! `Deserialize`/`Serialize` impls live in
//! `settings/orchestrator_params/filters.rs`. The matching semantics belong
//! to the later filter-execution feature.

use strum::{Display, EnumString, VariantArray};

/// How one work mode is treated by the deterministic location filter: the
/// geographic scope its offers must fall in. `OnlyArea` uses the config's
/// `allowed_areas`; `Spain`/`Eu` are fixed country/region scopes. The wire
/// form is `snake_case` (`anywhere`, `only_area`, `spain`, `eu`) — strum
/// generates it from the variant names (the single source).
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, Display, EnumString, VariantArray)]
#[strum(serialize_all = "snake_case")]
pub enum LocationPolicyValue {
    /// The offer matches regardless of location.
    Anywhere,
    /// The offer matches only inside the configured `allowed_areas`.
    OnlyArea,
    /// The offer matches only inside Spain.
    Spain,
    /// The offer matches only inside the EU.
    Eu,
}
