//! The `Job` aggregate and its normalization rules. Pure, synchronous, and
//! free of serialization: the JSON side lives in infrastructure.

use std::collections::HashSet;

use crate::domain::error::DomainError;

/// A normalized job posting.
#[derive(Clone, Debug)]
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

/// A job posting as received, before normalization.
#[derive(Clone, Debug)]
pub struct RawJob {
    /// Company name as received (whitespace not yet trimmed).
    pub company: String,
    /// Position name as received (whitespace not yet trimmed).
    pub position: String,
    /// Location as received; `None` when missing or null.
    pub location: Option<String>,
    /// Salary as received; `None` when missing or null.
    pub salary: Option<String>,
    /// Required knowledge as received; `None` when missing or null.
    pub required_knowledge: Option<Vec<String>>,
    /// Technologies as received; `None` when missing or null.
    pub technologies: Option<Vec<String>>,
}

impl RawJob {
    /// Normalizes this raw job into a [`Job`].
    ///
    /// No inference is performed: locations are not geocoded, salaries are
    /// not currency-converted, and missing values are not filled in.
    ///
    /// # Errors
    ///
    /// Returns [`DomainError::Validation`] when `company` or `position` is
    /// empty after trimming surrounding whitespace.
    pub fn normalize(self) -> Result<Job, DomainError> {
        let company = self.company.trim().to_string();
        if company.is_empty() {
            return Err(DomainError::Validation {
                message: "company must not be empty".to_string(),
            });
        }

        let position = self.position.trim().to_string();
        if position.is_empty() {
            return Err(DomainError::Validation {
                message: "position must not be empty".to_string(),
            });
        }

        let location = self.location.map(|value| value.trim().to_string());
        let salary = self.salary.map(|value| value.trim().to_string());
        let required_knowledge = normalize_list(self.required_knowledge.unwrap_or_default());
        let technologies = normalize_list(self.technologies.unwrap_or_default());

        Ok(Job {
            company,
            position,
            location,
            salary,
            required_knowledge,
            technologies,
        })
    }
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

#[cfg(test)]
mod tests {
    use crate::domain::error::DomainError;
    use crate::domain::job::RawJob;

    fn raw(company: &str, position: &str) -> RawJob {
        RawJob {
            company: company.into(),
            position: position.into(),
            location: None,
            salary: None,
            required_knowledge: None,
            technologies: None,
        }
    }

    #[test]
    fn normalizes_worked_example() {
        let job = RawJob {
            company: " Example SL ".into(),
            position: "Backend Developer".into(),
            location: Some(" Vigo ".into()),
            salary: Some("30000-35000 EUR/year".into()),
            required_knowledge: Some(vec!["Go".into(), "SQL".into()]),
            technologies: Some(vec!["Go".into(), "PostgreSQL".into(), "go".into()]),
        }
        .normalize()
        .unwrap();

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
    fn rejects_empty_required_fields_with_exact_messages() {
        let error = raw("   ", "Dev").normalize().unwrap_err();
        assert!(matches!(
            error,
            DomainError::Validation { ref message } if message == "company must not be empty"
        ));
        let error = raw("Acme", "  ").normalize().unwrap_err();
        assert!(matches!(
            error,
            DomainError::Validation { ref message } if message == "position must not be empty"
        ));
    }

    #[test]
    fn missing_optionals_become_none_and_empty_lists() {
        let job = raw("Acme", "Dev").normalize().unwrap();
        assert_eq!(job.location, None);
        assert_eq!(job.salary, None);
        assert_eq!(job.required_knowledge, Vec::<String>::new());
        assert_eq!(job.technologies, Vec::<String>::new());
    }

    #[test]
    fn dedupes_lists_preserving_first_spelling_and_order() {
        let job = RawJob {
            company: "Acme".into(),
            position: "Dev".into(),
            location: None,
            salary: None,
            required_knowledge: Some(vec![" Go ".into(), "go".into(), "SQL".into()]),
            technologies: Some(vec![" Rust ".into(), "rust".into(), "PostgreSQL".into()]),
        }
        .normalize()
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
}
