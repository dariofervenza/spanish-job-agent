//! Real-binary acceptance tests for the base-engine CLI.

use serde_json::json;
use std::process::{Command, Output};

fn run(args: &[&str]) -> Output {
    let mut command = Command::new(env!("CARGO_BIN_EXE_base-engine"));
    command.args(args);
    command.output().unwrap()
}

fn assert_error(output: &Output) {
    assert!(!output.status.success());
    assert_eq!(output.stdout, Vec::<u8>::new());

    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.starts_with("error:"));
    assert_ne!(stderr["error:".len()..].trim(), "");
}

#[test]
fn cli_sample() {
    let output = run(&["samples/job.json"]);

    assert!(output.status.success());
    assert_eq!(output.stderr, Vec::<u8>::new());

    let value: serde_json::Value = serde_json::from_slice(&output.stdout).unwrap();
    assert_eq!(
        value,
        json!({
            "company": "Example SL",
            "position": "Backend Developer",
            "location": "Vigo",
            "salary": "30000-35000 EUR/year",
            "required_knowledge": ["Go", "SQL"],
            "technologies": ["Go", "PostgreSQL"]
        })
    );
}

#[test]
fn cli_rejects_malformed_json() {
    let output = run(&["tests/fixtures/malformed.json"]);
    assert_error(&output);
}

#[test]
fn cli_rejects_missing_required() {
    let output = run(&["tests/fixtures/missing_required.json"]);
    assert_error(&output);
}

#[test]
fn cli_rejects_invalid_type() {
    let output = run(&["tests/fixtures/invalid_type.json"]);
    assert_error(&output);
}

#[test]
fn cli_rejects_non_object_root() {
    let output = run(&["tests/fixtures/non_object.json"]);
    assert_error(&output);
}

#[test]
fn cli_requires_one_file() {
    let output = run(&[]);
    assert_error(&output);
}
