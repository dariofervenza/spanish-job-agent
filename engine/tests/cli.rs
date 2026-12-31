//! Real-binary tests for the engine entry point (server + health mode).
use std::fmt::Write as _;
use std::fs;
use std::process::{Command, Output};
use std::sync::atomic::{AtomicUsize, Ordering};

static COUNTER: AtomicUsize = AtomicUsize::new(0);

const TASKS: [&str; 10] = [
    "extract_offer",
    "extract_company",
    "evaluate_offer",
    "score_offer",
    "research_company",
    "draft_email",
    "classify",
    "propose_actions",
    "detect_language",
    "identify_contacts",
];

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
    // The strict schema (feature #3): the whole file must be valid — and
    // health mode validates the prompt store too (fail-fast in BOTH modes,
    // so health never passes a config the server would reject), hence the
    // real fixtures are provisioned next to the temp config.
    let dir = std::env::temp_dir().join(format!(
        "engine_cli_{}_{:?}",
        std::process::id(),
        COUNTER.fetch_add(1, Ordering::SeqCst)
    ));
    fs::create_dir_all(dir.join("prompts")).unwrap();
    let mut prompts = String::new();
    for task in TASKS {
        fs::copy(
            format!("prompts/{task}.yaml"),
            dir.join("prompts").join(format!("{task}.yaml")),
        )
        .unwrap();
        // Writing to a String never fails.
        let _ = writeln!(prompts, "  {task}: {{ file: \"prompts/{task}.yaml\" }}");
    }
    let body = format!(
        "model:\n  default_model: qwen4\nprompts:\n{prompts}storage:\n  path: data.db\nfilters:\n  allowed_areas: []\n  location_policy:\n    remote: anywhere\n    hybrid: only_area\n    on_site: only_area\n"
    );
    let path = dir.join("config.yaml");
    fs::write(&path, body).unwrap();
    let output = run(&["--health", "--config", path.to_str().unwrap()]);
    assert!(output.status.success());
    assert_eq!(String::from_utf8_lossy(&output.stdout).trim(), "ok");
}

#[test]
fn health_mode_fails_on_invalid_config() {
    // Missing required sections (prompts/storage/filters) + model.default_model.
    let path = temp_config("model:\n  endpoint: \"http://x\"\n");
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
