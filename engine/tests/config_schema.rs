//! Config schema tests: the sectioned config.yaml parses under the strict schema.
use base_engine::domain::vocabulary::task_type::TaskType;
use base_engine::settings::config::{load_config, LogLevel, SettingsError};
use base_engine::settings::orchestrator_params::Config;
use base_engine::settings::secret::SecretRef;
use std::fs;
use std::str::FromStr;
use std::sync::atomic::{AtomicUsize, Ordering};
use strum::VariantArray as _;

static COUNTER: AtomicUsize = AtomicUsize::new(0);

fn temp_config(body: &str) -> std::path::PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "engine_cfg_{}_{}",
        std::process::id(),
        COUNTER.fetch_add(1, Ordering::SeqCst)
    ));
    fs::create_dir_all(&dir).unwrap();
    let path = dir.join("config.yaml");
    fs::write(&path, body).unwrap();
    path
}

#[test]
fn unknown_top_level_section_is_rejected_naming_the_field() {
    let path = temp_config("bogus_section:\n  x: 1\n");
    let err = load_config(&path).unwrap_err();
    assert!(matches!(err, SettingsError::Invalid { .. }));
    assert!(err.to_string().contains("bogus_section"));
}

#[test]
fn person_owned_targets_and_discretion_are_mechanically_rejected() {
    for section in ["targets", "discretion"] {
        let path = temp_config(&format!("{section}:\n  salary: 45000\n"));
        let err = load_config(&path).unwrap_err();
        assert!(
            err.to_string().contains(section),
            "error must name {section}"
        );
    }
}

#[test]
fn unknown_nested_key_is_rejected_naming_the_field_path() {
    let path = temp_config("model:\n  default_model: qwen4\n  bogus_key: 1\n");
    let err = load_config(&path).unwrap_err();
    assert!(err.to_string().contains("model"));
}

#[test]
fn unknown_key_inside_a_task_override_is_rejected() {
    // Strictness the shared-struct refactor must preserve: an unknown key
    // WITHIN a model.tasks.<task> override is rejected naming the key —
    // TaskOverride's deny_unknown_fields (or the flattened sampling type's)
    // must still catch it.
    let body = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: qwen4\n  tasks:\n    draft_email:\n      bogus_param: 1",
    );
    let err = load_config(&temp_config(&body)).unwrap_err();
    assert!(err.to_string().contains("bogus_param"));
}

#[test]
fn task_type_registry_has_exactly_ten_canonical_tasks() {
    // The registry is the contract #5's prompts validation and #8's resolver rely on.
    let ids = [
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
    for id in ids {
        assert!(TaskType::from_str(id).is_ok(), "missing task {id}");
        let parsed = TaskType::from_str(id).unwrap();
        assert_eq!(parsed.to_string(), id, "Display must round-trip {id}");
    }
    assert!(TaskType::from_str("bogus").is_err());
    // "exactly ten": the strum-generated variant list pins the count against
    // a future eleventh variant silently passing the loop above (plan-review R5).
    assert_eq!(TaskType::VARIANTS.len(), 10);
}

fn full_valid_config() -> String {
    // The spec's normative example, trimmed to the REQUIRED keys only: model.default_model,
    // a prompts mapping for all ten tasks, storage.path, filters.allowed_areas,
    // filters.location_policy. Optional sections (portals/smtp/rust_engine/profile/daemon) are
    // deliberately ABSENT so the default-materialization assertions below prove
    // "absent -> default" (acceptance 1); section-specific tests append the
    // section they exercise exactly once, with no duplicate top-level key.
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
    .trim()
    .to_string()
}

#[test]
fn valid_config_loads_and_materializes_defaults() {
    let path = temp_config(&full_valid_config());
    let config: Config = load_config(&path).unwrap();
    // Absent optional objects/fields materialize their defaults (acceptance 1).
    assert_eq!(config.model.endpoint, "http://127.0.0.1:8080/v1");
    assert!(matches!(config.model.api_key, SecretRef::Unset));
    assert!(config.model.tasks.get(TaskType::DraftEmail).is_none());
    assert_eq!(config.rust_engine.listen, "0.0.0.0:50051");
    assert_eq!(config.rust_engine.address, "http://127.0.0.1:50051");
    assert_eq!(config.filters.draft_score_bar, 7.0);
    assert_eq!(config.filters.job_types, Vec::<String>::new());
    assert_eq!(config.filters.discard.salary, Vec::<String>::new());
    assert!(!config.portals.infojobs.enabled);
    assert_eq!(config.portals.linkedin.rate_limit.daily_cap, 200);
    assert!(!config.smtp.enabled);
    assert_eq!(config.smtp.host, "smtp.gmail.com");
    assert_eq!(config.smtp.port, 587);
    assert_eq!(config.profile.path, "developer_profile.yaml");
    // Daemon defaults (plan-review R1; acceptance 1 names "daemon defaults").
    assert_eq!(config.daemon.cycle_interval_seconds, 1800);
    assert_eq!(config.daemon.max_cycles, 0);
    assert_eq!(config.daemon.max_duration_seconds, 0);
    assert_eq!(config.daemon.max_retries, 2);
    assert_eq!(config.daemon.max_drafts_per_run, 10);
    assert_eq!(config.daemon.max_proposals_per_run, 25);
    assert_eq!(config.daemon.proposal_confidence_floor, 0.6);
    assert_eq!(config.daemon.outreach_cooldown_days, 30);
    assert_eq!(config.logging.level, LogLevel::Info);
}

#[test]
fn missing_required_field_fails_naming_the_field_path() {
    // storage.path is required (no default).
    let body =
        full_valid_config().replace("storage:\n  path: \"data/job-agent.db\"", "storage: {}");
    let err = load_config(&temp_config(&body)).unwrap_err();
    assert!(err.to_string().contains("storage.path"));
}

#[test]
fn missing_model_default_model_fails_naming_the_field_path() {
    // model.default_model is required (no default); an empty string is not a model id.
    let body = full_valid_config().replace("model:\n  default_model: qwen4", "model: {}");
    let err = load_config(&temp_config(&body)).unwrap_err();
    assert!(err.to_string().contains("model.default_model"));

    let empty = full_valid_config().replace("default_model: qwen4", "default_model: \"\"");
    let err = load_config(&temp_config(&empty)).unwrap_err();
    assert!(err.to_string().contains("model.default_model"));
}

#[test]
fn missing_filters_required_fields_fail_naming_the_field_paths() {
    let no_areas = full_valid_config().replace("  allowed_areas: [\"Vigo\", \"Pontevedra\"]\n", "");
    let err = load_config(&temp_config(&no_areas)).unwrap_err();
    assert!(err.to_string().contains("filters.allowed_areas"));

    let no_policy = full_valid_config().replace(
        "  location_policy:\n    remote: \"anywhere\"\n    hybrid: \"only_area\"\n    on_site: \"only_area\"",
        "",
    );
    let err = load_config(&temp_config(&no_policy)).unwrap_err();
    assert!(err.to_string().contains("filters.location_policy"));
}

#[test]
fn wrong_type_fails_naming_the_field_path() {
    // serde_yaml stringifies scalars into String fields (probed), so the
    // strict-string visitor is what rejects an integer model id — and the
    // error must carry the dotted field path.
    let body = full_valid_config().replace("default_model: qwen4", "default_model: 42");
    let err = load_config(&temp_config(&body)).unwrap_err();
    assert!(err.to_string().contains("model.default_model"));
}

#[test]
fn malformed_yaml_fails_with_a_sanitized_error() {
    // Acceptance 2's first clause: malformed YAML fails startup.
    let err = load_config(&temp_config("model: {default_model: qwen4\n")).unwrap_err();
    assert!(matches!(err, SettingsError::Invalid { .. }));
}

#[test]
fn unknown_portal_name_is_rejected() {
    let body = full_valid_config()
        + "\nportals:\n  infojobs:\n    enabled: false\n  myportal:\n    enabled: false\n";
    let err = load_config(&temp_config(&body)).unwrap_err();
    assert!(err.to_string().contains("myportal"));
}

#[test]
fn unknown_discard_category_is_rejected() {
    let body = full_valid_config().replace(
        "filters:\n  allowed_areas:",
        "filters:\n  discard:\n    bogus_category: []\n  allowed_areas:",
    );
    let err = load_config(&temp_config(&body)).unwrap_err();
    assert!(err.to_string().contains("discard"));
}

#[test]
fn out_of_range_and_bad_enum_fail() {
    // location_policy enum
    let bad_enum = full_valid_config().replace("remote: \"anywhere\"", "remote: \"somewhere\"");
    assert!(load_config(&temp_config(&bad_enum)).is_err());
    // min_spacing > max_spacing
    let bad_spacing = full_valid_config()
        + "\nportals:\n  infojobs:\n    enabled: false\n    rate_limit:\n      min_spacing_seconds: 120\n      max_spacing_seconds: 30\n";
    assert!(load_config(&temp_config(&bad_spacing)).is_err());
    // smtp port out of range
    let bad_port = full_valid_config() + "\nsmtp:\n  enabled: false\n  port: 99999\n";
    assert!(load_config(&temp_config(&bad_port)).is_err());
}

#[test]
fn sampling_bounds_and_reasoning_enum_fail() {
    // temperature out of range (0–2), naming the dotted field path.
    let hot = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: qwen4\n  tasks:\n    draft_email:\n      temperature: 3.0",
    );
    let err = load_config(&temp_config(&hot)).unwrap_err();
    assert!(err
        .to_string()
        .contains("model.tasks.draft_email.temperature"));

    // top_k >= 1.
    let bad_k = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: qwen4\n  tasks:\n    draft_email:\n      top_k: 0",
    );
    let err = load_config(&temp_config(&bad_k)).unwrap_err();
    assert!(err.to_string().contains("model.tasks.draft_email.top_k"));

    // reasoning.effort the model does not serve (the model's vocabulary is
    // the contract — plan-review R2 / builder decision 6: validation
    // rejects, never drops).
    let bad_effort = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: qwen4\n  tasks:\n    draft_email:\n      reasoning:\n        effort: extreme",
    );
    let err = load_config(&temp_config(&bad_effort)).unwrap_err();
    assert!(err
        .to_string()
        .contains("model.tasks.draft_email.reasoning.effort"));
}

#[test]
fn rust_engine_and_logging_invalid_values_fail() {
    let bad_listen = full_valid_config() + "\nrust_engine:\n  listen: \"not-an-address\"\n";
    let err = load_config(&temp_config(&bad_listen)).unwrap_err();
    assert!(err.to_string().contains("rust_engine.listen"));

    // The new schema tightens #1's ephemeral-port allowance: 1–65535 (spec l.172).
    let ephemeral = full_valid_config() + "\nrust_engine:\n  listen: \"127.0.0.1:0\"\n";
    assert!(load_config(&temp_config(&ephemeral)).is_err());

    let bad_address = full_valid_config() + "\nrust_engine:\n  address: \"127.0.0.1:50051\"\n";
    let err = load_config(&temp_config(&bad_address)).unwrap_err();
    assert!(err.to_string().contains("rust_engine.address"));

    // HANDOFF §2 amendment: an invalid logging.level fails naming logging.level.
    let bad_level = full_valid_config() + "\nlogging:\n  level: \"verbose\"\n";
    let err = load_config(&temp_config(&bad_level)).unwrap_err();
    assert!(err.to_string().contains("logging.level"));
}

#[test]
fn portals_and_smtp_enabled_gating() {
    // enabled portal without credentials fails.
    let no_creds = full_valid_config() + "\nportals:\n  infojobs:\n    enabled: true\n";
    assert!(load_config(&temp_config(&no_creds)).is_err());
    // enabled smtp without from fails.
    let no_from = full_valid_config()
        + "\nsmtp:\n  enabled: true\n  host: smtp.gmail.com\n  username: env:U\n  password: env:P\n";
    assert!(load_config(&temp_config(&no_from)).is_err());
    // Acceptance 12's positive direction: enabled portal with valid env refs loads.
    let ok_portal = full_valid_config()
        + "\nportals:\n  infojobs:\n    enabled: true\n    credentials:\n      username: env:INFOJOBS_USER\n      password: env:INFOJOBS_PASS\n";
    assert!(load_config(&temp_config(&ok_portal)).is_ok());
    // Enabled smtp with host + env refs + from loads.
    let ok_smtp = full_valid_config()
        + "\nsmtp:\n  enabled: true\n  host: smtp.gmail.com\n  username: env:SMTP_USER\n  password: env:SMTP_PASS\n  from: me@example.com\n";
    assert!(load_config(&temp_config(&ok_smtp)).is_ok());
}

#[test]
fn filters_schema_carry_over_acceptance_11() {
    // Empty allowed_areas is valid (matches no hybrid/on-site area).
    let empty_areas = full_valid_config().replace(
        "allowed_areas: [\"Vigo\", \"Pontevedra\"]",
        "allowed_areas: []",
    );
    assert!(load_config(&temp_config(&empty_areas)).is_ok());
    // All five discard categories are accepted.
    let all_discard = full_valid_config().replace(
        "filters:\n  allowed_areas:",
        "filters:\n  discard:\n    salary: []\n    location: []\n    position: []\n    required_knowledge: []\n    technologies: []\n  allowed_areas:",
    );
    assert!(load_config(&temp_config(&all_discard)).is_ok());
    // A present discard string is trimmed at validation; empty-after-trim is rejected.
    let trimmed = full_valid_config().replace(
        "filters:\n  allowed_areas:",
        "filters:\n  discard:\n    salary: [\" 40k \"]\n  allowed_areas:",
    );
    let config = load_config(&temp_config(&trimmed)).unwrap();
    assert_eq!(config.filters.discard.salary, vec!["40k".to_string()]);
    let empty_after_trim = full_valid_config().replace(
        "filters:\n  allowed_areas:",
        "filters:\n  discard:\n    salary: [\"   \"]\n  allowed_areas:",
    );
    assert!(load_config(&temp_config(&empty_after_trim)).is_err());
}

#[test]
fn daemon_bounds_enforced() {
    // Plan-review R1: the daemon section's eight bounds (spec §daemon).
    // (Daemon DEFAULTS are asserted in valid_config_loads_and_materializes_defaults.)
    let bad_retries = full_valid_config() + "\ndaemon:\n  max_retries: 6\n";
    let err = load_config(&temp_config(&bad_retries)).unwrap_err();
    assert!(err.to_string().contains("daemon.max_retries"));

    let bad_floor = full_valid_config() + "\ndaemon:\n  proposal_confidence_floor: 1.5\n";
    let err = load_config(&temp_config(&bad_floor)).unwrap_err();
    assert!(err.to_string().contains("daemon.proposal_confidence_floor"));

    let negative_interval = full_valid_config() + "\ndaemon:\n  cycle_interval_seconds: -1\n";
    let err = load_config(&temp_config(&negative_interval)).unwrap_err();
    assert!(err.to_string().contains("daemon.cycle_interval_seconds"));
}

#[test]
fn reasoning_effort_is_validated_against_the_models_vocabulary() {
    // The level set + wire spellings are model-dependent (the deployment's
    // model list): qwen4 serves low/high/xhigh, mistral5 low/high/max,
    // iq2_xs low/medium/high.
    // (1) qwen4 serves xhigh — the old fixed enum could not express it.
    let ok_xhigh = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: qwen4\n  tasks:\n    draft_email:\n      reasoning:\n        effort: xhigh",
    );
    assert!(load_config(&temp_config(&ok_xhigh)).is_ok());

    // (2) A value qwen4 does not serve fails naming the field path —
    // including `medium`, which the old enum accepted but qwen4 lacks.
    let bad = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: qwen4\n  tasks:\n    draft_email:\n      reasoning:\n        effort: medium",
    );
    let err = load_config(&temp_config(&bad)).unwrap_err();
    assert!(err
        .to_string()
        .contains("model.tasks.draft_email.reasoning.effort"));

    // (3) mistral5's `max` validates under mistral5 — via the task
    // override's model, not the default.
    let mistral = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: qwen4\n  tasks:\n    draft_email:\n      model: mistral5\n      reasoning:\n        effort: max",
    );
    assert!(load_config(&temp_config(&mistral)).is_ok());

    // (4) Fail-closed: an unknown model has no known vocabulary.
    let unknown = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: mystery-model\n  tasks:\n    draft_email:\n      reasoning:\n        effort: high",
    );
    let err = load_config(&temp_config(&unknown)).unwrap_err();
    assert!(err
        .to_string()
        .contains("model.tasks.draft_email.reasoning.effort"));
}

#[test]
fn empty_prompt_file_path_is_rejected() {
    // Task 5's remainder: every prompts entry's `file` must be non-empty
    // (the fixed-key struct enforces presence; this pins the value rule).
    let body = full_valid_config().replace(
        "  draft_email:      { file: \"engine/prompts/draft_email.yaml\" }",
        "  draft_email:      { file: \"\" }",
    );
    let err = load_config(&temp_config(&body)).unwrap_err();
    assert!(err.to_string().contains("prompts.draft_email.file"));

    // Whitespace-only is empty after trimming (consistent with the filters lists).
    let blank = full_valid_config().replace(
        "  classify:         { file: \"engine/prompts/classify.yaml\" }",
        "  classify:         { file: \"   \" }",
    );
    let err = load_config(&temp_config(&blank)).unwrap_err();
    assert!(err.to_string().contains("prompts.classify.file"));
}

#[test]
fn remaining_required_and_bounds_cases() {
    // A config without a `prompts` mapping fails naming it (acceptance 2's
    // "a missing prompts mapping").
    let no_prompts = "model:\n  default_model: qwen4\n";
    let err = load_config(&temp_config(no_prompts)).unwrap_err();
    assert!(err.to_string().contains("prompts"));

    // model.endpoint must be an http/https URL.
    let bad_endpoint = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: qwen4\n  endpoint: \"ftp://x\"",
    );
    let err = load_config(&temp_config(&bad_endpoint)).unwrap_err();
    assert!(err.to_string().contains("model.endpoint"));

    // filters.draft_score_bar is 0–10 (owner scale = the offer-score scale).
    let bad_bar = full_valid_config().replace(
        "filters:\n  allowed_areas:",
        "filters:\n  draft_score_bar: 150\n  allowed_areas:",
    );
    let err = load_config(&temp_config(&bad_bar)).unwrap_err();
    assert!(err.to_string().contains("filters.draft_score_bar"));

    // A task override's model id must be non-empty.
    let empty_model = full_valid_config().replace(
        "model:\n  default_model: qwen4",
        "model:\n  default_model: qwen4\n  tasks:\n    draft_email:\n      model: \"\"",
    );
    let err = load_config(&temp_config(&empty_model)).unwrap_err();
    assert!(err.to_string().contains("model.tasks.draft_email.model"));
}

/// The spec's normative example config (`docs/specs/3.config_and_prompts.md`,
/// "config.yaml — schema"), verbatim — pinned so the schema cannot drift
/// from the normative document.
const SPEC_FULL_EXAMPLE: &str = r#"
model:
  endpoint: "http://127.0.0.1:8080/v1"
  api_key: ""
  default_model: "qwen4"
  tasks:
    extract_offer:
      temperature: 0.1
    draft_email:
      temperature: 0.7
      top_p: 0.9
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
portals:
  infojobs:
    enabled: false
    credentials:
      username: ""
      password: ""
    rate_limit:
      requests_per_minute: 2
      burst: 5
      min_spacing_seconds: 30
      max_spacing_seconds: 120
      jitter_seconds: 30
      daily_cap: 200
  tecnoempleo: { enabled: false }
  indeed:      { enabled: false }
  linkedin:    { enabled: false }
smtp:
  enabled: false
  host: "smtp.gmail.com"
  port: 587
  username: ""
  password: ""
  from: ""
storage:
  path: "data/job-agent.db"
rust_engine:
  listen: "0.0.0.0:50051"
  address: "http://127.0.0.1:50051"
filters:
  allowed_areas: ["Vigo", "Pontevedra"]
  location_policy:
    remote: "anywhere"
    hybrid: "only_area"
    on_site: "only_area"
  job_types: ["backend"]
  draft_score_bar: 7
  discard:
    salary: []
    location: []
    position: []
    required_knowledge: []
    technologies: []
daemon:
  cycle_interval_seconds: 1800
  max_cycles: 0
  max_duration_seconds: 0
  max_retries: 2
  max_drafts_per_run: 10
  max_proposals_per_run: 25
  proposal_confidence_floor: 0.6
  outreach_cooldown_days: 30
profile:
  path: "developer_profile.yaml"
"#;

#[test]
fn spec_full_example_parses() {
    // Plan-review rec 11: the spec's normative example parses verbatim —
    // pins the schema against the normative document (key-name drift,
    // section completeness) that the trimmed fixtures cannot.
    let config = load_config(&temp_config(SPEC_FULL_EXAMPLE)).unwrap();
    // Spot-checks across all nine spec sections.
    assert_eq!(config.model.default_model.as_deref(), Some("qwen4"));
    assert_eq!(
        config
            .model
            .tasks
            .get(TaskType::ExtractOffer)
            .unwrap()
            .temperature,
        Some(0.1)
    );
    assert_eq!(
        config.model.tasks.get(TaskType::DraftEmail).unwrap().top_p,
        Some(0.9)
    );
    assert_eq!(
        config.prompts.identify_contacts.file,
        "engine/prompts/identify_contacts.yaml"
    );
    assert!(!config.portals.infojobs.enabled);
    assert_eq!(config.portals.infojobs.rate_limit.min_spacing_seconds, 30);
    assert_eq!(config.portals.tecnoempleo.rate_limit.daily_cap, 200);
    assert_eq!(config.smtp.port, 587);
    assert_eq!(config.storage.path.as_deref(), Some("data/job-agent.db"));
    assert_eq!(config.rust_engine.listen, "0.0.0.0:50051");
    assert_eq!(config.filters.job_types, vec!["backend".to_string()]);
    assert_eq!(config.filters.draft_score_bar, 7.0);
    assert_eq!(config.daemon.cycle_interval_seconds, 1800);
    assert_eq!(config.daemon.proposal_confidence_floor, 0.6);
    assert_eq!(config.profile.path, "developer_profile.yaml");
}
