//! Architecture tests: layer-import rules by dependency analysis, not
//! directory existence.
//!
//! Guarantee's limit: literal `crate::`-path scanning only; `super::` and
//! import-alias cross-layer paths are outside the automated guarantee and
//! are forbidden by the crate style rule (absolute `crate::` paths), so they
//! cannot appear. `tests/` files are excluded from the production scan:
//! tests may import any layer to build graphs and fakes.
use std::fs;
use std::path::{Path, PathBuf};

const LAYERS: [&str; 7] = [
    "api",
    "application",
    "domain",
    "dto",
    "infrastructure",
    "di",
    "settings",
];

fn extract_edges(source_layer: &str, source: &str) -> Vec<(String, String)> {
    LAYERS
        .iter()
        .filter(|target| **target != source_layer && source.contains(&format!("crate::{target}")))
        .map(|target| (source_layer.to_string(), (*target).to_string()))
        .collect()
}

fn walk_rs(dir: &Path) -> Vec<PathBuf> {
    let mut out = Vec::new();
    for entry in fs::read_dir(dir).unwrap() {
        let path = entry.unwrap().path();
        if path.is_dir() {
            out.extend(walk_rs(&path));
        } else if path.extension().is_some_and(|ext| ext == "rs") {
            out.push(path);
        }
    }
    out
}

fn scan_src_tree() -> Vec<(String, String)> {
    let mut edges = Vec::new();
    for layer in LAYERS {
        let dir = Path::new("src").join(layer);
        if dir.exists() {
            for path in walk_rs(&dir) {
                edges.extend(extract_edges(layer, &fs::read_to_string(&path).unwrap()));
            }
        }
    }
    edges
}

#[test]
fn no_forbidden_layer_edges_exist() {
    let edges = scan_src_tree();
    assert!(
        !edges.contains(&("api".to_string(), "infrastructure".to_string())),
        "api must not import infrastructure"
    );
    assert!(
        !edges.contains(&("application".to_string(), "infrastructure".to_string())),
        "application must not import infrastructure"
    );
    assert!(
        !edges.contains(&("application".to_string(), "api".to_string())),
        "application must not import api"
    );
    assert!(
        !edges.iter().any(|(from, _)| from == "domain"),
        "domain must import no other layer"
    );
    assert!(
        !edges
            .iter()
            .any(|(from, to)| to == "infrastructure" && from != "di"),
        "only di may import infrastructure"
    );
    assert!(
        !edges.contains(&("infrastructure".to_string(), "settings".to_string())),
        "infrastructure must not import settings (strict hexagonal: infra depends only on domain + its own inputs; di mediates the settings hand-off)"
    );
}

#[test]
fn domain_has_no_io_async_or_serialization_dependencies() {
    for path in walk_rs(&Path::new("src").join("domain")) {
        let source = fs::read_to_string(&path).unwrap();
        for forbidden in [
            "serde::",
            "serde_json::",
            "serde_yaml::",
            "tokio::",
            "tonic::",
            "prost::",
            "futures::",
            "reqwest::",
            "std::fs",
            "std::io",
            "std::net",
            "std::process",
            "std::env",
        ] {
            assert!(
                !source.contains(forbidden),
                "{} must not contain {}",
                path.display(),
                forbidden
            );
        }
    }
}

#[test]
fn main_only_imports_di_and_settings() {
    let source = fs::read_to_string("src/main.rs").unwrap();
    for forbidden in [
        "crate::api",
        "crate::application",
        "crate::domain",
        "crate::dto",
        "crate::infrastructure",
    ] {
        assert!(
            !source.contains(forbidden),
            "main.rs must not import {forbidden}"
        );
    }
}

#[test]
fn scanner_detects_a_forbidden_edge() {
    // Synthetic source proving the edge extractor is not vacuously green.
    let sample = "use crate::infrastructure::in_memory_job_store::InMemoryJobStore;\n";
    let edges = extract_edges("application", sample);
    assert!(edges.contains(&("application".to_string(), "infrastructure".to_string())));
}
