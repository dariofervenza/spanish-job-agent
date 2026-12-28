//! Integration tests for JSON normalization and the in-memory job store.

use base_engine::normalize_json;
use serde_json::json;

#[test]
fn sample_normalization() {
    let job = normalize_json(include_str!("../samples/job.json")).unwrap();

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
    let job = normalize_json(r#"{"company":" Acme ","position":" Dev "}"#).unwrap();

    assert_eq!(job.company, "Acme");
    assert_eq!(job.position, "Dev");
    assert_eq!(job.location, None);
    assert_eq!(job.salary, None);
    assert_eq!(job.required_knowledge, Vec::<String>::new());
    assert_eq!(job.technologies, Vec::<String>::new());

    let value = serde_json::to_value(&job).unwrap();
    assert!(value["location"].is_null());
    assert!(value["salary"].is_null());
    assert_eq!(value["required_knowledge"], json!([]));
    assert_eq!(value["technologies"], json!([]));
}

#[test]
fn lists_trim_dedup_and_keep_first() {
    let job = normalize_json(
        r#"{
            "company": "Acme",
            "position": "Dev",
            "required_knowledge": [" Go ", "go", "SQL"],
            "technologies": [" Rust ", "rust", "PostgreSQL"]
        }"#,
    )
    .unwrap();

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
    let inputs = [
        r#"{"company":"Acme","position":"Dev","required_knowledge":null,"technologies":null}"#,
        r#"{"company":"Acme","position":"Dev","required_knowledge":[],"technologies":[]}"#,
    ];

    for input in inputs {
        let job = normalize_json(input).unwrap();
        assert_eq!(job.required_knowledge, Vec::<String>::new());
        assert_eq!(job.technologies, Vec::<String>::new());

        let value = serde_json::to_value(&job).unwrap();
        assert_eq!(value["required_knowledge"], json!([]));
        assert_eq!(value["technologies"], json!([]));
    }
}

#[test]
fn null_scalars_serialize_as_null() {
    let job =
        normalize_json(r#"{"company":"Acme","position":"Dev","location":null,"salary":null}"#)
            .unwrap();

    assert_eq!(job.location, None);
    assert_eq!(job.salary, None);

    let value = serde_json::to_value(&job).unwrap();
    assert!(value["location"].is_null());
    assert!(value["salary"].is_null());
}

#[test]
fn unknown_fields_are_ignored() {
    let job =
        normalize_json(r#"{"company":" Acme ","position":" Dev ","unknown":{"anything":true}}"#)
            .unwrap();

    assert_eq!(job.company, "Acme");
    assert_eq!(job.position, "Dev");
    assert_eq!(job.required_knowledge, Vec::<String>::new());
    assert_eq!(job.technologies, Vec::<String>::new());

    let value = serde_json::to_value(&job).unwrap();
    assert!(value.get("unknown").is_none());
}

#[test]
fn malformed_or_non_object_json_is_rejected() {
    assert!(normalize_json("{ not json").is_err());
    assert!(normalize_json("[]").is_err());
}

#[test]
fn required_fields_and_types_are_rejected() {
    let cases = [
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
    ];

    for input in cases {
        assert!(
            normalize_json(input).is_err(),
            "input should be rejected: {input}"
        );
    }
}

#[test]
fn store_preserves_normalized_record() {
    let job = normalize_json(include_str!("../samples/job.json")).unwrap();
    let mut store = base_engine::JobStore::new();
    store.insert(job);

    assert_eq!(store.len(), 1);
    assert_eq!(
        store.get(0).unwrap().required_knowledge,
        vec!["Go".to_string(), "SQL".to_string()]
    );
}

#[test]
fn store_default_and_is_empty() {
    let store = base_engine::JobStore::new();
    assert!(store.is_empty());

    let default_store = base_engine::JobStore::default();
    assert!(default_store.is_empty());
    assert_eq!(default_store.len(), 0);
}
