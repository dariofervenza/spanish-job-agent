//! Secret-grammar + redaction tests: settings never resolve, read, or log a secret.
use base_engine::settings::config::load_config;
use base_engine::settings::secret::SecretRef;
use std::fmt::Write as _;
use std::fs;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicUsize, Ordering};

static COUNTER: AtomicUsize = AtomicUsize::new(0);

fn temp_config(body: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "engine_sec_{}_{}",
        std::process::id(),
        COUNTER.fetch_add(1, Ordering::SeqCst)
    ));
    fs::create_dir_all(&dir).unwrap();
    let path = dir.join("config.yaml");
    fs::write(&path, body).unwrap();
    path
}

fn base_with_smtp(secret: &str) -> String {
    // The prompts mapping is the full ten-entry form (plan-review R4b): the
    // mapping is complete from the schema's first task, and load_config
    // never reads the prompt files, so path strings suffice.
    let tasks = [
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
    let mut prompts = String::new();
    for task in tasks {
        // Writing to a String never fails.
        let _ = writeln!(prompts, "  {task}: {{ file: \"prompts/{task}.yaml\" }}");
    }
    format!(
        "model:\n  default_model: qwen4\n  api_key: \"{secret}\"\nprompts:\n{prompts}\
         storage:\n  path: data.db\nsmtp:\n  enabled: false\n  username: \"{secret}\"\n\
         filters:\n  allowed_areas: []\n  location_policy:\n    remote: allow_anywhere\n    hybrid: allowed_area_only\n    on_site: allowed_area_only\n"
    )
}

#[test]
fn literal_secret_values_are_rejected() {
    // A literal (non-empty, non-`env:`) value in a secret field is rejected,
    // and the sanitized error never quotes the rejected value.
    let err = load_config(&temp_config(&base_with_smtp("sk-literal-not-allowed"))).unwrap_err();
    assert!(matches!(
        err,
        base_engine::settings::config::SettingsError::Invalid { .. }
    ));
    assert!(!err.to_string().contains("sk-literal-not-allowed"));
}

#[test]
fn empty_env_suffix_is_rejected() {
    let err = load_config(&temp_config(&base_with_smtp("env:"))).unwrap_err();
    assert!(matches!(
        err,
        base_engine::settings::config::SettingsError::Invalid { .. }
    ));
}

#[test]
fn valid_env_ref_parses_and_redacts() {
    assert!(matches!(
        SecretRef::parse("env:TEST_KEY").unwrap(),
        SecretRef::Env(name) if name == "TEST_KEY"
    ));
    assert!(matches!(SecretRef::parse("").unwrap(), SecretRef::Unset));
    assert_eq!(
        base_engine::settings::secret::redact(&SecretRef::Env("TEST_KEY".into())),
        "[redacted]"
    );
    assert_eq!(base_engine::settings::secret::redact(&SecretRef::Unset), "");
}

#[test]
fn settings_never_read_the_referenced_env_var() {
    // Sentinel-proven: the referenced env var's VALUE must never reach any
    // output — not the settings layer (which never reads env vars at all)
    // nor the serialized/redacted view, which also never echoes the NAME.
    std::env::set_var("JA_SENTINEL_SECRET", "sentinel-value-DO-NOT-LEAK");
    let path = temp_config(&base_with_smtp("env:JA_SENTINEL_SECRET"));
    let config = load_config(&path).unwrap();
    let view = format!("{}", config.default_view());
    assert!(!view.contains("sentinel-value-DO-NOT-LEAK"));
    assert!(!view.contains("JA_SENTINEL_SECRET"));
    assert!(view.contains("[redacted]"));
}

#[test]
fn settings_source_never_reads_env_vars() {
    // Mechanical proof of acceptance 5's "provably does not read": no file
    // under src/settings/ contains `env::var` (point-of-use resolution
    // belongs to the owning infra adapter, a later spec).
    for path in walk_rs(Path::new("src/settings")) {
        let body = fs::read_to_string(&path).unwrap();
        assert!(
            !body.contains("env::var"),
            "{} must not read env vars",
            path.display()
        );
    }
}

fn walk_rs(dir: &Path) -> Vec<PathBuf> {
    let mut out = Vec::new();
    if let Ok(entries) = fs::read_dir(dir) {
        for entry in entries.flatten() {
            let path = entry.path();
            if path.is_dir() {
                out.extend(walk_rs(&path));
            } else if path.extension().is_some_and(|ext| ext == "rs") {
                out.push(path);
            }
        }
    }
    out
}
