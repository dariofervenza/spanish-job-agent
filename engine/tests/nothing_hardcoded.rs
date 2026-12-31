//! Nothing-hardcoded proof (acceptance 9): data changes the resolved
//! request; no prompt text or per-task model constants live outside the
//! settings/prompt loaders.
use base_engine::di::{load_prompt_store, resolve};
use base_engine::domain::vocabulary::task_type::TaskType;
use base_engine::settings::config::load_config;
use std::fmt::Write as _;
use std::fs;
use std::path::{Path, PathBuf};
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

// Mirrors the temp-dir helper in tests/resolution.rs (separate test crate,
// so the helper is repeated here): a config dir with the ten prompt files
// (draft_email replaced by `prompt`) + a config pointing at them with
// `default_model`.
fn temp_dir(prompt: &str, default_model: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "engine_nh_{}_{:?}",
        std::process::id(),
        COUNTER.fetch_add(1, Ordering::SeqCst)
    ));
    fs::create_dir_all(dir.join("prompts")).unwrap();
    let mut prompts = String::new();
    for t in TASKS {
        let body = if t == "draft_email" {
            prompt.to_string()
        } else {
            fs::read_to_string(format!("prompts/{t}.yaml")).unwrap()
        };
        fs::write(dir.join("prompts").join(format!("{t}.yaml")), body).unwrap();
        // Writing to a String never fails.
        let _ = writeln!(prompts, "  {t}: {{ file: \"prompts/{t}.yaml\" }}");
    }
    let body = format!(
        "model:\n  default_model: {default_model}\nprompts:\n{prompts}storage:\n  path: data.db\nfilters:\n  allowed_areas: []\n  location_policy:\n    remote: anywhere\n    hybrid: only_area\n    on_site: only_area\n"
    );
    fs::write(dir.join("config.yaml"), body).unwrap();
    dir
}

const BASE_PROMPT: &str = "task: draft_email\nsystem: |\n  Write in {{language}}.\nuser: |\n  Profile: {{profile}}\nvariables: [language, profile]\n";
const WARM_PROMPT: &str = "task: draft_email\nsystem: |\n  Write in {{language}} — concise and warm.\nuser: |\n  Profile: {{profile}}\nvariables: [language, profile]\n";

fn resolved(dir: &Path) -> base_engine::domain::prompt::ResolvedPrompt {
    let config = load_config(&dir.join("config.yaml")).unwrap();
    let store = load_prompt_store(&config, dir).unwrap();
    resolve(TaskType::DraftEmail, &config, &store).unwrap()
}

#[test]
fn swapping_template_changes_resolved_output() {
    // Same config, two prompt files differing only in template text ->
    // different resolved system.
    let a = resolved(&temp_dir(BASE_PROMPT, "qwen4"));
    let b = resolved(&temp_dir(WARM_PROMPT, "qwen4"));
    assert_ne!(a.system, b.system);
}

#[test]
fn two_valid_configs_produce_two_resolved_requests() {
    // Two valid configs differing only in model.default_model -> two
    // different resolved model ids.
    let a = resolved(&temp_dir(BASE_PROMPT, "qwen4"));
    let b = resolved(&temp_dir(BASE_PROMPT, "qwen4-large"));
    assert_eq!(a.model, "qwen4");
    assert_eq!(b.model, "qwen4-large");
}

#[test]
fn no_prompt_text_or_model_constants_outside_loaders() {
    // Source scan: prompt-template syntax (`{{`) and the default model id
    // (`qwen4`) appear only in the prompt/config system + fixtures, never in
    // capability code. Walk src/ excluding the prompt/config system — the
    // settings schema, the domain prompt policy (template substitution), the
    // domain reasoning registry (the model ids), the domain prompt port, and
    // the infrastructure file loader; tests/ is not scanned. Mirrors #1's
    // architecture-scanner style (a literal walk, std-only).
    let mut violations = Vec::new();
    for path in walk_rs(Path::new("src")) {
        let rel = path.display().to_string();
        let is_prompt_system = rel.starts_with("src/settings")
            || rel == "src/domain/prompt.rs"
            || rel == "src/domain/model/reasoning.rs"
            || rel == "src/domain/ports.rs"
            || rel == "src/infrastructure/prompt_loader.rs";
        if is_prompt_system {
            continue;
        }
        let body = fs::read_to_string(&path).unwrap();
        if body.contains("{{") || body.contains("qwen4") {
            violations.push(rel);
        }
    }
    assert!(
        violations.is_empty(),
        "hardcoded prompt/model text outside loaders: {violations:?}"
    );
}

fn walk_rs(dir: &Path) -> Vec<PathBuf> {
    let mut out = Vec::new();
    if let Ok(rd) = fs::read_dir(dir) {
        for e in rd.flatten() {
            let p = e.path();
            if p.is_dir() {
                out.extend(walk_rs(&p));
            } else if p.extension().is_some_and(|x| x == "rs") {
                out.push(p);
            }
        }
    }
    out
}
