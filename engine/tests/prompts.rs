//! Prompt-fixture tests: the ten engine/prompts files exist and are structurally sound.
use base_engine::di::load_prompt_store;
use base_engine::domain::prompt::PromptError;
use base_engine::domain::vocabulary::task_type::TaskType;
use base_engine::settings::config::load_config;
use std::fs;
use std::str::FromStr;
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

#[test]
fn all_ten_prompt_files_exist_and_declare_task_system_user_variables() {
    for task in TASKS {
        let path = format!("prompts/{task}.yaml");
        let body = fs::read_to_string(&path).unwrap_or_else(|e| panic!("{path}: {e}"));
        assert!(
            body.contains(&format!("task: {task}")),
            "{path} must declare task: {task}"
        );
        assert!(body.contains("system:"), "{path} needs a system template");
        assert!(body.contains("user:"), "{path} needs a user template");
        assert!(body.contains("variables:"), "{path} needs a variables list");
    }
}

#[test]
fn draft_email_declares_separate_profile_and_cv_variables() {
    // #20 fills {{profile}} and {{cv}} as separate variables; #3's fixture
    // must declare both (builder decision 5), plus the language variable the
    // language-matched drafting contract requires (spec §language-matched).
    let body = fs::read_to_string("prompts/draft_email.yaml").unwrap();
    assert!(
        body.contains("{{profile}}"),
        "draft_email must reference {{{{profile}}}}"
    );
    assert!(
        body.contains("{{cv}}"),
        "draft_email must reference {{{{cv}}}}"
    );
    assert!(
        body.contains("{{language}}"),
        "draft_email must reference {{{{language}}}}"
    );
    let variables_line = body
        .lines()
        .find(|l| l.trim_start().starts_with("variables:"))
        .unwrap();
    for var in ["profile", "cv", "language"] {
        assert!(
            variables_line.contains(var),
            "variables must declare {var}: {variables_line}"
        );
    }
}

// --- loader tests (task 7): fail-fast structural validation ---

// Builds a temp config dir with the ten prompt files + a config pointing at
// them (paths relative to the config file's directory — spec's path rule).
fn temp_prompts_dir() -> std::path::PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "engine_prompts_{}_{:?}",
        std::process::id(),
        COUNTER.fetch_add(1, Ordering::SeqCst)
    ));
    fs::create_dir_all(dir.join("prompts")).unwrap();
    for task in TASKS {
        fs::copy(
            format!("prompts/{task}.yaml"),
            dir.join("prompts").join(format!("{task}.yaml")),
        )
        .unwrap();
    }
    dir
}

fn write_prompt_config(dir: &std::path::Path) -> std::path::PathBuf {
    use std::fmt::Write as _;
    let mut prompts = String::new();
    for task in TASKS {
        // Writing to a String never fails.
        let _ = writeln!(prompts, "  {task}: {{ file: \"prompts/{task}.yaml\" }}");
    }
    let body = format!(
        "model:\n  default_model: qwen4\nprompts:\n{prompts}storage:\n  path: data.db\nfilters:\n  allowed_areas: []\n  location_policy:\n    remote: anywhere\n    hybrid: only_area\n    on_site: only_area\n"
    );
    let path = dir.join("config.yaml");
    fs::write(&path, body).unwrap();
    path
}

#[test]
fn each_of_the_ten_prompt_files_parses() {
    let dir = temp_prompts_dir();
    let config_path = write_prompt_config(&dir);
    let config = load_config(&config_path).unwrap();
    let store = load_prompt_store(&config, &dir).unwrap();
    for task in TASKS {
        let task = TaskType::from_str(task).unwrap();
        assert!(store.get(task).is_some(), "store lacks {task}");
    }
    assert_eq!(store.len(), 10);
}

#[test]
fn mapped_file_missing_fails() {
    let dir = temp_prompts_dir();
    fs::remove_file(dir.join("prompts/draft_email.yaml")).unwrap();
    let config_path = write_prompt_config(&dir);
    let config = load_config(&config_path).unwrap();
    let err = load_prompt_store(&config, &dir).unwrap_err();
    assert!(matches!(err, PromptError::MissingFile { .. }));
}

#[test]
fn task_mismatch_fails() {
    let dir = temp_prompts_dir();
    let body = fs::read_to_string(dir.join("prompts/classify.yaml"))
        .unwrap()
        .replace("task: classify", "task: score_offer");
    fs::write(dir.join("prompts/classify.yaml"), body).unwrap();
    let config_path = write_prompt_config(&dir);
    let config = load_config(&config_path).unwrap();
    let err = load_prompt_store(&config, &dir).unwrap_err();
    assert!(matches!(err, PromptError::TaskMismatch { .. }));
}

#[test]
fn malformed_prompt_file_fails() {
    let dir = temp_prompts_dir();
    // Invalid YAML (a type error: `variables` must be a sequence) → the
    // loader reports Malformed. Pins the serde-error path the ParseYaml
    // trait feeds (previously untested).
    fs::write(
        dir.join("prompts/classify.yaml"),
        "task: classify\nsystem: |\n  Classify this offer.\nuser: |\n  Offer: {{offer}}\nvariables: notalist\n",
    )
    .unwrap();
    let config_path = write_prompt_config(&dir);
    let config = load_config(&config_path).unwrap();
    let err = load_prompt_store(&config, &dir).unwrap_err();
    assert!(matches!(err, PromptError::Malformed { .. }));
}

#[test]
fn empty_system_or_user_fails() {
    let dir = temp_prompts_dir();
    let config_path = write_prompt_config(&dir);
    let config = load_config(&config_path).unwrap();

    // A valid file whose system template is empty fails naming the field
    // (the plan's replace-`system: |`-with-`""` trick would leave the block
    // scalar's body dangling — invalid YAML — so the file is written whole).
    fs::write(
        dir.join("prompts/classify.yaml"),
        "task: classify\nsystem: \"\"\nuser: |\n  Classify this offer.\nvariables: [offer]\n",
    )
    .unwrap();
    let err = load_prompt_store(&config, &dir).unwrap_err();
    assert!(matches!(
        err,
        PromptError::EmptyTemplate {
            field: "system",
            ..
        }
    ));

    // The same for an empty user template.
    fs::write(
        dir.join("prompts/classify.yaml"),
        "task: classify\nsystem: |\n  Classify this offer.\nuser: \"\"\nvariables: [offer]\n",
    )
    .unwrap();
    let err = load_prompt_store(&config, &dir).unwrap_err();
    assert!(matches!(
        err,
        PromptError::EmptyTemplate { field: "user", .. }
    ));
}

#[test]
fn placeholder_absent_from_variables_fails() {
    let dir = temp_prompts_dir();
    // Add a {{missing_var}} placeholder to the template but NOT to the
    // variables list (the typo guard — spec §prompt-file structure).
    let body = fs::read_to_string(dir.join("prompts/classify.yaml"))
        .unwrap()
        .replace(
            "Offer: {{offer}}",
            "Offer: {{offer}} Missing: {{missing_var}}",
        );
    fs::write(dir.join("prompts/classify.yaml"), body).unwrap();
    let config_path = write_prompt_config(&dir);
    let config = load_config(&config_path).unwrap();
    let err = load_prompt_store(&config, &dir).unwrap_err();
    assert!(matches!(err, PromptError::UndeclaredPlaceholder { .. }));
}
