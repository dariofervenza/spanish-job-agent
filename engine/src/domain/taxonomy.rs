//! The AI-task output taxonomies — the fixed value sets the model must choose
//! from (never invent), defined in domain as the canonical single source.
//!
//! strum-derived (Display/EnumString/VariantArray, `snake_case` wire forms);
//! NO serde — domain forbids serialization (the purity scan enforces it).
//! Where a taxonomy crosses the config/output boundary, settings supplies the
//! serialization (the `LocationPolicyValue` manual-impl pattern). The
//! matching/injection semantics belong to the consuming features (#7
//! extraction, #8 scoring); these enums are the shared vocabulary.

use strum::{Display, EnumString, VariantArray};

/// The offer's role family (the `classify` task) — matched against
/// `filters.job_types`. The model must choose one; `Other` is the only escape
/// (it never invents a new family).
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, Display, EnumString, VariantArray)]
#[strum(serialize_all = "snake_case")]
pub enum JobType {
    /// Backend / server-side development.
    Backend,
    /// Frontend / client-side development.
    Frontend,
    /// Full-stack (both ends).
    Fullstack,
    /// DevOps / SRE / platform / infrastructure.
    Devops,
    /// Data engineering / analytics / data science.
    Data,
    /// Mobile development (iOS / Android / cross-platform).
    Mobile,
    /// QA / testing / test automation.
    Qa,
    /// Security engineering / `AppSec`.
    Security,
    /// ML / AI engineering.
    MlAi,
    /// Any other role — the explicit escape; the model must not invent new ones.
    Other,
}

/// The offer's work mode (`extract_offer` / `classify`).
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, Display, EnumString, VariantArray)]
#[strum(serialize_all = "snake_case")]
pub enum WorkMode {
    /// Fully remote.
    Remote,
    /// Hybrid (some on-site).
    Hybrid,
    /// Fully on-site.
    OnSite,
}

/// A detected language (`detect_language`). Wire forms are the ISO-style codes
/// (`es` / `en` / `other`), matching #7's contract.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, Display, EnumString, VariantArray)]
#[strum(serialize_all = "snake_case")]
pub enum Language {
    /// Spanish.
    Es,
    /// English.
    En,
    /// Any other language.
    Other,
}

/// The evaluation outcome (`evaluate_offer`).
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, Display, EnumString, VariantArray)]
#[strum(serialize_all = "snake_case")]
pub enum Verdict {
    /// Strong fit — shortlist.
    Shortlist,
    /// Partial fit — held for human review.
    NeedsReview,
    /// Poor fit — discard.
    Discard,
}

/// A company's classification (`extract_company`).
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, Display, EnumString, VariantArray)]
#[strum(serialize_all = "snake_case")]
pub enum Classification {
    /// Active — operating / hiring now.
    Active,
    /// Potential — not hiring now, but a target.
    Potential,
}
