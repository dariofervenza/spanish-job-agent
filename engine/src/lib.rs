//! JSON normalization and in-memory storage for local job postings.

use std::collections::HashSet;

use serde::{Deserialize, Serialize};

/// A normalized job posting.
///
/// Unknown input fields are ignored during normalization.
#[derive(Serialize)]
pub struct Job {
    /// Company name with surrounding whitespace removed.
    pub company: String,
    /// Position name with surrounding whitespace removed.
    pub position: String,
    /// Optional location; missing or null input remains `None`.
    pub location: Option<String>,
    /// Optional salary; missing or null input remains `None`.
    pub salary: Option<String>,
    /// Trimmed, case-insensitively deduplicated required knowledge.
    pub required_knowledge: Vec<String>,
    /// Trimmed, case-insensitively deduplicated technologies.
    pub technologies: Vec<String>,
}

#[derive(Deserialize)]
struct RawJob {
    company: String,
    position: String,
    #[serde(default)]
    location: Option<String>,
    #[serde(default)]
    salary: Option<String>,
    #[serde(default)]
    required_knowledge: Option<Vec<String>>,
    #[serde(default)]
    technologies: Option<Vec<String>>,
}

fn normalize_list(values: Vec<String>) -> Vec<String> {
    let mut seen = HashSet::new();
    let mut normalized = Vec::new();

    for value in values {
        let value = value.trim().to_string();
        if seen.insert(value.to_lowercase()) {
            normalized.push(value);
        }
    }

    normalized
}

/// Parses and normalizes one JSON job posting.
///
/// # Errors
///
/// Returns an error for malformed JSON, invalid field types, missing required
/// fields, or required fields that are empty after trimming.
pub fn normalize_json(input: &str) -> Result<Job, String> {
    let raw: RawJob = serde_json::from_str(input).map_err(|error| error.to_string())?;

    let company = raw.company.trim().to_string();
    if company.is_empty() {
        return Err("company must not be empty".to_string());
    }

    let position = raw.position.trim().to_string();
    if position.is_empty() {
        return Err("position must not be empty".to_string());
    }

    let location = raw.location.map(|value| value.trim().to_string());
    let salary = raw.salary.map(|value| value.trim().to_string());
    let required_knowledge = normalize_list(raw.required_knowledge.unwrap_or_default());
    let technologies = normalize_list(raw.technologies.unwrap_or_default());

    Ok(Job {
        company,
        position,
        location,
        salary,
        required_knowledge,
        technologies,
    })
}

/// An in-memory collection of normalized jobs.
///
/// The store is not persistent and is lost when the process exits.
#[derive(Default)]
pub struct JobStore {
    jobs: Vec<Job>,
}

impl JobStore {
    /// Creates an empty store.
    #[must_use]
    pub fn new() -> Self {
        Self { jobs: Vec::new() }
    }

    /// Appends a normalized job to the store.
    pub fn insert(&mut self, job: Job) {
        self.jobs.push(job);
    }

    /// Returns the job at `index`, or `None` when the index is out of bounds.
    #[must_use]
    pub fn get(&self, index: usize) -> Option<&Job> {
        self.jobs.get(index)
    }

    /// Returns the number of jobs in the store.
    #[must_use]
    pub fn len(&self) -> usize {
        self.jobs.len()
    }

    /// Returns `true` when the store contains no jobs.
    #[must_use]
    pub fn is_empty(&self) -> bool {
        self.jobs.is_empty()
    }
}
