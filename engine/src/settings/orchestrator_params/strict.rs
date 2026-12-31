//! Strict string/list deserialization helpers shared by the section models.
//!
//! `serde_yaml` silently stringifies scalars into `String` fields (an
//! integer `42` becomes `"42"`), so string-typed schema fields go through
//! `deserialize_any` + a string-only visitor: a non-string scalar is a type
//! error carrying the dotted field path, and the error is raised inside the
//! deserializer call, which is what gets `serde_yaml` to prefix the path.

use std::fmt;

use serde::de::{self, SeqAccess, Visitor};
use serde::Deserializer;

/// A string-only visitor: any non-string YAML scalar is rejected.
struct StrictString;

impl Visitor<'_> for StrictString {
    type Value = String;

    fn expecting(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str("a string")
    }

    fn visit_str<E: de::Error>(self, value: &str) -> Result<String, E> {
        Ok(value.to_string())
    }
}

pub(crate) fn strict_string<'de, D: Deserializer<'de>>(
    deserializer: D,
) -> Result<String, D::Error> {
    deserializer.deserialize_any(StrictString)
}

/// A string-or-null visitor (required fields materialize `None` for an
/// absent key, which the validation pass rejects naming the field).
struct StrictStringOpt;

impl Visitor<'_> for StrictStringOpt {
    type Value = Option<String>;

    fn expecting(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str("a string or null")
    }

    fn visit_str<E: de::Error>(self, value: &str) -> Result<Option<String>, E> {
        Ok(Some(value.to_string()))
    }

    fn visit_unit<E: de::Error>(self) -> Result<Option<String>, E> {
        Ok(None)
    }
}

pub(crate) fn strict_string_opt<'de, D: Deserializer<'de>>(
    deserializer: D,
) -> Result<Option<String>, D::Error> {
    deserializer.deserialize_any(StrictStringOpt)
}

/// Collects a YAML sequence of strings: each element is trimmed, and an
/// element empty after trimming — or not a string at all — is rejected;
/// order and duplicates are preserved (spec §filters).
fn collect_strings<'de, A: SeqAccess<'de>>(seq: &mut A) -> Result<Vec<String>, A::Error> {
    let mut values = Vec::new();
    while let Some(item) = seq.next_element::<serde_yaml::Value>()? {
        match item {
            serde_yaml::Value::String(value) => {
                let trimmed = value.trim();
                if trimmed.is_empty() {
                    return Err(de::Error::custom(
                        "invalid list element: a string that is empty after trimming",
                    ));
                }
                values.push(trimmed.to_string());
            }
            other => {
                return Err(de::Error::custom(format!(
                    "invalid list element: expected a string, got {}",
                    yaml_kind(&other)
                )))
            }
        }
    }
    Ok(values)
}

fn yaml_kind(value: &serde_yaml::Value) -> &'static str {
    match value {
        serde_yaml::Value::Null => "null",
        serde_yaml::Value::Bool(_) => "a boolean",
        serde_yaml::Value::Number(_) => "a number",
        serde_yaml::Value::String(_) => "a string",
        serde_yaml::Value::Sequence(_) => "a sequence",
        serde_yaml::Value::Mapping(_) => "a map",
        serde_yaml::Value::Tagged(_) => "a tagged value",
    }
}

/// A list-of-strings visitor.
struct StrictStringList;

impl<'de> Visitor<'de> for StrictStringList {
    type Value = Vec<String>;

    fn expecting(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str("a list of strings")
    }

    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<Vec<String>, A::Error> {
        collect_strings(&mut seq)
    }
}

pub(crate) fn strict_string_list<'de, D: Deserializer<'de>>(
    deserializer: D,
) -> Result<Vec<String>, D::Error> {
    deserializer.deserialize_any(StrictStringList)
}

/// A list-of-strings-or-null visitor (`filters.allowed_areas`: absent/null
/// materialize `None`, which the validation pass rejects).
struct StrictStringListOpt;

impl<'de> Visitor<'de> for StrictStringListOpt {
    type Value = Option<Vec<String>>;

    fn expecting(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str("a list of strings or null")
    }

    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<Option<Vec<String>>, A::Error> {
        Ok(Some(collect_strings(&mut seq)?))
    }

    fn visit_unit<E: de::Error>(self) -> Result<Option<Vec<String>>, E> {
        Ok(None)
    }
}

pub(crate) fn strict_string_list_opt<'de, D: Deserializer<'de>>(
    deserializer: D,
) -> Result<Option<Vec<String>>, D::Error> {
    deserializer.deserialize_any(StrictStringListOpt)
}
