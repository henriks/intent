use intent::model::Relation;
use serde_json::Value;
use std::io::{self, Write};

/// Both views use the same operation result. Text is a reading interface;
/// scripts that require exact fields select the versioned JSON representation.
pub fn write(out: &mut impl Write, response: &Value, json: bool, pretty: bool) -> io::Result<()> {
    if json {
        let result = if pretty {
            serde_json::to_writer_pretty(&mut *out, response)
        } else {
            serde_json::to_writer(&mut *out, response)
        };
        result.map_err(|error| {
            io::Error::new(error.io_error_kind().unwrap_or(io::ErrorKind::Other), error)
        })?;
        return writeln!(out);
    }
    write_text(out, response)
}

fn write_text(out: &mut impl Write, response: &Value) -> io::Result<()> {
    let command = response["command"].as_str().unwrap_or("?");
    let data = &response["data"];
    let coverage = &response["coverage"];
    writeln!(out, "Root: {}", cell(&response["root"]))?;
    write!(out, "Scope: {command}")?;
    let scope = &response["scope"];
    if scope["root_id"].is_string() {
        write!(out, " {}", cell(&scope["root_id"]))?;
    }
    for key in ["file", "type", "text", "direction", "depth"] {
        if !scope[key].is_null() {
            let value = if key == "text" {
                scope[key].to_string()
            } else {
                cell(&scope[key])
            };
            write!(out, " {key}={value}")?;
        }
    }
    if scope["relations"].is_array() {
        let relations = array(&scope["relations"]);
        let names: Vec<_> = relations.iter().map(cell).collect();
        write!(
            out,
            " relations={}",
            if names.is_empty() {
                "all".into()
            } else {
                names.join(",")
            }
        )?;
    }
    writeln!(out)?;

    let state = if data.is_null() {
        "Failed"
    } else if command == "validate" {
        if response["ok"] == true {
            "Valid"
        } else {
            "Invalid"
        }
    } else if response["complete"] == true {
        "Complete"
    } else {
        "Partial"
    };
    write!(out, "{state}: ")?;
    match command {
        _ if data.is_null() => write!(out, "operation could not execute")?,
        "get" => write!(out, "{}", cell(&data["entity"]["id"]))?,
        "refs" | "backlinks" => write!(
            out,
            "{}",
            count(array(&data["edges"]).len(), "edge", "edges")
        )?,
        "validate" => write!(
            out,
            "{}, {}, {}, {}",
            count(
                data["entities"].as_u64().unwrap_or(0) as usize,
                "entity",
                "entities"
            ),
            count(
                data["edges"].as_u64().unwrap_or(0) as usize,
                "edge",
                "edges"
            ),
            count(
                array(&data["schemas"]).len(),
                "schema source",
                "schema sources"
            ),
            count(
                array(&data["diagrams"]).len(),
                "Mermaid diagram",
                "Mermaid diagrams"
            )
        )?,
        "traverse" => write!(
            out,
            "{}, {}",
            count(array(&data["entities"]).len(), "entity", "entities"),
            count(array(&data["edges"]).len(), "edge", "edges")
        )?,
        _ => write!(
            out,
            "{}",
            count(array(&data["entities"]).len(), "entity", "entities")
        )?,
    }
    if !coverage.is_null() {
        write!(
            out,
            " ({}/{} entity files loaded)",
            coverage["entities_loaded"], coverage["files_discovered"]
        )?;
    }
    writeln!(out)?;
    write_coverage(out, coverage)?;
    write_findings(out, &response["findings"])?;

    if data.is_null() {
        return Ok(());
    }
    match command {
        "get" => write_entity(out, &data["entity"]),
        "refs" | "backlinks" => write_edges(out, "Edges", &data["edges"]),
        "traverse" => {
            write_edges(out, "Edges", &data["edges"])?;
            if data["truncated"] == true {
                writeln!(
                    out,
                    "Depth limit reached; omitted reachability beyond frontier: {}",
                    joined(&data["frontier"])
                )?;
                write_edges(out, "Boundary edges", &data["boundary_edges"])?;
            }
            for entity in array(&data["entities"]) {
                write_entity(out, entity)?;
            }
            Ok(())
        }
        "validate" => {
            write_schemas(out, &data["schemas"])?;
            write_diagrams(out, &data["diagrams"])
        }
        _ => {
            let entities = array(&data["entities"]);
            if entities.is_empty() {
                writeln!(out, "No matching entities.")?;
            } else if entities.iter().any(|entity| entity.get("body").is_some()) {
                for entity in entities {
                    write_entity(out, entity)?;
                }
            } else {
                writeln!(out, "ID\tTYPE\tTITLE\tPATH")?;
                for entity in entities {
                    writeln!(
                        out,
                        "{}\t{}\t{}\t{}",
                        cell(&entity["id"]),
                        cell(&entity["type"]),
                        cell(&entity["title"]),
                        cell(&entity["path"])
                    )?;
                }
            }
            Ok(())
        }
    }
}

fn write_coverage(out: &mut impl Write, coverage: &Value) -> io::Result<()> {
    if coverage.is_null() {
        return writeln!(out, "Checked: none; repository unavailable");
    }
    let mut checked = vec![];
    let mut unchecked = vec!["prose consistency"];
    for (key, label) in [
        ("metadata_checked", "metadata"),
        ("typed_relationships_checked", "typed relationships"),
        ("markdown_references_checked", "local links"),
        ("entry_point_checked", "entry page links"),
        ("json_schemas_checked", "JSON Schema declarations"),
        ("mermaid_checked", "Mermaid syntax"),
    ] {
        if coverage[key] == true {
            checked.push(label);
        } else {
            unchecked.push(label);
        }
    }
    if coverage["json_schemas_checked"] == true {
        for (key, label) in [
            ("schema_references_checked", "application $ref"),
            ("payloads_checked", "payloads"),
            ("openapi_checked", "OpenAPI"),
        ] {
            if coverage[key] == true {
                checked.push(label);
            } else {
                unchecked.push(label);
            }
        }
    }
    writeln!(out, "Checked: {}", checked.join(", "))?;
    writeln!(out, "Unchecked: {}", unchecked.join(", "))
}

fn write_findings(out: &mut impl Write, findings: &Value) -> io::Result<()> {
    for finding in array(findings) {
        write!(
            out,
            "{} [{}] {}: {}",
            cell(&finding["severity"]),
            cell(&finding["code"]),
            location(&finding["location"]),
            cell(&finding["message"])
        )?;
        if finding["entity"].is_string() {
            write!(out, " (entity: {})", cell(&finding["entity"]))?;
        }
        writeln!(out)?;
        if !array(&finding["related"]).is_empty() {
            writeln!(out, "  related: {}", joined(&finding["related"]))?;
        }
    }
    Ok(())
}

fn write_entity(out: &mut impl Write, entity: &Value) -> io::Result<()> {
    writeln!(
        out,
        "\nEntity: {} [{}] {}",
        cell(&entity["id"]),
        cell(&entity["type"]),
        cell(&entity["title"])
    )?;
    writeln!(out, "Path: {}", cell(&entity["path"]))?;
    for relation in Relation::TYPED {
        let field = relation.field();
        if !array(&entity[field]).is_empty() {
            writeln!(out, "{field}: {}", joined(&entity[field]))?;
        }
    }
    if let Some(body) = entity["body"].as_str() {
        writeln!(out, "Body ({} bytes):", body.len())?;
        out.write_all(body.as_bytes())?;
        if !body.ends_with('\n') {
            writeln!(out)?;
        }
    } else if entity.get("body").is_some() {
        writeln!(out, "Body: unavailable")?;
    }
    Ok(())
}

fn write_edges(out: &mut impl Write, label: &str, edges: &Value) -> io::Result<()> {
    let edges = array(edges);
    if edges.is_empty() {
        return writeln!(out, "{label}: none");
    }
    writeln!(out, "{label}:")?;
    for edge in edges {
        let target = if edge["target"].is_string() {
            cell(&edge["target"])
        } else {
            format!("file:{}", cell(&edge["target_path"]))
        };
        write!(
            out,
            "{} {} {target}",
            cell(&edge["source"]),
            cell(&edge["relation"])
        )?;
        if edge["fragment"].is_string() {
            write!(out, "#{}", cell(&edge["fragment"]))?;
        }
        write!(
            out,
            " [{}] @ {}",
            cell(&edge["resolution"]),
            location(&edge["location"])
        )?;
        if edge["relation"] == "reference" {
            write!(out, " destination={}", cell(&edge["destination"]))?;
            if edge["target"].is_string() {
                write!(out, " path={}", cell(&edge["target_path"]))?;
            }
        }
        writeln!(out)?;
    }
    Ok(())
}

fn write_schemas(out: &mut impl Write, schemas: &Value) -> io::Result<()> {
    for schema in array(schemas) {
        writeln!(
            out,
            "Schema: {} [{}] dialect={} ({})",
            location(&schema["source"]),
            check_state(schema),
            cell(&schema["dialect"]),
            cell(&schema["dialect_source"])
        )?;
        for resource in array(&schema["resources"]) {
            if resource["pointer"] != "" {
                writeln!(
                    out,
                    "  resource {} [{}] dialect={} ({})",
                    cell(&resource["pointer"]),
                    check_state(resource),
                    cell(&resource["dialect"]),
                    cell(&resource["dialect_source"])
                )?;
            }
        }
    }
    Ok(())
}

fn write_diagrams(out: &mut impl Write, diagrams: &Value) -> io::Result<()> {
    for diagram in array(diagrams) {
        writeln!(
            out,
            "Diagram: {} [{}] type={} parser={}",
            location(&diagram["source"]),
            check_state(diagram),
            cell(&diagram["diagram_type"]),
            cell(&diagram["parser"])
        )?;
    }
    Ok(())
}

fn check_state(value: &Value) -> &'static str {
    if value["checked"] != true {
        "unchecked"
    } else if value["valid"] == true {
        "valid"
    } else {
        "invalid"
    }
}

fn location(value: &Value) -> String {
    let mut location = format!(
        "{}:{}:{}",
        cell(&value["path"]),
        value["line"],
        value["column"]
    );
    if value["field"].is_string() {
        location.push_str(&format!(" ({})", cell(&value["field"])));
    }
    location
}

fn array(value: &Value) -> &[Value] {
    value.as_array().map(Vec::as_slice).unwrap_or(&[])
}

fn joined(value: &Value) -> String {
    array(value).iter().map(cell).collect::<Vec<_>>().join(", ")
}

/// Keep metadata and diagnostics on their own lines. Bodies bypass this
/// presentation escaping and retain their original bytes.
fn cell(value: &Value) -> String {
    match value {
        Value::String(value) => {
            let mut escaped = String::with_capacity(value.len());
            for character in value.chars() {
                match character {
                    '\\' => escaped.push_str("\\\\"),
                    character if character.is_control() => {
                        escaped.extend(character.escape_default())
                    }
                    character => escaped.push(character),
                }
            }
            escaped
        }
        Value::Null => "?".into(),
        value => value.to_string(),
    }
}

fn count(count: usize, singular: &str, plural: &str) -> String {
    format!("{count} {}", if count == 1 { singular } else { plural })
}
