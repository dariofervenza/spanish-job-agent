//! Resolution tests: task → prompt → model precedence + the `{{var}}`
//! contract (spec §prompt resolution; acceptance 8 + 10).
use base_engine::di::{load_prompt_store, resolve};
use base_engine::domain::prompt::{render, PromptError};
use base_engine::domain::vocabulary::task_type::TaskType;
use base_engine::settings::config::load_config;
use std::collections::HashMap;
use std::fmt::Write as _;
use std::fs;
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

// (dir + config helpers as in tests/prompts.rs; a prompt file may declare a
// model bundle — draft_email is replaced by the caller's file.)
fn temp_dir_with_prompt(task_prompt: &str) -> std::path::PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "engine_res_{}_{:?}",
        std::process::id(),
        COUNTER.fetch_add(1, Ordering::SeqCst)
    ));
    fs::create_dir_all(dir.join("prompts")).unwrap();
    for t in TASKS {
        let body = if t == "draft_email" {
            task_prompt.to_string()
        } else {
            fs::read_to_string(format!("prompts/{t}.yaml")).unwrap()
        };
        fs::write(dir.join("prompts").join(format!("{t}.yaml")), body).unwrap();
    }
    let mut prompts = String::new();
    for t in TASKS {
        // Writing to a String never fails.
        let _ = writeln!(prompts, "  {t}: {{ file: \"prompts/{t}.yaml\" }}");
    }
    let body = format!(
        "model:\n  default_model: qwen4\nprompts:\n{prompts}storage:\n  path: data.db\nfilters:\n  allowed_areas: []\n  location_policy:\n    remote: anywhere\n    hybrid: only_area\n    on_site: only_area\n"
    );
    fs::write(dir.join("config.yaml"), body).unwrap();
    dir
}

fn bundle_prompt(model_line: &str) -> String {
    format!(
        "task: draft_email\nmodel:\n{model_line}\nsystem: |\n  Write in {{{{language}}}}.\nuser: |\n  Profile: {{{{profile}}}} CV: {{{{cv}}}}\nvariables: [language, profile, cv]\n"
    )
}

#[test]
fn task_override_beats_prompt_bundle() {
    // model.tasks.draft_email beats the prompt-file bundle (tier 1 > tier 2).
    let dir = temp_dir_with_prompt(&bundle_prompt("  model: bundle-model\n  temperature: 0.7"));
    let body = fs::read_to_string(dir.join("config.yaml"))
        .unwrap()
        .replace(
            "default_model: qwen4",
            "default_model: qwen4\n  tasks:\n    draft_email:\n      model: override-model\n      temperature: 0.1",
        );
    fs::write(dir.join("config.yaml"), body).unwrap();
    let config = load_config(&dir.join("config.yaml")).unwrap();
    let store = load_prompt_store(&config, &dir).unwrap();
    let resolved = resolve(TaskType::DraftEmail, &config, &store).unwrap();
    assert_eq!(resolved.model, "override-model");
    assert_eq!(resolved.sampling.temperature, Some(0.1));
}

#[test]
fn prompt_bundle_beats_default_model_when_no_task_override() {
    // The precedence's MIDDLE tier: bundle present, no model.tasks override
    // -> bundle wins (tier 2 > tier 3; spec review finding 2).
    let dir = temp_dir_with_prompt(&bundle_prompt("  model: bundle-model\n  temperature: 0.7"));
    let config = load_config(&dir.join("config.yaml")).unwrap();
    let store = load_prompt_store(&config, &dir).unwrap();
    let resolved = resolve(TaskType::DraftEmail, &config, &store).unwrap();
    assert_eq!(resolved.model, "bundle-model");
    assert_eq!(resolved.sampling.temperature, Some(0.7));
}

#[test]
fn with_neither_override_default_model_and_endpoint_are_used() {
    let dir = temp_dir_with_prompt(&bundle_prompt("  temperature: 0.5")); // no model.model in bundle
    let config = load_config(&dir.join("config.yaml")).unwrap();
    let store = load_prompt_store(&config, &dir).unwrap();
    let resolved = resolve(TaskType::DraftEmail, &config, &store).unwrap();
    assert_eq!(resolved.model, "qwen4"); // default_model (tier 3)
    assert_eq!(resolved.sampling.temperature, Some(0.5)); // bundle param still applies
}

#[test]
fn language_variable_reaches_the_rendered_prompt() {
    // Acceptance 10: draft_email declares language + profile/cv; rendering
    // substitutes them.
    let dir = temp_dir_with_prompt(&bundle_prompt("  temperature: 0.7"));
    let config = load_config(&dir.join("config.yaml")).unwrap();
    let store = load_prompt_store(&config, &dir).unwrap();
    let resolved = resolve(TaskType::DraftEmail, &config, &store).unwrap();
    assert!(resolved.variables.contains(&"language".to_string()));
    assert!(resolved.variables.contains(&"profile".to_string()));
    assert!(resolved.variables.contains(&"cv".to_string()));
    let mut values = HashMap::new();
    values.insert("language".into(), "Spanish".into());
    values.insert("profile".into(), "Senior Go dev".into());
    values.insert("cv".into(), "10 years Rust".into());
    let (system, user) = render(&resolved, &values);
    assert!(system.contains("Spanish"));
    assert!(user.contains("Senior Go dev"));
    assert!(user.contains("10 years Rust"));
}

#[test]
fn bundle_reasoning_the_model_does_not_serve_fails_closed() {
    // The bundle names qwen4 (serves low/high/xhigh, not max) and there is no
    // config override, so the bundle's reasoning wins — and the effective
    // model (qwen4) does not serve it. The resolver must fail closed (builder
    // decision 6, extended to the bundle tier: only the resolver knows the
    // effective model a bundle shifts to).
    let dir = temp_dir_with_prompt(&bundle_prompt(
        "  model: qwen4\n  reasoning:\n    effort: max",
    ));
    let config = load_config(&dir.join("config.yaml")).unwrap();
    let store = load_prompt_store(&config, &dir).unwrap();
    let err = resolve(TaskType::DraftEmail, &config, &store).unwrap_err();
    assert!(matches!(err, PromptError::InvalidReasoning { .. }));
}

#[test]
fn whitespace_only_bundle_model_falls_back_to_default() {
    // A bundle model of only whitespace is not a real model id; the resolver
    // trims it and falls back to the default model (not the whitespace string).
    let dir = temp_dir_with_prompt(&bundle_prompt("  model: \"  \""));
    let config = load_config(&dir.join("config.yaml")).unwrap();
    let store = load_prompt_store(&config, &dir).unwrap();
    let resolved = resolve(TaskType::DraftEmail, &config, &store).unwrap();
    assert_eq!(resolved.model, "qwen4");
}
