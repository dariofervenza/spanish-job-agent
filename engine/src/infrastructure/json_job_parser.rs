//! JSON parsing adapter for the domain [`AbstractRawJobParser`] port.

use serde::Deserialize;

use crate::domain::error::DomainError;
use crate::domain::job::RawJob;
use crate::domain::ports::AbstractRawJobParser;

/// Mirrors the domain [`RawJob`] for serde deserialization. Unknown input
/// fields are ignored (no `deny_unknown_fields`); missing optional fields
/// default to `None`.
#[derive(Deserialize)]
struct RawJobDto {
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

/// Parses raw job JSON payloads with serde into domain [`RawJob`] values.
pub struct JsonJobParser;

impl AbstractRawJobParser for JsonJobParser {
    fn parse(&self, raw_job_json: &str) -> Result<RawJob, DomainError> {
        let dto: RawJobDto =
            serde_json::from_str(raw_job_json).map_err(|error| DomainError::Validation {
                message: error.to_string(),
            })?;
        Ok(RawJob {
            company: dto.company,
            position: dto.position,
            location: dto.location,
            salary: dto.salary,
            required_knowledge: dto.required_knowledge,
            technologies: dto.technologies,
        })
    }
}

#[cfg(test)]
mod tests {
    use crate::domain::error::DomainError;
    use crate::domain::ports::AbstractRawJobParser;
    use crate::infrastructure::json_job_parser::JsonJobParser;

    #[test]
    fn parses_a_valid_job_into_raw_fields() {
        let raw = JsonJobParser
            .parse(r#"{"company":" Acme ","position":"Dev"}"#)
            .unwrap();
        assert_eq!(raw.company, " Acme ");
        assert_eq!(raw.position, "Dev");
        assert_eq!(raw.location, None);
    }

    #[test]
    fn ignores_unknown_fields() {
        let raw = JsonJobParser
            .parse(r#"{"company":"Acme","position":"Dev","unknown":true}"#)
            .unwrap();
        assert_eq!(raw.company, "Acme");
    }

    #[test]
    fn rejects_malformed_and_non_object_json() {
        assert!(JsonJobParser.parse("{ not json").is_err());
        assert!(JsonJobParser.parse("[]").is_err());
    }

    #[test]
    fn rejects_invalid_types_and_missing_required() {
        for input in [
            r#"{"position":"Dev"}"#,
            r#"{"company":123,"position":"Dev"}"#,
            r#"{"company":"Acme","position":["Dev"]}"#,
            r#"{"company":"Acme","position":"Dev","location":123}"#,
            r#"{"company":"Acme","position":"Dev","required_knowledge":"Go"}"#,
            r#"{"company":"Acme","position":"Dev","technologies":["Rust",123]}"#,
        ] {
            assert!(
                JsonJobParser.parse(input).is_err(),
                "should reject: {input}"
            );
        }
    }

    #[test]
    fn parse_errors_are_typed_validation_errors() {
        let error = JsonJobParser.parse("{ not json").unwrap_err();
        assert!(matches!(error, DomainError::Validation { .. }));
    }
}
