//! Real-binary tests for the engine entry point (server + health mode).
use std::fs;
use std::process::{Command, Output};
use std::sync::atomic::{AtomicUsize, Ordering};

static COUNTER: AtomicUsize = AtomicUsize::new(0);

fn run(args: &[&str]) -> Output {
    Command::new(env!("CARGO_BIN_EXE_base-engine"))
        .args(args)
        .output()
        .unwrap()
}

fn temp_config(body: &str) -> std::path::PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "engine_cli_{}_{:?}",
        std::process::id(),
        COUNTER.fetch_add(1, Ordering::SeqCst)
    ));
    fs::create_dir_all(&dir).unwrap();
    let path = dir.join("config.yaml");
    fs::write(&path, body).unwrap();
    path
}

fn assert_error(output: &Output) {
    assert!(!output.status.success());
    assert_eq!(output.stdout, Vec::<u8>::new());
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.starts_with("error:"));
    assert_ne!(stderr["error:".len()..].trim(), "");
}

#[test]
fn health_mode_reports_ok_for_valid_config() {
    let path = temp_config("rust_engine:\n  listen: \"127.0.0.1:0\"\n");
    let output = run(&["--health", "--config", path.to_str().unwrap()]);
    assert!(output.status.success());
    assert_eq!(String::from_utf8_lossy(&output.stdout).trim(), "ok");
}

#[test]
fn health_mode_fails_on_invalid_config() {
    let path = temp_config("model:\n  endpoint: \"http://x\"\n"); // missing rust_engine section
    let output = run(&["--health", "--config", path.to_str().unwrap()]);
    assert_error(&output);
}

#[test]
fn missing_config_fails_with_error_convention() {
    let missing = std::env::temp_dir().join("engine_cli_absent_config.yaml");
    let output = run(&["--health", "--config", missing.to_str().unwrap()]);
    assert_error(&output);
}

#[test]
fn config_flag_without_value_is_usage_error() {
    // Review finding 6: the --config-requires-a-path branch is pinned here
    // (the Go side has the equivalent test).
    let output = run(&["--config"]);
    assert_error(&output);
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("--config requires a path"));
}
