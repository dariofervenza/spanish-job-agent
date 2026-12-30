//! Feature-1 normalization parity through the new DDD layers.
use base_engine::domain::error::DomainError;
use base_engine::domain::job::Job;
use base_engine::domain::ports::AbstractJobStore;
use base_engine::domain::ports::AbstractRawJobParser;
use base_engine::infrastructure::in_memory_job_store::InMemoryJobStore;
use base_engine::infrastructure::json_job_parser::JsonJobParser;

const SAMPLE: &str = include_str!("../samples/job.json");

fn parse(input: &str) -> Result<Job, DomainError> {
    JsonJobParser.parse(input)?.normalize()
}

#[test]
fn sample_normalization() {
    let job = parse(SAMPLE).unwrap();
    assert_eq!(job.company, "Example SL");
    assert_eq!(job.position, "Backend Developer");
    assert_eq!(job.location.as_deref(), Some("Vigo"));
    assert_eq!(job.salary.as_deref(), Some("30000-35000 EUR/year"));
    assert_eq!(
        job.required_knowledge,
        vec!["Go".to_string(), "SQL".to_string()]
    );
    assert_eq!(
        job.technologies,
        vec!["Go".to_string(), "PostgreSQL".to_string()]
    );
}

#[test]
fn missing_optionals_normalize() {
    let job = parse(r#"{"company":" Acme ","position":" Dev "}"#).unwrap();
    assert_eq!(job.company, "Acme");
    assert_eq!(job.position, "Dev");
    assert_eq!(job.location, None);
    assert_eq!(job.salary, None);
    assert_eq!(job.required_knowledge, Vec::<String>::new());
    assert_eq!(job.technologies, Vec::<String>::new());
}

#[test]
fn lists_trim_dedup_and_keep_first() {
    let job = parse(r#"{"company":"Acme","position":"Dev","required_knowledge":[" Go ","go","SQL"],"technologies":[" Rust ","rust","PostgreSQL"]}"#).unwrap();
    assert_eq!(
        job.required_knowledge,
        vec!["Go".to_string(), "SQL".to_string()]
    );
    assert_eq!(
        job.technologies,
        vec!["Rust".to_string(), "PostgreSQL".to_string()]
    );
}

#[test]
fn null_and_empty_lists_normalize() {
    for input in [
        r#"{"company":"Acme","position":"Dev","required_knowledge":null,"technologies":null}"#,
        r#"{"company":"Acme","position":"Dev","required_knowledge":[],"technologies":[]}"#,
    ] {
        let job = parse(input).unwrap();
        assert_eq!(job.required_knowledge, Vec::<String>::new());
        assert_eq!(job.technologies, Vec::<String>::new());
    }
}

#[test]
fn null_scalars_normalize() {
    let job =
        parse(r#"{"company":"Acme","position":"Dev","location":null,"salary":null}"#).unwrap();
    assert_eq!(job.location, None);
    assert_eq!(job.salary, None);
}

#[test]
fn unknown_fields_are_ignored() {
    let job =
        parse(r#"{"company":" Acme ","position":" Dev ","unknown":{"anything":true}}"#).unwrap();
    assert_eq!(job.company, "Acme");
    assert_eq!(job.position, "Dev");
}

#[test]
fn malformed_or_non_object_json_is_rejected() {
    assert!(parse("{ not json").is_err());
    assert!(parse("[]").is_err());
    assert!(parse(&std::fs::read_to_string("tests/fixtures/malformed.json").unwrap()).is_err());
    assert!(parse(&std::fs::read_to_string("tests/fixtures/non_object.json").unwrap()).is_err());
}

#[test]
fn required_fields_and_types_are_rejected() {
    for input in [
        r#"{"position":"Dev"}"#,
        r#"{"company":"Acme"}"#,
        r#"{"company":"","position":"Dev"}"#,
        r#"{"company":"Acme","position":""}"#,
        r#"{"company":"   ","position":"Dev"}"#,
        r#"{"company":"Acme","position":"   "}"#,
        "[]",
        r#"{"company":123,"position":"Dev"}"#,
        r#"{"company":"Acme","position":["Dev"]}"#,
        r#"{"company":"Acme","position":"Dev","location":123}"#,
        r#"{"company":"Acme","position":"Dev","salary":true}"#,
        r#"{"company":"Acme","position":"Dev","required_knowledge":"Go"}"#,
        r#"{"company":"Acme","position":"Dev","technologies":["Rust",123]}"#,
    ] {
        assert!(parse(input).is_err(), "input should be rejected: {input}");
    }
    assert!(
        parse(&std::fs::read_to_string("tests/fixtures/missing_required.json").unwrap()).is_err()
    );
    assert!(parse(&std::fs::read_to_string("tests/fixtures/invalid_type.json").unwrap()).is_err());
}

#[test]
fn store_preserves_normalized_record() {
    let job = parse(SAMPLE).unwrap();
    let store = InMemoryJobStore::new();
    store.insert(job);
    assert_eq!(store.len(), 1);
    assert_eq!(
        store.get(0).unwrap().required_knowledge,
        vec!["Go".to_string(), "SQL".to_string()]
    );
}

#[test]
fn store_default_and_is_empty() {
    let store = InMemoryJobStore::new();
    assert!(store.is_empty());
    let default_store = InMemoryJobStore::default();
    assert!(default_store.is_empty());
    assert_eq!(default_store.len(), 0);
}
