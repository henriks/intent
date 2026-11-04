use crate::{
    markdown::SchemaFormat,
    model::{Finding, Location},
};
use jsonschema::{Draft, meta::MetaValidator};
use serde::Serialize;
use serde_json::Value;

#[derive(Debug, Serialize)]
pub struct SchemaCheck {
    pub source: Location,
    pub dialect: Option<String>,
    pub dialect_source: &'static str,
    pub checked: bool,
    pub valid: bool,
    pub resources: Vec<ResourceCheck>,
}

#[derive(Debug, Serialize)]
pub struct ResourceCheck {
    pub pointer: String,
    pub dialect: Option<String>,
    pub dialect_source: &'static str,
    pub checked: bool,
    pub valid: bool,
}

impl SchemaCheck {
    pub fn new(source: Location) -> Self {
        Self {
            source,
            dialect: None,
            dialect_source: "unknown",
            checked: false,
            valid: false,
            resources: vec![],
        }
    }
}

/// Validate authored contracts against embedded meta-schemas, without compiling
/// their application references or enabling any network/file retrieval.
pub fn check(text: &str, format: SchemaFormat, source: Location) -> (SchemaCheck, Vec<Finding>) {
    let mut report = SchemaCheck::new(source.clone());
    let parsed: Result<Value, Finding> = match format {
        SchemaFormat::Json => serde_json::from_str(text).map_err(|error| {
            let mut location = source.clone();
            location.line += error.line().saturating_sub(1);
            location.column = error.column().max(1);
            Finding::error("schema_parse", error.to_string(), location)
        }),
        SchemaFormat::Yaml => serde_saphyr::from_str_with_options(
            text,
            serde_saphyr::options! { strict_booleans: true },
        )
        .map_err(|error| {
            let mut location = source.clone();
            if let Some(position) = error.location() {
                location.line += (position.line() as usize).saturating_sub(1);
                location.column = (position.column() as usize).max(1);
            }
            Finding::error("schema_parse", error.to_string(), location)
        }),
    };
    let schema = match parsed {
        Ok(schema) => schema,
        Err(finding) => return (report, vec![finding]),
    };
    if schema.get("$schema").is_none()
        && ["openapi", "swagger", "asyncapi"]
            .iter()
            .any(|key| schema.get(*key).is_some_and(Value::is_string))
        && schema.get("info").is_some_and(|info| {
            info.get("title").is_some_and(Value::is_string)
                && info.get("version").is_some_and(Value::is_string)
        })
        && ["paths", "channels", "components", "webhooks"]
            .iter()
            .any(|key| schema.get(*key).is_some_and(Value::is_object))
    {
        return (
            report,
            vec![Finding::error(
                "schema_kind",
                "This is an API description, not a native JSON Schema; use its format-specific validator",
                source,
            )],
        );
    }
    report.dialect_source = if schema.get("$schema").is_some() {
        "declared"
    } else {
        "default"
    };
    report.checked = true;
    let mut findings = vec![];
    let mut pending = vec![(schema, String::new(), Draft::Draft202012)];
    while let Some((mut resource, pointer, inherited)) = pending.pop() {
        let mut check = ResourceCheck {
            pointer: pointer.clone(),
            dialect: None,
            dialect_source: if resource.get("$schema").is_some() {
                "declared"
            } else if pointer.is_empty() {
                "default"
            } else {
                "inherited"
            },
            checked: false,
            valid: false,
        };
        let choice = dialect(&resource, inherited);
        match choice {
            Ok((uri, draft, validator)) => {
                check.dialect = Some(uri.into());
                check.checked = true;
                // Meta-validate each resource separately. Otherwise the outer
                // meta-schema recursively applies its dialect to embedded ones.
                extract_resources(&mut resource, draft, &pointer, &mut pending);
                let before = findings.len();
                for error in validator.iter_errors(&resource) {
                    let mut location = source.clone();
                    location.field = Some(format!("{pointer}{}", error.instance_path()));
                    findings.push(Finding::error("schema_meta", error.to_string(), location));
                }
                check.valid = findings.len() == before;
            }
            Err(message) => {
                report.checked = false;
                let mut location = source.clone();
                location.field = Some(format!("{pointer}/$schema"));
                findings.push(Finding::error("schema_dialect", message, location));
            }
        }
        if pointer.is_empty() {
            report.dialect.clone_from(&check.dialect);
        }
        report.resources.push(check);
    }
    report.resources.sort_by(|a, b| a.pointer.cmp(&b.pointer));
    report.valid = findings.is_empty();
    (report, findings)
}

fn dialect(
    schema: &Value,
    inherited: Draft,
) -> Result<(&'static str, Draft, MetaValidator<'static>), String> {
    let declared = match schema.get("$schema") {
        None => return Ok(validator(inherited)),
        Some(Value::String(value)) => value.strip_suffix('#').unwrap_or(value),
        Some(_) => return Err("$schema must be a supported dialect URI string".into()),
    };
    // Select a known validator explicitly: automatic detection can panic on an
    // unknown $schema, and custom dialects would require a separate registry.
    let draft = match declared {
        "http://json-schema.org/draft-04/schema" | "https://json-schema.org/draft-04/schema" => {
            Draft::Draft4
        }
        "http://json-schema.org/draft-06/schema" | "https://json-schema.org/draft-06/schema" => {
            Draft::Draft6
        }
        "http://json-schema.org/draft-07/schema" | "https://json-schema.org/draft-07/schema" => {
            Draft::Draft7
        }
        "https://json-schema.org/draft/2019-09/schema" => Draft::Draft201909,
        "https://json-schema.org/draft/2020-12/schema" => Draft::Draft202012,
        _ => {
            return Err(format!(
                "Unsupported JSON Schema dialect {declared:?}; no external meta-schema was fetched"
            ));
        }
    };
    Ok(validator(draft))
}

fn validator(draft: Draft) -> (&'static str, Draft, MetaValidator<'static>) {
    let (uri, validator) = match draft {
        Draft::Draft4 => (
            "http://json-schema.org/draft-04/schema#",
            jsonschema::draft4::meta::validator(),
        ),
        Draft::Draft6 => (
            "http://json-schema.org/draft-06/schema#",
            jsonschema::draft6::meta::validator(),
        ),
        Draft::Draft7 => (
            "http://json-schema.org/draft-07/schema#",
            jsonschema::draft7::meta::validator(),
        ),
        Draft::Draft201909 => (
            "https://json-schema.org/draft/2019-09/schema",
            jsonschema::draft201909::meta::validator(),
        ),
        _ => (
            "https://json-schema.org/draft/2020-12/schema",
            jsonschema::draft202012::meta::validator(),
        ),
    };
    (uri, draft, validator)
}

/// Visit only schema-valued positions in the active dialect, never annotation
/// data such as `default`, `examples`, or extension keywords. Replace resource
/// boundaries with an object schema so the containing meta-check stays local.
fn extract_resources(
    schema: &mut Value,
    draft: Draft,
    pointer: &str,
    pending: &mut Vec<(Value, String, Draft)>,
) {
    let Some(object) = schema.as_object_mut() else {
        return;
    };
    let modern = matches!(draft, Draft::Draft201909 | Draft::Draft202012);
    for (keyword, value) in object {
        let base = format!("{pointer}/{}", escape_pointer(keyword));
        match keyword.as_str() {
            "properties" | "patternProperties" | "definitions" => {
                if let Some(map) = value.as_object_mut() {
                    for (key, child) in map {
                        extract_child(
                            child,
                            draft,
                            format!("{base}/{}", escape_pointer(key)),
                            pending,
                        );
                    }
                }
            }
            "$defs" | "dependentSchemas" if modern => {
                if let Some(map) = value.as_object_mut() {
                    for (key, child) in map {
                        extract_child(
                            child,
                            draft,
                            format!("{base}/{}", escape_pointer(key)),
                            pending,
                        );
                    }
                }
            }
            "dependencies" => {
                if let Some(map) = value.as_object_mut() {
                    for (key, child) in map {
                        if child.is_object() {
                            extract_child(
                                child,
                                draft,
                                format!("{base}/{}", escape_pointer(key)),
                                pending,
                            );
                        }
                    }
                }
            }
            "allOf" | "anyOf" | "oneOf" => extract_array(value, draft, &base, pending),
            "prefixItems" if draft == Draft::Draft202012 => {
                extract_array(value, draft, &base, pending)
            }
            "items" if value.is_array() && draft != Draft::Draft202012 => {
                extract_array(value, draft, &base, pending)
            }
            "items" | "additionalProperties" | "not" => extract_child(value, draft, base, pending),
            "additionalItems" if draft != Draft::Draft202012 => {
                extract_child(value, draft, base, pending)
            }
            "contains" | "propertyNames" if draft != Draft::Draft4 => {
                extract_child(value, draft, base, pending)
            }
            "if" | "then" | "else" if !matches!(draft, Draft::Draft4 | Draft::Draft6) => {
                extract_child(value, draft, base, pending)
            }
            "unevaluatedItems" | "unevaluatedProperties" | "contentSchema" if modern => {
                extract_child(value, draft, base, pending)
            }
            _ => {}
        }
    }
}

fn extract_array(
    value: &mut Value,
    draft: Draft,
    pointer: &str,
    pending: &mut Vec<(Value, String, Draft)>,
) {
    if let Some(array) = value.as_array_mut() {
        for (index, child) in array.iter_mut().enumerate() {
            extract_child(child, draft, format!("{pointer}/{index}"), pending);
        }
    }
}

fn extract_child(
    child: &mut Value,
    draft: Draft,
    pointer: String,
    pending: &mut Vec<(Value, String, Draft)>,
) {
    if child.get(draft.id_keyword()).is_some_and(Value::is_string) || child.get("$schema").is_some()
    {
        pending.push((
            std::mem::replace(child, serde_json::json!({})),
            pointer,
            draft,
        ));
    } else {
        extract_resources(child, draft, &pointer, pending);
    }
}

fn escape_pointer(value: &str) -> String {
    value.replace('~', "~0").replace('/', "~1")
}
