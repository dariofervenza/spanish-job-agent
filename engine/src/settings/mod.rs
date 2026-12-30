//! Settings: loads the engine's section of the YAML `config.yaml` file into
//! typed values. A missing or invalid engine section fails startup with a
//! clear error, not a runtime surprise.
//!
//! The layer's entities live in named submodules: `config` — the engine's
//! typed settings ([`config::EngineSettings`]), the shared
//! [`config::SettingsError`] + [`config::LogLevel`], and the loaders
//! [`config::load_settings`], [`config::load_config`]); `orchestrator_params`
//! — the strict whole-file schema both binaries validate against (the Rust
//! reference implementation of the shared `config.yaml` contract, feature
//! #3), one module per section; `secret` — the
//! `env:` secret grammar; `validation` — the section-validation rules. The
//! typed per-binary materializers (`EngineSettings`, Go's `Settings` in #2)
//! are built from that schema.

pub mod config;
pub mod orchestrator_params;
pub mod secret;
mod validation;
