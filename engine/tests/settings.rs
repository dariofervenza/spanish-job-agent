//! Settings-layer tests: the engine section of config.yaml loads into typed settings.
use base_engine::settings::config::{load_settings, EngineSettings, LogLevel, SettingsError};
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

#[test]
fn valid_engine_section_loads() {
    let path = temp_config("rust_engine:\n  listen: \"127.0.0.1:0\"\n");
    let settings: EngineSettings = load_settings(&path).unwrap();
    assert_eq!(settings.listen, "127.0.0.1:0");
}

#[test]
fn other_sections_are_ignored_for_now() {
    let path = temp_config(
        "rust_engine:\n  listen: \"127.0.0.1:0\"\nmodel:\n  endpoint: \"http://x\"\nprompts: {}\n",
    );
    assert!(load_settings(&path).is_ok());
}

#[test]
fn missing_engine_section_fails_startup() {
    let path = temp_config("model:\n  endpoint: \"http://x\"\n");
    let error = load_settings(&path).unwrap_err();
    assert!(matches!(error, SettingsError::Invalid { .. }));
    assert!(error.to_string().contains("rust_engine"));
}

#[test]
fn missing_listen_key_fails_startup() {
    let path = temp_config("rust_engine: {}\n");
    assert!(matches!(
        load_settings(&path),
        Err(SettingsError::Invalid { .. })
    ));
}

#[test]
fn invalid_listen_address_fails_startup() {
    let path = temp_config("rust_engine:\n  listen: \"not-an-address\"\n");
    assert!(matches!(
        load_settings(&path),
        Err(SettingsError::Invalid { .. })
    ));
}

#[test]
fn unreadable_file_fails_startup() {
    let missing = std::env::temp_dir().join("engine_settings_definitely_absent/config.yaml");
    assert!(matches!(
        load_settings(&missing),
        Err(SettingsError::Read { .. })
    ));
}

#[test]
fn logging_level_loads_and_defaults_to_info() {
    let path =
        temp_config("rust_engine:\n  listen: \"127.0.0.1:0\"\nlogging:\n  level: \"debug\"\n");
    let settings = load_settings(&path).unwrap();
    assert_eq!(settings.log_level, LogLevel::Debug);

    let path = temp_config("rust_engine:\n  listen: \"127.0.0.1:0\"\n");
    let settings = load_settings(&path).unwrap();
    assert_eq!(settings.log_level, LogLevel::Info);
}

#[test]
fn invalid_logging_level_fails_startup() {
    let path =
        temp_config("rust_engine:\n  listen: \"127.0.0.1:0\"\nlogging:\n  level: \"verbose\"\n");
    let error = load_settings(&path).unwrap_err();
    assert!(matches!(error, SettingsError::Invalid { .. }));
    assert!(error.to_string().contains("logging.level"));
}
