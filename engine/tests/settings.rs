//! Settings-layer tests: the engine binary's typed settings materialize
//! from the validated strict `config.yaml` (feature #3's loader). #1's
//! lenient section loader is retired — the whole file is validated against
//! the shared schema, and the engine materializes only its owned runtime
//! keys (`rust_engine.listen` + the shared `logging.level`).
use base_engine::settings::config::{
    load_engine_settings, EngineSettings, LogLevel, SettingsError,
};
use std::fs;
use std::path::PathBuf;
use std::sync::atomic::{AtomicUsize, Ordering};

static COUNTER: AtomicUsize = AtomicUsize::new(0);

fn temp_config(body: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "engine_settings_{}_{:?}",
        std::process::id(),
        COUNTER.fetch_add(1, Ordering::SeqCst)
    ));
    fs::create_dir_all(&dir).unwrap();
    let path = dir.join("config.yaml");
    fs::write(&path, body).unwrap();
    path
}

/// The strict schema's required keys (same fixture shape as
/// `tests/config_schema.rs` — separate test crate, so repeated here). The
/// prompt files need not exist: this suite exercises the config loader,
/// not the prompt store.
fn full_valid_config() -> String {
    r#"
model:
  default_model: qwen4
prompts:
  extract_offer:    { file: "engine/prompts/extract_offer.yaml" }
  extract_company:  { file: "engine/prompts/extract_company.yaml" }
  evaluate_offer:   { file: "engine/prompts/evaluate_offer.yaml" }
  score_offer:      { file: "engine/prompts/score_offer.yaml" }
  research_company: { file: "engine/prompts/research_company.yaml" }
  draft_email:      { file: "engine/prompts/draft_email.yaml" }
  classify:         { file: "engine/prompts/classify.yaml" }
  propose_actions:  { file: "engine/prompts/propose_actions.yaml" }
  detect_language:  { file: "engine/prompts/detect_language.yaml" }
  identify_contacts: { file: "engine/prompts/identify_contacts.yaml" }
storage:
  path: "data/job-agent.db"
filters:
  allowed_areas: ["Vigo", "Pontevedra"]
  location_policy:
    remote: "anywhere"
    hybrid: "only_area"
    on_site: "only_area"
"#
    .to_string()
}

#[test]
fn valid_config_materializes_engine_settings() {
    let body = full_valid_config() + "\nrust_engine:\n  listen: \"127.0.0.1:50051\"\n";
    let settings: EngineSettings = load_engine_settings(&temp_config(&body)).unwrap();
    assert_eq!(settings.listen, "127.0.0.1:50051");
    assert_eq!(settings.log_level, LogLevel::Info);
}

#[test]
fn go_owned_sections_do_not_block_engine_startup() {
    // Both binaries validate the WHOLE file; the engine materializes only
    // its owned keys — Go-owned sections present and valid must not block.
    let body = full_valid_config()
        + "\nportals:\n  infojobs:\n    enabled: false\nsmtp:\n  enabled: false\ndaemon:\n  max_retries: 1\n";
    let settings = load_engine_settings(&temp_config(&body)).unwrap();
    assert_eq!(settings.listen, "0.0.0.0:50051"); // the default
}

#[test]
fn missing_rust_engine_section_materializes_default_listen() {
    // #1's "missing section fails startup" is superseded: feature #3
    // materializes the spec default (engine README promised this).
    let settings = load_engine_settings(&temp_config(&full_valid_config())).unwrap();
    assert_eq!(settings.listen, "0.0.0.0:50051");
}

#[test]
fn ephemeral_port_zero_is_rejected() {
    // The strict schema tightens #1's ephemeral-port allowance: port 1-65535
    // (spec §rust_engine).
    let body = full_valid_config() + "\nrust_engine:\n  listen: \"127.0.0.1:0\"\n";
    let error = load_engine_settings(&temp_config(&body)).unwrap_err();
    assert!(matches!(error, SettingsError::Invalid { .. }));
    assert!(error.to_string().contains("rust_engine.listen"));
}

#[test]
fn invalid_listen_address_fails_startup() {
    let body = full_valid_config() + "\nrust_engine:\n  listen: \"not-an-address\"\n";
    assert!(matches!(
        load_engine_settings(&temp_config(&body)),
        Err(SettingsError::Invalid { .. })
    ));
}

#[test]
fn unreadable_file_fails_startup() {
    let missing = std::env::temp_dir().join("engine_settings_definitely_absent/config.yaml");
    assert!(matches!(
        load_engine_settings(&missing),
        Err(SettingsError::Read { .. })
    ));
}

#[test]
fn logging_level_loads_and_defaults_to_info() {
    let body = full_valid_config() + "\nlogging:\n  level: \"debug\"\n";
    let settings = load_engine_settings(&temp_config(&body)).unwrap();
    assert_eq!(settings.log_level, LogLevel::Debug);

    let settings = load_engine_settings(&temp_config(&full_valid_config())).unwrap();
    assert_eq!(settings.log_level, LogLevel::Info);
}

#[test]
fn invalid_logging_level_fails_startup() {
    let body = full_valid_config() + "\nlogging:\n  level: \"verbose\"\n";
    let error = load_engine_settings(&temp_config(&body)).unwrap_err();
    assert!(matches!(error, SettingsError::Invalid { .. }));
    assert!(error.to_string().contains("logging.level"));
}
