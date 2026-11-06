use serde_json::Value;
use std::{fs, path::Path, process::Command};
use tempfile::TempDir;

struct Project {
    directory: TempDir,
}

impl Project {
    fn new() -> Self {
        let project = Self {
            directory: tempfile::tempdir().unwrap(),
        };
        fs::create_dir(project.root()).unwrap();
        project.file(
            "README.md",
            "# Example application\n\nA specification for CLI tests.\n",
        );
        project
    }

    fn root(&self) -> std::path::PathBuf {
        self.directory.path().join("specs")
    }

    fn file(&self, path: &str, source: &str) {
        let path = self.root().join(path);
        fs::create_dir_all(path.parent().unwrap()).unwrap();
        fs::write(path, source).unwrap();
    }

    fn entity(&self, path: &str, id: &str, kind: &str, fields: &str, body: &str) {
        self.file(
            path,
            &format!("---\nid: {id}\ntype: {kind}\ntitle: {id}\n{fields}---\n{body}"),
        );
    }

    fn run(&self, arguments: &[&str]) -> (i32, Value) {
        let output = Command::new(env!("CARGO_BIN_EXE_intent"))
            .current_dir(self.directory.path())
            .env_remove("INTENT_ROOT")
            .arg("--json")
            .args(arguments)
            .output()
            .unwrap();
        assert!(
            output.stderr.is_empty(),
            "Unexpected stderr: {}",
            String::from_utf8_lossy(&output.stderr)
        );
        let data = serde_json::from_slice(&output.stdout).unwrap_or_else(|error| {
            panic!(
                "Invalid JSON: {error}: {}",
                String::from_utf8_lossy(&output.stdout)
            )
        });
        (output.status.code().unwrap(), data)
    }

    fn text(&self, arguments: &[&str]) -> (i32, String) {
        let output = Command::new(env!("CARGO_BIN_EXE_intent"))
            .current_dir(self.directory.path())
            .env_remove("INTENT_ROOT")
            .args(arguments)
            .output()
            .unwrap();
        assert!(output.stderr.is_empty(), "{:?}", output);
        (
            output.status.code().unwrap(),
            String::from_utf8(output.stdout).unwrap(),
        )
    }

    fn sample() -> Self {
        let project = Self::new();
        project.entity(
            "capabilities/workflow.md",
            "CAP-workflow",
            "capability",
            "",
            "# Joining\nAggregate overview.\n",
        );
        project.entity(
            "capabilities/invitations.md",
            "CAP-invitations",
            "capability",
            "part_of: [CAP-workflow]\n",
            "## Accept\nAccept an open invitation.\n",
        );
        project.entity(
            "capabilities/membership.md",
            "CAP-membership",
            "capability",
            "",
            "## Grant\nGrant membership.\n",
        );
        project.entity(
            "requirements/consent.md",
            "REQ-consent",
            "requirement",
            "specifies: [CAP-membership]\n",
            "Consent is required.\n",
        );
        project.entity("requirements/admission.md", "REQ-admission", "requirement", "specifies: [CAP-invitations, CAP-membership]\nrefines: [REQ-consent]\nassumes: [ASM-identity]\n", "Acceptance grants [membership](../capabilities/membership.md#grant).\n");
        project.entity(
            "assumptions/identity.md",
            "ASM-identity",
            "assumption",
            "",
            "Authentication identifies the actor.\n",
        );
        project
    }
}

fn codes(response: &Value) -> Vec<&str> {
    response["findings"]
        .as_array()
        .unwrap()
        .iter()
        .map(|finding| finding["code"].as_str().unwrap())
        .collect()
}

#[test]
fn inspection_responses_conform_to_the_published_common_envelope() {
    let schema: Value =
        serde_json::from_str(include_str!("../specs/contracts/response.schema.json")).unwrap();
    let validator = jsonschema::validator_for(&schema).unwrap();
    let project = Project::sample();
    for arguments in [
        vec!["list"],
        vec!["get", "CAP-invitations"],
        vec!["refs", "REQ-admission"],
        vec!["backlinks", "CAP-membership"],
        vec!["backlinks", "--file", "specs/README.md"],
        vec!["traverse", "CAP-workflow", "--depth", "0"],
        vec!["validate"],
        vec!["get", "absent"],
        vec!["--root", "absent", "list"],
    ] {
        let (_, response) = project.run(&arguments);
        let errors: Vec<_> = validator
            .iter_errors(&response)
            .map(|error| error.to_string())
            .collect();
        assert!(errors.is_empty(), "{arguments:?}: {errors:?}\n{response}");
    }
    project.file("README.md", "# Example\n[Invalid](.)\n");
    let (status, response) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(validator.is_valid(&response), "{response}");
}

#[test]
fn directory_references_are_invalid_and_do_not_hide_valid_file_links() {
    let project = Project::new();
    project.file(
        "README.md",
        "# Example\n[Folder](.)\n[Title](heading.md#title)\n[Section](heading.md#title-1)\n",
    );
    project.entity(
        "heading.md",
        "CAP-heading",
        "capability",
        "",
        "# Title\n\n## Title\n\n[Folder](.)\n[Introduction](README.md)\n",
    );
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(
        codes(&result),
        vec!["invalid_reference_target", "invalid_reference_target"]
    );
    let (status, refs) = project.run(&["refs", "CAP-heading"]);
    assert_eq!(status, 0);
    assert_eq!(refs["complete"], false);
    let edges = refs["data"]["edges"].as_array().unwrap();
    assert_eq!(edges.len(), 2);
    assert!(edges.iter().any(|edge| edge["resolution"] == "invalid"));
    assert!(edges.iter().any(|edge| edge["resolution"] == "file"));
    project.file(
        "README.md",
        "# Example\n[Title](heading.md#title)\n[Section](heading.md#title-1)\n[Unicode](heading.md#שָׁלוֹם)\n[NEL](heading.md#alpha-beta)\n[BOM](heading.md#alphabeta)\n",
    );
    project.entity(
        "heading.md",
        "CAP-heading",
        "capability",
        "",
        "# Title\n\n## Title\n\n## שָׁלוֹם\n\n## Alpha\u{85}Beta\n\n## Alpha\u{feff}Beta\n",
    );
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 0, "{result}");
}

#[test]
fn concepts_have_canonical_ids_and_plain_references_without_new_typed_relationships() {
    let project = Project::new();
    project.file("README.md", "# Hardware access\n\n[Registry](concepts/registry.md) is the external inventory. A [credential](concepts/credential.md) is distinct from inventory membership.\n");
    project.entity("concepts/registry.md", "CON-registry", "concept", "", "## Definition\nExternal hardware inventory; membership does not authenticate a terminal. See [Credential](credential.md#definition).\n");
    project.entity("concepts/credential.md", "CON-credential", "concept", "", "## Definition\nAn authentication credential held separately from [Registry](registry.md).\n");
    project.entity("capabilities/access.md", "CAP-access", "capability", "", "[Registry](../concepts/registry.md) supplies inventory, while credentials establish identity.\n");
    project.entity(
        "requirements/access.md",
        "REQ-access",
        "requirement",
        "specifies: [CAP-access]\n",
        "A [credential](../concepts/credential.md) is required.\n",
    );
    let before = tree(project.directory.path());
    let (status, valid) = project.run(&["validate"]);
    assert_eq!(status, 0, "{valid}");
    let (_, concepts) = project.run(&["list", "--type", "concept", "--text", "inventory"]);
    assert_eq!(concepts["data"]["entities"].as_array().unwrap().len(), 1);
    assert_eq!(concepts["data"]["entities"][0]["id"], "CON-registry");
    let (_, body) = project.text(&["get", "CON-registry"]);
    assert!(body.contains("[concept]"));
    assert!(body.contains("External hardware inventory"));
    let (_, incoming) = project.run(&["backlinks", "CON-registry", "--relation", "reference"]);
    assert_eq!(incoming["data"]["edges"].as_array().unwrap().len(), 2);
    let (_, context) = project.run(&[
        "traverse",
        "CON-registry",
        "--direction",
        "both",
        "--relation",
        "reference",
        "--depth",
        "2",
    ]);
    assert!(
        context["data"]["entities"]
            .as_array()
            .unwrap()
            .iter()
            .any(|entity| entity["id"] == "CON-credential")
    );
    assert_eq!(before, tree(project.directory.path()));
    project.entity(
        "bad.md",
        "CON-bad",
        "concept",
        "part_of: [CAP-access]\n",
        "[Missing concept](concepts/missing.md)\n",
    );
    project.entity(
        "bad-rule.md",
        "REQ-bad",
        "requirement",
        "specifies: [CON-registry]\n",
        "",
    );
    let (status, invalid) = project.run(&["validate"]);
    assert_eq!(status, 1);
    for code in ["source_type", "target_type", "broken_link"] {
        assert!(codes(&invalid).contains(&code), "{invalid}");
    }
}

#[test]
fn mermaid_validation_checks_entities_and_entry_page_without_rendering_or_mutation() {
    let project = Project::new();
    project.file(
        "README.md",
        "# Example\n\n```mermaid\nflowchart LR\n A[Start] --> B[Done]\n```\n",
    );
    let body = "# Flow\n\n```mermaid\nsequenceDiagram\n A->>B: Hello\n %% [Not a reference](absent.md)\n```\n\n~~~mermaid title=Lifecycle\nstateDiagram-v2\n [*] --> Open\n Open --> Closed: close\n~~~\n\n````markdown\n```mermaid\nnot-a-real-diagram\n```\n````\n\n    ```mermaid\n    invalid indented example\n    ```\n";
    project.entity("cap.md", "CAP-a", "capability", "", body);
    let before = tree(project.directory.path());
    let (status, report) = project.run(&["validate"]);
    assert_eq!(status, 0, "{report}");
    assert_eq!(report["data"]["diagrams"].as_array().unwrap().len(), 3);
    assert_eq!(report["coverage"]["mermaid_checked"], true);
    assert_eq!(report["coverage"]["mermaid_scan_complete"], true);
    assert_eq!(report["coverage"]["mermaid_diagrams_checked"], 3);
    assert!(
        report["data"]["diagrams"]
            .as_array()
            .unwrap()
            .iter()
            .all(|diagram| diagram["valid"] == true
                && diagram["parser"].as_str().unwrap().starts_with("Pele "))
    );
    let (_, text) = project.text(&["validate"]);
    assert!(text.contains("3 Mermaid diagrams"));
    assert!(text.contains("Diagram: README.md:4:1 [valid] type=flowchart"));
    assert!(text.contains("Mermaid syntax"));
    let standalone = Command::new(env!("CARGO_BIN_EXE_intent"))
        .current_dir(project.directory.path())
        .env_remove("INTENT_ROOT")
        .env("PATH", project.directory.path().join("no-external-tools"))
        .args(["--json", "validate"])
        .output()
        .unwrap();
    assert!(
        standalone.status.success(),
        "{}",
        String::from_utf8_lossy(&standalone.stderr)
    );
    let standalone: Value = serde_json::from_slice(&standalone.stdout).unwrap();
    assert_eq!(standalone["coverage"]["mermaid_diagrams_checked"], 3);
    assert_eq!(before, tree(project.directory.path()));
}

#[test]
fn mermaid_errors_are_located_and_syntax_checks_do_not_run_during_queries() {
    let project = Project::new();
    let body = "# Flow\n\n```mermaid\nflowchart LR\n A[Start --> B[End]\n```\n";
    project.entity("cap.md", "CAP-a", "capability", "", body);
    for command in [
        vec!["list", "--body"],
        vec!["get", "CAP-a"],
        vec!["refs", "CAP-a"],
        vec!["traverse", "CAP-a"],
    ] {
        let (status, query) = project.run(&command);
        assert_eq!(status, 0);
        assert_eq!(query["complete"], true);
        assert!(!codes(&query).contains(&"mermaid_syntax"));
        assert_eq!(query["coverage"]["mermaid_checked"], false);
    }
    let (status, report) = project.run(&["validate"]);
    assert_eq!(status, 1);
    let finding = report["findings"]
        .as_array()
        .unwrap()
        .iter()
        .find(|finding| finding["code"] == "mermaid_syntax")
        .unwrap();
    assert_eq!(finding["location"]["path"], "cap.md");
    assert_eq!(finding["location"]["line"], 10);
    assert_eq!(finding["location"]["column"], 15);
    assert_eq!(finding["entity"], "CAP-a");
    assert_eq!(report["coverage"]["mermaid_checked"], true);
    assert_eq!(report["data"]["diagrams"][0]["checked"], true);
    assert_eq!(report["data"]["diagrams"][0]["valid"], false);
}

#[test]
fn unsupported_limited_and_unclosed_mermaid_blocks_are_explicitly_unchecked() {
    let project = Project::new();
    project.file(
        "README.md",
        "# Example\n```mermaid\nnot-a-real-diagram\n```\n",
    );
    project.entity(
        "large.md",
        "CAP-large",
        "capability",
        "",
        &format!("```mermaid\nflowchart LR\n%% {}\n```\n", "x".repeat(51_000)),
    );
    project.entity(
        "open.md",
        "CAP-open",
        "capability",
        "",
        "```mermaid\nsequenceDiagram\n A->>B: Hi\n",
    );
    project.entity(
        "valid.md",
        "CAP-valid",
        "capability",
        "",
        "```mermaid\nsequenceDiagram\n A->>B: Hi\n```\n",
    );
    let (status, report) = project.run(&["validate"]);
    assert_eq!(status, 1);
    for code in ["mermaid_unsupported", "mermaid_limit", "mermaid_fence"] {
        assert!(codes(&report).contains(&code), "{report}");
    }
    assert_eq!(report["coverage"]["mermaid_checked"], false);
    assert_eq!(report["coverage"]["mermaid_diagrams"], 4);
    assert_eq!(report["coverage"]["mermaid_diagrams_checked"], 1);
    let (_, text) = project.text(&["validate"]);
    assert!(text.contains("[unchecked]"));
    assert!(text.contains("Mermaid syntax"));
    fs::write(project.root().join("README.md"), b"\xff").unwrap();
    let (_, unreadable) = project.run(&["validate"]);
    assert_eq!(unreadable["coverage"]["mermaid_scan_complete"], false);
}

#[test]
fn mermaid_diagnostics_translate_unicode_columns_and_crlf_entry_page_lines() {
    let project = Project::new();
    project.file(
        "README.md",
        "# Example\r\n\r\n```mermaid\r\nflowchart LR\r\n A[😀 --> B[End]\r\n```\r\n",
    );
    let (status, report) = project.run(&["validate"]);
    assert_eq!(status, 1);
    let finding = report["findings"]
        .as_array()
        .unwrap()
        .iter()
        .find(|finding| finding["code"] == "mermaid_syntax")
        .unwrap();
    assert_eq!(finding["location"]["path"], "README.md");
    assert_eq!(finding["location"]["line"], 5);
    assert_eq!(finding["location"]["column"], 14);
    assert!(finding["entity"].is_null());
}

#[test]
fn duplicate_entity_ids_do_not_suppress_physical_mermaid_checks() {
    let project = Project::new();
    project.entity(
        "a.md",
        "CAP-duplicate",
        "capability",
        "",
        "```mermaid\nflowchart LR\n A[Start --> B[End]\n```\n",
    );
    project.entity(
        "b.md",
        "CAP-duplicate",
        "capability",
        "",
        "```mermaid\nsequenceDiagram\n A->>B: Hello\n```\n",
    );
    let (status, report) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&report).contains(&"duplicate_id"));
    assert!(codes(&report).contains(&"mermaid_syntax"));
    assert_eq!(report["data"]["diagrams"].as_array().unwrap().len(), 2);
    assert_eq!(report["coverage"]["mermaid_diagrams_checked"], 2);
    assert_eq!(report["coverage"]["mermaid_checked"], true);
}

#[test]
fn decisions_are_readable_searchable_and_traversable_in_both_directions_without_proving_satisfaction()
 {
    let project = Project::new();
    project.entity(
        "capabilities/replay.md",
        "CAP-replay",
        "capability",
        "",
        "Reject repeated messages.\n",
    );
    project.entity(
        "requirements/replay.md",
        "REQ-replay",
        "requirement",
        "specifies: [CAP-replay]\n",
        "Prevent message replay.\n",
    );
    project.entity(
        "requirements/space.md",
        "REQ-space",
        "requirement",
        "specifies: [CAP-replay]\n",
        "Keep storage bounded.\n",
    );
    let body = "## Choice\nRetain at most 512 records.\n\n## Rationale and limits\nThis accepts a bounded replay history.\n";
    project.entity(
        "decisions/replay-window.md",
        "DEC-window",
        "decision",
        "addresses: [REQ-replay, REQ-space]\n",
        body,
    );
    let before = tree(project.directory.path());
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 0, "{result}");
    let (_, listed) = project.run(&["list", "--type", "decision", "--text", "512", "--body"]);
    assert_eq!(listed["data"]["entities"].as_array().unwrap().len(), 1);
    assert_eq!(listed["data"]["entities"][0]["type"], "decision");
    assert_eq!(listed["data"]["entities"][0]["body"], body);
    let (_, text) = project.text(&["get", "DEC-window"]);
    assert!(text.contains("addresses: REQ-replay, REQ-space"));
    assert!(text.ends_with(body));
    let (_, outgoing) = project.run(&["refs", "DEC-window", "--relation", "addresses"]);
    assert_eq!(outgoing["data"]["edges"].as_array().unwrap().len(), 2);
    assert_eq!(outgoing["coverage"]["markdown_references_checked"], false);
    assert!(
        outgoing["data"]["edges"]
            .as_array()
            .unwrap()
            .iter()
            .all(|edge| edge["resolution"] == "resolved")
    );
    let (_, incoming) = project.run(&["backlinks", "REQ-replay", "--relation", "addresses"]);
    assert_eq!(incoming["data"]["edges"][0]["source"], "DEC-window");
    let (_, context) = project.run(&[
        "traverse",
        "REQ-replay",
        "--relation",
        "addresses",
        "--direction",
        "in",
        "--depth",
        "1",
    ]);
    assert_eq!(context["data"]["entities"].as_array().unwrap().len(), 2);
    let (_, targets) = project.run(&[
        "traverse",
        "DEC-window",
        "--relation",
        "addresses",
        "--depth",
        "1",
    ]);
    assert_eq!(targets["data"]["entities"].as_array().unwrap().len(), 3);
    assert_eq!(before, tree(project.directory.path()));
}

#[test]
fn decisions_require_requirement_targets_and_preserve_diagnostics_on_incomplete_graphs() {
    let project = Project::new();
    project.entity("cap.md", "CAP-a", "capability", "", "");
    project.entity("rule.md", "REQ-a", "requirement", "", "");
    project.entity("duplicate-a.md", "REQ-duplicate", "requirement", "", "");
    project.entity("duplicate-b.md", "REQ-duplicate", "requirement", "", "");
    project.entity(
        "decision.md",
        "DEC-a",
        "decision",
        "addresses: [REQ-a, REQ-a, CAP-a, REQ-missing, REQ-duplicate, DEC-a]\n",
        "",
    );
    project.entity("empty.md", "DEC-empty", "decision", "", "");
    project.entity(
        "empty-list.md",
        "DEC-empty-list",
        "decision",
        "addresses: []\n",
        "",
    );
    project.entity(
        "source.md",
        "REQ-source",
        "requirement",
        "addresses: [REQ-a]\n",
        "",
    );
    project.entity(
        "scalar.md",
        "DEC-scalar",
        "decision",
        "addresses: REQ-a\n",
        "",
    );
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    let findings = codes(&result);
    for expected in [
        "missing_addresses",
        "target_type",
        "source_type",
        "unknown_target",
        "ambiguous_target",
        "duplicate_edge",
        "self_relationship",
        "schema",
    ] {
        assert!(findings.contains(&expected), "Missing {expected}: {result}");
    }
    assert_eq!(
        findings
            .iter()
            .filter(|&&code| code == "missing_addresses")
            .count(),
        2
    );
    let (status, partial) = project.run(&["list", "--type", "decision"]);
    assert_eq!(status, 0);
    assert_eq!(partial["complete"], false);
    assert_eq!(partial["data"]["entities"].as_array().unwrap().len(), 3);
}

#[test]
fn entry_point_is_required_plain_markdown_with_checked_links_and_no_entity_identity() {
    let project = Project::new();
    project.entity(
        "capabilities/example.md",
        "CAP-example",
        "capability",
        "",
        "## Act\nSee [the introduction](../README.md#purpose).\n",
    );
    fs::remove_file(project.root().join("README.md")).unwrap();
    let (status, missing) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&missing).contains(&"entry_point"));
    let (status, partial) = project.run(&["list"]);
    assert_eq!(status, 0);
    assert_eq!(partial["complete"], false);
    assert_eq!(partial["data"]["entities"].as_array().unwrap().len(), 1);

    project.file("README.md", "# Example\n\n## Purpose\n\nStart with [the activity](capabilities/example.md#act), then [return](#purpose).\n");
    let before = tree(project.directory.path());
    let (status, valid) = project.run(&["validate"]);
    assert_eq!(status, 0, "{valid}");
    assert_eq!(valid["coverage"]["files_discovered"], 1);
    assert_eq!(valid["coverage"]["entry_point_checked"], true);
    let (_, listed) = project.run(&["list"]);
    assert_eq!(listed["data"]["entities"].as_array().unwrap().len(), 1);
    assert_eq!(listed["coverage"]["entry_point_checked"], false);
    assert_eq!(before, tree(project.directory.path()));

    fs::write(
        project.directory.path().join("external.schema.json"),
        "{\"type\":42}",
    )
    .unwrap();
    project.file("README.md", "# Example\n\n[Unknown action](capabilities/example.md#missing)\n[Missing file](absent.md)\n[Contract](../external.schema.json)\n");
    let (status, invalid) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&invalid).contains(&"broken_fragment"));
    assert!(codes(&invalid).contains(&"broken_link"));
    assert_eq!(invalid["data"]["schemas"].as_array().unwrap().len(), 1);
    assert_eq!(invalid["data"]["schemas"][0]["valid"], false);
    let finding = invalid["findings"]
        .as_array()
        .unwrap()
        .iter()
        .find(|finding| finding["code"] == "broken_fragment")
        .unwrap();
    assert_eq!(finding["location"]["path"], "README.md");
    assert_eq!(finding["location"]["line"], 3);
    assert!(finding["entity"].is_null());

    fs::write(project.root().join("README.md"), b"# Invalid\n\xff").unwrap();
    let (_, metadata) = project.run(&["list"]);
    assert_eq!(metadata["complete"], true);
    let (status, unreadable) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&unreadable).contains(&"read_file"));
    project.file("README.md", "# Example\n");
    project.file(
        "capabilities/README.md",
        "# This is not the root entry page\n",
    );
    let (status, nested) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&nested).contains(&"front_matter"));
}

fn tree(path: &Path) -> Vec<(std::path::PathBuf, Vec<u8>)> {
    let mut result = vec![];
    for entry in fs::read_dir(path).unwrap() {
        let path = entry.unwrap().path();
        if path.is_dir() {
            result.extend(tree(&path));
        } else {
            result.push((path.clone(), fs::read(path).unwrap()));
        }
    }
    result.sort_by(|a, b| a.0.cmp(&b.0));
    result
}

#[test]
fn agent_workflow_queries_filters_reads_and_validates_without_mutating_files() {
    let project = Project::sample();
    let before = tree(&project.root());
    let (status, validation) = project.run(&["validate"]);
    assert_eq!(status, 0, "{validation}");
    assert_eq!(validation["data"]["valid"], true);
    let (_, query) = project.run(&["list", "--type", "requirement"]);
    assert_eq!(query["data"]["entities"].as_array().unwrap().len(), 2);
    assert!(query["data"]["entities"][0].get("body").is_none());
    assert_eq!(query["coverage"]["markdown_references_checked"], false);
    let (_, search) = project.run(&["list", "--text", "ACCEPTANCE membership", "--body"]);
    assert_eq!(search["data"]["entities"].as_array().unwrap().len(), 1);
    assert_eq!(search["data"]["entities"][0]["id"], "REQ-admission");
    let (_, get) = project.run(&["get", "CAP-membership"]);
    assert_eq!(
        get["data"]["entity"]["body"],
        "## Grant\nGrant membership.\n"
    );
    assert_eq!(before, tree(&project.root()));
}

#[test]
fn references_distinguish_mentions_from_semantic_claims_and_support_incoming_queries() {
    let project = Project::sample();
    let (_, outgoing) = project.run(&["refs", "REQ-admission"]);
    let edges = outgoing["data"]["edges"].as_array().unwrap();
    assert_eq!(edges.len(), 5);
    let reference = edges
        .iter()
        .find(|edge| edge["relation"] == "reference")
        .unwrap();
    assert_eq!(reference["target"], "CAP-membership");
    assert_eq!(reference["fragment"], "grant");
    assert_eq!(reference["resolution"], "resolved");
    let (_, incoming) = project.run(&["backlinks", "CAP-membership", "--relation", "specifies"]);
    assert_eq!(incoming["data"]["edges"].as_array().unwrap().len(), 2);
    assert_eq!(incoming["coverage"]["markdown_references_checked"], false);
}

#[test]
fn bounded_traversal_exposes_the_frontier_and_preserves_direction_and_relation_filters() {
    let project = Project::sample();
    let (status, limited) = project.run(&[
        "traverse",
        "REQ-admission",
        "--direction",
        "out",
        "--depth",
        "0",
    ]);
    assert_eq!(status, 0);
    assert_eq!(limited["complete"], false);
    assert_eq!(limited["scope"]["truncated"], true);
    assert_eq!(limited["data"]["entities"].as_array().unwrap().len(), 1);
    assert!(
        !limited["data"]["boundary_edges"]
            .as_array()
            .unwrap()
            .is_empty()
    );
    let (_, neighborhood) = project.run(&[
        "traverse",
        "REQ-admission",
        "--direction",
        "out",
        "--relation",
        "specifies,assumes",
        "--depth",
        "1",
    ]);
    assert_eq!(neighborhood["complete"], true);
    assert_eq!(
        neighborhood["data"]["entities"].as_array().unwrap().len(),
        4
    );
    assert_eq!(neighborhood["data"]["edges"].as_array().unwrap().len(), 3);
    let (_, incoming) = project.run(&[
        "traverse",
        "CAP-workflow",
        "--direction",
        "in",
        "--relation",
        "part_of",
        "--depth",
        "5",
    ]);
    assert_eq!(incoming["data"]["entities"].as_array().unwrap().len(), 2);
}

#[test]
fn invalid_files_do_not_hide_usable_entities_or_make_validation_succeed() {
    let project = Project::sample();
    project.file("broken.md", "---\nid: [unfinished\n---\n");
    project.entity(
        "wrong-type.md",
        "ASM-wrong",
        "assumption",
        "specifies: [CAP-invitations]\n",
        "Invalid source type.\n",
    );
    project.entity(
        "unknown.md",
        "REQ-missing",
        "requirement",
        "assumes: [ASM-missing]\n",
        "Missing target.\n",
    );
    let (status, query) = project.run(&["get", "CAP-membership"]);
    assert_eq!(status, 0);
    assert_eq!(query["ok"], true);
    assert_eq!(query["complete"], false);
    assert!(codes(&query).contains(&"schema"));
    let (status, validation) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(validation["ok"], false);
    assert!(codes(&validation).contains(&"source_type"));
    assert!(codes(&validation).contains(&"unknown_target"));
    assert!(
        validation["findings"]
            .as_array()
            .unwrap()
            .iter()
            .all(|finding| finding["location"]["line"].as_u64().unwrap() > 0)
    );
}

#[test]
fn duplicate_ids_remain_ambiguous_even_when_a_markdown_link_names_one_file() {
    let project = Project::new();
    project.entity("first.md", "CAP-duplicate", "capability", "", "First\n");
    project.entity("second.md", "CAP-duplicate", "capability", "", "Second\n");
    project.entity(
        "requirement.md",
        "REQ-use",
        "requirement",
        "specifies: [CAP-duplicate]\n",
        "[one](first.md)\n",
    );
    let (status, response) = project.run(&["get", "CAP-duplicate"]);
    assert_eq!(status, 2);
    assert_eq!(response["data"], Value::Null);
    let (_, response) = project.run(&["refs", "REQ-use"]);
    assert_eq!(response["data"]["edges"][0]["resolution"], "ambiguous");
    assert_eq!(response["data"]["edges"][1]["resolution"], "ambiguous");
    assert!(codes(&response).contains(&"ambiguous_reference"));
    let (_, traversal) = project.run(&["traverse", "REQ-use", "--direction", "out"]);
    assert_eq!(traversal["data"]["entities"].as_array().unwrap().len(), 1);
}

#[test]
fn validates_each_hierarchy_without_treating_markdown_cycles_as_errors() {
    let project = Project::new();
    project.entity(
        "a.md",
        "CAP-a",
        "capability",
        "part_of: [CAP-b]\n",
        "[b](b.md)\n",
    );
    project.entity(
        "b.md",
        "CAP-b",
        "capability",
        "part_of: [CAP-a]\n",
        "[a](a.md)\n",
    );
    project.entity("r.md", "REQ-r", "requirement", "refines: [REQ-s]\n", "");
    project.entity("s.md", "REQ-s", "requirement", "refines: [REQ-r]\n", "");
    let (status, response) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(
        codes(&response)
            .iter()
            .filter(|&&code| code == "cycle")
            .count(),
        2
    );
    project.entity("a.md", "CAP-a", "capability", "", "[b](b.md)\n");
    project.entity("b.md", "CAP-b", "capability", "", "[a](a.md)\n");
    project.entity("r.md", "REQ-r", "requirement", "", "");
    project.entity("s.md", "REQ-s", "requirement", "", "");
    assert_eq!(project.run(&["validate"]).0, 0);
}

#[test]
fn reports_duplicate_self_and_wrong_target_relationships_without_silent_normalization() {
    let project = Project::new();
    project.entity(
        "a.md",
        "CAP-a",
        "capability",
        "part_of: [CAP-a, CAP-a, ASM-env]\n",
        "",
    );
    project.entity("env.md", "ASM-env", "assumption", "", "");
    let (status, response) = project.run(&["validate"]);
    assert_eq!(status, 1);
    for code in ["duplicate_edge", "self_relationship", "target_type"] {
        assert!(codes(&response).contains(&code), "{response}");
    }
}

#[test]
fn inline_links_support_sections_and_encoding_without_parsing_code_as_links() {
    let project = Project::new();
    project.entity(
        "target space.md",
        "CAP-target",
        "capability",
        "",
        "# Héllo, World!\n# Repeat\n# Repeat\n## Chosen\n",
    );
    project.entity("links.md", "REQ-links", "requirement", "", "[unicode](target%20space.md#h%C3%A9llo-world)\n[repeat](target%20space.md#repeat-1)\n[custom](target%20space.md#chosen)\n\n`[inline](missing.md)`\n```markdown\n[fenced](missing.md)\n```\n[web](https://example.org/a#not-local)\n");
    let (status, response) = project.run(&["validate"]);
    assert_eq!(status, 0, "{response}");
    let (_, refs) = project.run(&["refs", "REQ-links"]);
    assert_eq!(refs["data"]["edges"].as_array().unwrap().len(), 3);
    project.entity(
        "bad.md",
        "REQ-bad",
        "requirement",
        "",
        "[file](absent.md)\n[section](links.md#absent)\n",
    );
    let (status, response) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&response).contains(&"broken_link"));
    assert!(codes(&response).contains(&"broken_fragment"));
    let file = response["findings"]
        .as_array()
        .unwrap()
        .iter()
        .find(|finding| finding["code"] == "broken_link")
        .unwrap();
    assert_eq!(file["location"]["line"], 6);
}

#[test]
fn metadata_and_selected_reads_do_not_decode_unrelated_bodies() {
    let project = Project::new();
    project.entity("good.md", "CAP-good", "capability", "", "Body\n");
    let mut invalid = b"---\nid: CAP-binary\ntype: capability\ntitle: Binary\n---\n".to_vec();
    invalid.extend([0xff, 0xfe]);
    fs::write(project.root().join("binary.md"), invalid).unwrap();
    assert_eq!(project.run(&["list"]).0, 0);
    assert_eq!(project.run(&["get", "CAP-good"]).0, 0);
    let (status, response) = project.run(&["get", "CAP-binary"]);
    assert_eq!(status, 2);
    assert!(codes(&response).contains(&"read_file"));
    assert_eq!(project.run(&["validate"]).0, 1);
}

#[test]
fn rejects_malformed_metadata_and_supports_bom_crlf_and_identity_independent_of_filename() {
    let project = Project::new();
    project.file("arbitrary-name.md", "\u{feff}---\r\nid: CAP-stable\r\ntype: capability\r\ntitle: Stable\r\n---\r\n## Action\r\n");
    assert_eq!(project.run(&["get", "CAP-stable"]).0, 0);
    for (path, source) in [
        (
            "unknown.md",
            "---\nid: CAP-unknown\ntype: capability\ntitle: Unknown\nnotes: []\n---\n",
        ),
        (
            "duplicate.md",
            "---\nid: CAP-dup\nid: CAP-other\ntype: capability\ntitle: Duplicate\n---\n",
        ),
        (
            "scalar.md",
            "---\nid: CAP-scalar\ntype: capability\ntitle: Scalar\npart_of: CAP-stable\n---\n",
        ),
        (
            "empty.md",
            "---\nid: ''\ntype: capability\ntitle: Empty\n---\n",
        ),
        ("unclosed.md", "---\nid: CAP-unclosed\n"),
    ] {
        project.file(path, source);
    }
    let (status, response) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(response["coverage"]["entities_loaded"], 1);
    assert_eq!(response["coverage"]["files_discovered"], 6);
}

#[test]
fn help_and_version_work_without_a_repository_and_missing_roots_return_json_errors() {
    let project = Project::new();
    fs::remove_file(project.root().join("README.md")).unwrap();
    fs::remove_dir(project.root()).unwrap();
    for argument in ["--help", "--version"] {
        let output = Command::new(env!("CARGO_BIN_EXE_intent"))
            .current_dir(project.directory.path())
            .env_remove("INTENT_ROOT")
            .arg(argument)
            .output()
            .unwrap();
        assert!(output.status.success());
        assert!(output.stderr.is_empty());
        assert!(!String::from_utf8_lossy(&output.stdout).contains("ontology"));
    }
    let removed = Command::new(env!("CARGO_BIN_EXE_intent"))
        .arg("ontology")
        .output()
        .unwrap();
    assert_eq!(removed.status.code(), Some(2));
    let (status, response) = project.run(&["list"]);
    assert_eq!(status, 2);
    assert!(codes(&response).contains(&"root"));
}

#[test]
fn string_fields_are_not_silently_coerced_from_numbers_or_booleans() {
    let project = Project::new();
    project.file(
        "numeric-id.md",
        "---\nid: 123\ntype: capability\ntitle: Numeric\n---\n",
    );
    project.file(
        "boolean-title.md",
        "---\nid: CAP-boolean\ntype: capability\ntitle: true\n---\n",
    );
    project.file(
        "numeric-target.md",
        "---\nid: CAP-target\ntype: capability\ntitle: Target\npart_of: [123]\n---\n",
    );
    let (status, response) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(response["coverage"]["entities_loaded"], 0);
    assert_eq!(codes(&response), vec!["schema", "schema", "schema"]);
}

#[test]
fn external_file_references_remain_terminal_and_invalid_entity_targets_are_reported() {
    let project = Project::new();
    fs::write(
        project.directory.path().join("design.md"),
        "# Context\nDetails\n",
    )
    .unwrap();
    project.entity(
        "a.md",
        "CAP-a",
        "capability",
        "",
        "[design](../design.md#context)\n",
    );
    let (status, response) = project.run(&["refs", "CAP-a"]);
    assert_eq!(status, 0);
    assert_eq!(response["data"]["edges"][0]["resolution"], "file");
    assert_eq!(response["data"]["edges"][0]["target"], Value::Null);
    let (_, response) = project.run(&["traverse", "CAP-a"]);
    assert_eq!(response["data"]["entities"].as_array().unwrap().len(), 1);
    project.file("bad.md", "Missing front matter\n");
    project.entity(
        "a.md",
        "CAP-a",
        "capability",
        "",
        "[invalid](bad.md)\n[unsupported][name]\n",
    );
    let (status, response) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&response).contains(&"invalid_reference_target"));
    assert!(codes(&response).contains(&"link_syntax"));
}

#[test]
fn discovery_works_from_nested_directories_and_explicit_roots_override_the_environment() {
    let project = Project::sample();
    let old_root = project.directory.path().join(".intent");
    fs::create_dir(&old_root).unwrap();
    fs::write(
        old_root.join("ignored.md"),
        "Not the selected specification",
    )
    .unwrap();
    let nested = project.directory.path().join("src/nested");
    fs::create_dir_all(&nested).unwrap();
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .current_dir(&nested)
        .env_remove("INTENT_ROOT")
        .args(["list", "--json"])
        .output()
        .unwrap();
    assert!(output.status.success());
    let response: Value = serde_json::from_slice(&output.stdout).unwrap();
    assert_eq!(
        response["root"],
        project.root().canonicalize().unwrap().to_str().unwrap()
    );
    assert_eq!(response["data"]["entities"].as_array().unwrap().len(), 6);

    let nearest = project.directory.path().join("src/specs");
    fs::create_dir(&nearest).unwrap();
    fs::write(
        nearest.join("local.md"),
        "---\nid: CAP-local\ntype: capability\ntitle: Local\n---\n",
    )
    .unwrap();
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .current_dir(&nested)
        .env_remove("INTENT_ROOT")
        .args(["list", "--json"])
        .output()
        .unwrap();
    assert!(output.status.success());
    let response: Value = serde_json::from_slice(&output.stdout).unwrap();
    assert_eq!(
        response["root"],
        nearest.canonicalize().unwrap().to_str().unwrap()
    );
    assert_eq!(response["data"]["entities"][0]["id"], "CAP-local");

    let configured = project.directory.path().join("custom-specification");
    fs::create_dir(&configured).unwrap();
    fs::write(
        configured.join("custom.md"),
        "---\nid: CAP-custom\ntype: capability\ntitle: Custom\n---\n",
    )
    .unwrap();
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .current_dir(&nested)
        .env("INTENT_ROOT", &configured)
        .args(["list", "--json"])
        .output()
        .unwrap();
    assert!(output.status.success());
    let response: Value = serde_json::from_slice(&output.stdout).unwrap();
    assert_eq!(
        response["root"],
        configured.canonicalize().unwrap().to_str().unwrap()
    );
    assert_eq!(response["data"]["entities"][0]["id"], "CAP-custom");

    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .current_dir(&nested)
        .env("INTENT_ROOT", "nonexistent")
        .arg("--root")
        .arg(project.root())
        .args(["validate", "--json"])
        .output()
        .unwrap();
    assert!(
        output.status.success(),
        "{}",
        String::from_utf8_lossy(&output.stdout)
    );
    let response: Value = serde_json::from_slice(&output.stdout).unwrap();
    assert_eq!(
        response["root"],
        project.root().canonicalize().unwrap().to_str().unwrap()
    );
    assert_eq!(response["data"]["entities"], 6);
}

#[test]
fn long_hierarchies_and_reference_cycles_terminate() {
    let project = Project::new();
    for index in 0..600 {
        let parent = if index == 599 {
            String::new()
        } else {
            format!("part_of: [CAP-{}]\n", index + 1)
        };
        project.entity(
            &format!("{index}.md"),
            &format!("CAP-{index}"),
            "capability",
            &parent,
            "[self](#section)\n## Section\n",
        );
    }
    let (status, response) = project.run(&["validate"]);
    assert_eq!(status, 0, "{response}");
    let (_, response) =
        project.run(&["traverse", "CAP-0", "--direction", "out", "--depth", "1000"]);
    assert_eq!(response["complete"], true);
    assert_eq!(response["data"]["entities"].as_array().unwrap().len(), 600);
}

#[test]
fn repository_validation_checks_native_and_inline_contracts_without_mutating_them() {
    let project = Project::sample();
    project.file("contracts/request.schema.json", r#"{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","properties":{"name":{"type":"string"}},"required":["name"]}"#);
    project.file(
        "contracts/response.schema.yaml",
        "type: object\nproperties:\n  count:\n    type: integer\n    minimum: 0\n",
    );
    project.entity("requirements/contracts.md", "REQ-contracts", "requirement", "specifies: [CAP-membership]\n", "## Contract\n```json-schema\n{\n    \"type\": \"string\",\n    \"description\": \"[not a graph reference](absent.md)\"\n}\n```\n~~~yaml-schema\nfalse\n~~~\n```json\nThis is ordinary example data, not a schema.\n```\n");
    let before = tree(&project.root());
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 0, "{result}");
    assert_eq!(result["coverage"]["json_schemas_checked"], true);
    assert_eq!(result["coverage"]["schema_sources_checked"], 4);
    assert_eq!(result["data"]["schemas"].as_array().unwrap().len(), 4);
    assert!(
        result["data"]["schemas"]
            .as_array()
            .unwrap()
            .iter()
            .all(|schema| schema["valid"] == true)
    );
    assert_eq!(before, tree(&project.root()));
}

#[test]
fn schema_failures_include_document_identity_and_json_pointer_without_blocking_queries() {
    let project = Project::sample();
    project.entity(
        "requirements/contract.md",
        "REQ-contract",
        "requirement",
        "",
        "## Input\n\n```json-schema\n{\n  \"type\": 17,\n  \"minimum\": \"zero\"\n}\n```\n",
    );
    let (_, query) = project.run(&["get", "REQ-contract"]);
    assert_eq!(query["ok"], true);
    assert_eq!(query["coverage"]["json_schemas_checked"], false);
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    let findings: Vec<_> = result["findings"]
        .as_array()
        .unwrap()
        .iter()
        .filter(|finding| finding["code"] == "schema_meta")
        .collect();
    assert!(
        findings
            .iter()
            .any(|finding| finding["location"]["field"] == "/type"),
        "{result}"
    );
    assert!(
        findings
            .iter()
            .any(|finding| finding["location"]["field"] == "/minimum"),
        "{result}"
    );
    assert!(
        findings
            .iter()
            .all(|finding| finding["entity"] == "REQ-contract" && finding["location"]["line"] == 9)
    );
}

#[test]
fn contract_checks_report_parse_errors_and_unclosed_blocks_and_ignore_nested_examples() {
    let project = Project::new();
    project.entity(
        "example.md",
        "CAP-example",
        "capability",
        "",
        "````markdown\n```json-schema\n{\"type\": 42}\n```\n````\n```json\n{\"type\": 42}\n```\n",
    );
    assert_eq!(project.run(&["validate"]).0, 0);
    project.file("bad.schema.json", "{\n  \"type\":\n}");
    project.entity(
        "open.md",
        "REQ-open",
        "requirement",
        "",
        "```json-schema\n{\"type\": \"string\"}\n",
    );
    project.entity(
        "yaml.md",
        "REQ-yaml",
        "requirement",
        "",
        "```yaml-schema\ntype: [\n```\n",
    );
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&result).contains(&"schema_parse"));
    assert!(codes(&result).contains(&"schema_fence"));
    assert_eq!(result["coverage"]["schema_sources"], 3);
}

#[test]
fn linked_native_schemas_are_checked_once_including_files_outside_the_entity_root() {
    let project = Project::sample();
    fs::write(
        project.directory.path().join("public.schema.json"),
        "{\"type\": 42}",
    )
    .unwrap();
    project.entity(
        "linked.md",
        "REQ-linked",
        "requirement",
        "",
        "[input](../public.schema.json) and [same input](../public.schema.json).\n",
    );
    let (_, query) = project.run(&["list"]);
    assert_eq!(query["coverage"]["json_schemas_checked"], false);
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(result["data"]["schemas"].as_array().unwrap().len(), 1);
    assert!(codes(&result).contains(&"schema_meta"));
}

#[test]
fn supported_dialects_are_explicit_and_unknown_meta_schemas_are_not_fetched_or_panicked_on() {
    let project = Project::new();
    for (index, dialect) in [
        "http://json-schema.org/draft-04/schema#",
        "http://json-schema.org/draft-06/schema#",
        "http://json-schema.org/draft-07/schema#",
        "https://json-schema.org/draft/2019-09/schema",
        "https://json-schema.org/draft/2020-12/schema",
    ]
    .iter()
    .enumerate()
    {
        project.file(
            &format!("{index}.schema.json"),
            &serde_json::json!({"$schema": dialect, "type": "string"}).to_string(),
        );
    }
    project.file("default.schema.json", "false");
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 0, "{result}");
    assert_eq!(result["data"]["schemas"][5]["dialect_source"], "default");
    project.file(
        "unknown.schema.json",
        r#"{"$schema":"https://example.invalid/custom-meta","type":"string"}"#,
    );
    project.file(
        "malformed.schema.json",
        r#"{"$schema":123,"type":"string"}"#,
    );
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(
        codes(&result)
            .iter()
            .filter(|&&code| code == "schema_dialect")
            .count(),
        2
    );
}

#[test]
fn meta_validation_does_not_resolve_payload_references_or_claim_to_validate_openapi() {
    let project = Project::new();
    project.file("reference.schema.json", r#"{"$schema":"https://json-schema.org/draft/2020-12/schema","$ref":"https://example.invalid/not-fetched.json"}"#);
    project.file("ordinary.json", "not even JSON; not declared as a schema");
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 0, "{result}");
    assert_eq!(result["coverage"]["schema_references_checked"], false);
    assert_eq!(result["coverage"]["payloads_checked"], false);
    assert_eq!(result["coverage"]["openapi_checked"], false);
    project.file(
        "mislabelled.schema.yaml",
        "openapi: 3.1.1\ninfo:\n  title: API\n  version: '1'\npaths: {}\n",
    );
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&result).contains(&"schema_kind"));
}

#[test]
fn unreadable_bodies_preserve_metadata_ambiguity_and_report_unavailable_content() {
    let project = Project::new();
    project.entity("a.md", "CAP-duplicate", "capability", "", "Readable body");
    project.entity("b.md", "CAP-duplicate", "capability", "", "");
    let path = project.root().join("b.md");
    let mut bytes = fs::read(&path).unwrap();
    bytes.push(0xff);
    fs::write(path, bytes).unwrap();
    for args in [
        vec!["get", "CAP-duplicate"],
        vec!["refs", "CAP-duplicate"],
        vec!["traverse", "CAP-duplicate"],
    ] {
        let (status, result) = project.run(&args);
        assert_eq!(status, 2, "{result}");
        assert!(codes(&result).contains(&"duplicate_id"));
    }
    let (_, result) = project.run(&["list", "--body"]);
    assert_eq!(result["data"]["entities"].as_array().unwrap().len(), 2);
    assert_eq!(result["data"]["entities"][1]["body"], Value::Null);
    assert_eq!(result["complete"], false);
    assert!(codes(&result).contains(&"read_file"));

    fs::remove_file(project.root().join("a.md")).unwrap();
    let (status, result) = project.run(&["get", "CAP-duplicate"]);
    assert_eq!(status, 2, "{result}");
    assert!(codes(&result).contains(&"read_file"));
    let (_, result) = project.run(&["traverse", "CAP-duplicate"]);
    assert_eq!(result["data"]["entities"][0]["body"], Value::Null);
}

#[test]
fn ambiguous_sources_do_not_suppress_physical_contract_validation() {
    let project = Project::new();
    fs::write(
        project.directory.path().join("input.schema.json"),
        r#"{"type":42}"#,
    )
    .unwrap();
    project.entity(
        "a.md",
        "REQ-duplicate",
        "requirement",
        "",
        "[input](../input.schema.json)",
    );
    project.entity(
        "b.md",
        "REQ-duplicate",
        "requirement",
        "",
        "[same input](../input.schema.json)",
    );
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&result).contains(&"duplicate_id"));
    assert!(codes(&result).contains(&"schema_meta"));
    assert_eq!(result["data"]["schemas"].as_array().unwrap().len(), 1);
    assert_eq!(result["data"]["edges"], 2);
}

#[cfg(unix)]
#[test]
fn contract_io_uses_native_paths_instead_of_normalized_or_lossy_displays() {
    use std::os::unix::ffi::OsStringExt;
    let project = Project::new();
    fs::write(
        project.directory.path().join("input\\test.schema.json"),
        r#"{"type":42}"#,
    )
    .unwrap();
    fs::create_dir(project.directory.path().join("input")).unwrap();
    fs::write(
        project.directory.path().join("input/test.schema.json"),
        r#"{"type":"string"}"#,
    )
    .unwrap();
    project.entity(
        "a.md",
        "CAP-a",
        "capability",
        "",
        "[input](../input%5Ctest.schema.json)",
    );
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1, "{result}");
    assert_eq!(
        result["data"]["schemas"][0]["source"]["path"],
        project
            .directory
            .path()
            .join("input\\test.schema.json")
            .to_str()
            .unwrap()
    );
    assert!(codes(&result).contains(&"schema_meta"));

    let directory = project
        .root()
        .join(std::ffi::OsString::from_vec(b"invalid-\xff".to_vec()));
    fs::create_dir(&directory).unwrap();
    fs::write(directory.join("native.schema.json"), r#"{"type":42}"#).unwrap();
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(result["data"]["schemas"].as_array().unwrap().len(), 2);
    assert!(!codes(&result).contains(&"schema_read"));

    fs::write(
        project.root().join(std::ffi::OsString::from_vec(
            b"native-\xff.schema.json".to_vec(),
        )),
        r#"{"type":42}"#,
    )
    .unwrap();
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(result["data"]["schemas"].as_array().unwrap().len(), 3);
    assert!(!codes(&result).contains(&"schema_read"));
}

#[cfg(unix)]
#[test]
fn non_utf8_roots_work_in_both_formats_for_existing_and_missing_directories() {
    use std::os::unix::ffi::OsStringExt;
    let directory = tempfile::tempdir().unwrap();
    let root = directory
        .path()
        .join(std::ffi::OsString::from_vec(b"root-\xff".to_vec()));
    fs::create_dir(&root).unwrap();
    for exists in [true, false] {
        if !exists {
            fs::remove_dir(&root).unwrap();
        }
        for json in [false, true] {
            let mut command = Command::new(env!("CARGO_BIN_EXE_intent"));
            command.arg("--root").arg(&root).arg("list");
            if json {
                command.arg("--json");
            }
            let output = command.output().unwrap();
            assert!(output.stderr.is_empty(), "{:?}", output);
            assert_eq!(output.status.code(), Some(if exists { 0 } else { 2 }));
            if json {
                let result: Value = serde_json::from_slice(&output.stdout).unwrap();
                assert_eq!(result["root"], root.to_string_lossy().as_ref());
                assert_eq!(result["ok"], exists);
            } else {
                let text = String::from_utf8(output.stdout).unwrap();
                assert!(text.contains(&format!("Root: {}\n", root.to_string_lossy())));
                assert!(text.contains(if exists {
                    "Partial: 0 entities"
                } else {
                    "Failed:"
                }));
            }
        }
    }
}

#[test]
fn escaped_exclamation_marks_do_not_hide_links_but_images_remain_ignored() {
    let project = Project::new();
    project.entity("a.md", "CAP-a", "capability", "", r"![image](ignored.md) \\![image](also-ignored.md) \![link](missing.md) \\\![link](also-missing.md)");
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1, "{result}");
    assert_eq!(result["data"]["edges"], 2);
    assert_eq!(
        codes(&result)
            .iter()
            .filter(|&&code| code == "broken_link")
            .count(),
        2
    );
}

#[test]
fn api_keyword_annotations_are_valid_json_schema() {
    let project = Project::new();
    project.file("annotation.schema.json", r#"{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"string","openapi":false,"swagger":{},"asyncapi":42}"#);
    project.file(
        "default.schema.json",
        r#"{"type":"string","openapi":"annotation","info":{}}"#,
    );
    assert_eq!(project.run(&["validate"]).0, 0);
}

#[test]
fn compound_schemas_use_resource_dialects_and_do_not_inspect_annotation_data() {
    let project = Project::new();
    let mut schema = serde_json::json!({
        "$schema":"https://json-schema.org/draft/2020-12/schema",
        "$defs": {
            "legacy": {
                "$id":"https://example.com/legacy",
                "$schema":"http://json-schema.org/draft-07/schema#",
                "items":[{"type":"string"}],
                "definitions": {"inherited": {"$id":"inherited", "items":[{"type":"number"}]}},
                "$defs": {"annotation": {"$schema":"https://example.invalid/annotation"}},
                "prefixItems": [{"$schema":"https://example.invalid/annotation"}]
            }
        },
        "default": {"$id":"data", "$schema":"https://example.invalid/default"},
        "examples": [{"$schema":"https://example.invalid/example"}]
    });
    project.file("compound.schema.json", &schema.to_string());
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 0, "{result}");
    let resources = result["data"]["schemas"][0]["resources"]
        .as_array()
        .unwrap();
    assert_eq!(resources.len(), 3);
    assert_eq!(resources[2]["dialect_source"], "inherited");
    assert_eq!(
        resources[2]["dialect"],
        "http://json-schema.org/draft-07/schema#"
    );

    schema["$defs"]["legacy"]["$schema"] = "https://example.invalid/custom".into();
    project.file("compound.schema.json", &schema.to_string());
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert_eq!(result["data"]["schemas"][0]["checked"], false);
    assert!(
        result["findings"]
            .as_array()
            .unwrap()
            .iter()
            .any(|finding| finding["code"] == "schema_dialect"
                && finding["location"]["field"] == "/$defs/legacy/$schema")
    );
}

#[test]
fn embedded_resource_errors_preserve_pointers_and_dialect_specific_keyword_shapes() {
    let project = Project::new();
    project.entity("a.md", "CAP-a", "capability", "", r#"```json-schema
{"properties":{"a/b~c":{"$id":"https://example.com/child","$schema":"http://json-schema.org/draft-07/schema#","items":[{"type":42}]}}}
```
"#);
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1, "{result}");
    assert!(
        result["findings"]
            .as_array()
            .unwrap()
            .iter()
            .any(|finding| finding["code"] == "schema_meta"
                && finding["location"]["field"]
                    .as_str()
                    .unwrap()
                    .starts_with("/properties/a~1b~0c/items"))
    );
    assert!(!result["data"]["schemas"][0]["valid"].as_bool().unwrap());
    project.file("malformed.schema.json", r#"{"items":[],"properties":{"bad":42},"allOf":[],"$defs":{"unknown":{"$id":"x","$schema":42}}}"#);
    let (status, result) = project.run(&["validate"]);
    assert_eq!(status, 1);
    assert!(codes(&result).contains(&"schema_dialect"));
    assert!(codes(&result).contains(&"schema_meta"));
}

#[test]
fn default_text_queries_show_scoped_rows_and_original_bodies_without_mutating_files() {
    let project = Project::sample();
    let body = "## Grant\r\n\nGrant \"Zoë\" membership.\nLiteral \\n and\ta tab.\n";
    project.entity(
        "capabilities/membership.md",
        "CAP-membership",
        "capability",
        "",
        body,
    );
    let before = tree(&project.root());
    let (status, text) = project.text(&["list", "--type", "requirement"]);
    assert_eq!(status, 0);
    assert!(text.contains("Scope: list type=requirement\n"));
    assert!(text.contains("Complete: 2 entities (6/6 entity files loaded)"));
    assert!(text.contains("Checked: metadata, typed relationships\n"));
    assert!(text.contains(
        "Unchecked: prose consistency, local links, entry page links, JSON Schema declarations, Mermaid syntax\n"
    ));
    assert!(text.contains("ID\tTYPE\tTITLE\tPATH\nREQ-admission\trequirement\tREQ-admission\trequirements/admission.md\n"));
    assert!(!text.contains("Entity: CAP-membership"));

    let (status, text) = project.text(&["get", "CAP-membership"]);
    assert_eq!(status, 0);
    assert!(text.contains(&format!("Body ({} bytes):\n{body}", body.len())));
    assert!(text.ends_with(body));
    let (_, text) = project.text(&["list", "--text", "Zoë", "--body"]);
    assert!(text.contains("Complete: 1 entity"));
    assert!(text.contains("Scope: list text=\"Zoë\""));
    assert!(text.ends_with(body));
    let (_, text) = project.text(&["list", "--text", "no-matching-term"]);
    assert!(text.contains("Complete: 0 entities"));
    assert!(text.contains("No matching entities."));
    let (status, text) = project.text(&["validate"]);
    assert_eq!(status, 0);
    assert!(text.contains("Valid: 6 entities"));
    assert!(!text.contains("error ["));
    assert_eq!(before, tree(&project.root()));
}

#[test]
fn text_edges_and_traversals_preserve_direction_resolution_fragments_and_boundaries() {
    let project = Project::sample();
    let before = tree(&project.root());
    let (status, text) = project.text(&["refs", "REQ-admission"]);
    assert_eq!(status, 0);
    assert!(text.contains("REQ-admission specifies CAP-membership [resolved] @ requirements/admission.md:5:1 (specifies)"));
    assert!(text.contains("REQ-admission reference CAP-membership#grant [resolved]"));
    assert!(text.contains(
        "destination=../capabilities/membership.md#grant path=capabilities/membership.md"
    ));
    let (_, text) = project.text(&["backlinks", "CAP-membership", "--relation", "specifies"]);
    assert!(text.contains("direction=in relations=specifies"));
    assert!(text.contains("REQ-consent specifies CAP-membership [resolved]"));
    assert!(!text.contains(" reference "));
    let (status, text) = project.text(&[
        "traverse",
        "CAP-membership",
        "--direction",
        "in",
        "--relation",
        "specifies",
        "--depth",
        "0",
    ]);
    assert_eq!(status, 0);
    assert!(text.contains("Partial: 1 entity, 0 edges"));
    assert!(text.contains("direction=in depth=0 relations=specifies"));
    assert!(
        text.contains("Depth limit reached; omitted reachability beyond frontier: CAP-membership")
    );
    assert!(text.contains("Boundary edges:\n"));
    assert!(!text.contains("Entity: REQ-consent"));
    let (_, text) = project.text(&[
        "traverse",
        "CAP-membership",
        "--direction",
        "in",
        "--relation",
        "specifies",
        "--depth",
        "1",
    ]);
    assert!(text.contains("Complete: 3 entities, 2 edges"));
    assert!(text.contains("Entity: REQ-consent"));
    assert!(!text.contains("Depth limit reached"));
    assert_eq!(before, tree(&project.root()));
}

#[test]
fn text_partial_results_and_lookup_failures_keep_diagnostics_and_ambiguity_visible() {
    let project = Project::sample();
    project.file("invalid.md", "Invalid front matter\n");
    let (status, text) = project.text(&["list"]);
    assert_eq!(status, 0);
    assert!(text.contains("Partial: 6 entities (6/7 entity files loaded)"));
    assert!(text.contains("error [front_matter] invalid.md:1:1"));
    assert!(text.contains("CAP-membership\tcapability"));
    project.entity("duplicate.md", "CAP-membership", "capability", "", "");
    let (status, text) = project.text(&["get", "CAP-membership"]);
    assert_eq!(status, 2);
    assert!(text.contains("Failed: operation could not execute"));
    assert!(text.contains("error [lookup]"));
    assert!(text.contains("Ambiguous ID"));
    assert!(text.contains("related: capabilities/membership.md, duplicate.md"));
    let (status, text) = project.text(&["refs", "REQ-admission"]);
    assert_eq!(status, 0);
    assert!(text.contains("CAP-membership [ambiguous]"));
    project.entity(
        "broken.md",
        "REQ-broken",
        "requirement",
        "",
        "[missing](missing.md)",
    );
    let (_, text) = project.text(&["refs", "REQ-broken"]);
    assert!(text.contains("REQ-broken reference file:"));
    assert!(text.contains("[missing]"));
    assert!(text.contains("destination=missing.md"));
    let (_, text) = project.text(&["refs", "CAP-workflow", "--relation", "assumes"]);
    assert!(text.contains("Edges: none"));
}

#[test]
fn text_reports_unavailable_and_empty_bodies_distinctly_and_escapes_metadata_controls() {
    let project = Project::new();
    project.entity("empty.md", "CAP-empty", "capability", "", "");
    let mut bytes =
        b"---\nid: CAP-unavailable\ntype: capability\ntitle: 'Unreadable'\n---\n".to_vec();
    bytes.push(0xff);
    fs::write(project.root().join("bad.md"), bytes).unwrap();
    project.file("controls.md", "---\nid: CAP-controls\ntype: capability\ntitle: \"Line\\nTab\\tEscape\\u001b\\\\Backslash\"\n---\n");
    let (_, text) = project.text(&["list", "--body"]);
    assert!(text.contains("Partial:"));
    assert!(text.contains("error [read_file] bad.md:6:1"));
    assert!(text.contains("Body: unavailable"));
    assert_eq!(text.matches("Body (0 bytes):").count(), 2);
    let (_, rows) = project.text(&["list"]);
    let control_row = rows
        .lines()
        .find(|line| line.starts_with("CAP-controls\t"))
        .unwrap();
    assert_eq!(control_row.split('\t').count(), 4);
    assert!(control_row.contains(r"Line\nTab\tEscape\u{1b}\\Backslash"));
    assert!(!rows.contains('\u{1b}'));
}

#[test]
fn text_validation_reports_schema_dialects_resources_locations_and_coverage() {
    let project = Project::new();
    project.file("valid.schema.json", r#"{"type":"string"}"#);
    project.entity("contract.md", "REQ-contract", "requirement", "", r#"```json-schema
{"properties":{"legacy":{"$id":"https://example.com/legacy","$schema":"http://json-schema.org/draft-07/schema#","items":[{"type":42}]}}}
```
"#);
    let (status, text) = project.text(&["validate"]);
    assert_eq!(status, 1);
    assert!(text.contains("Invalid: 1 entity, 0 edges, 2 schema sources"));
    assert!(
        text.contains(
            "Checked: metadata, typed relationships, local links, entry page links, JSON Schema declarations"
        )
    );
    assert!(text.contains("Unchecked: prose consistency, application $ref, payloads, OpenAPI"));
    assert!(text.contains("error [schema_meta] contract.md:7:1 (/properties/legacy/items"));
    assert!(text.contains("(entity: REQ-contract)"));
    assert!(text.contains("Schema: valid.schema.json:1:1 [valid] dialect=https://json-schema.org/draft/2020-12/schema (default)"));
    assert!(text.contains("resource /properties/legacy [invalid] dialect=http://json-schema.org/draft-07/schema# (declared)"));
    project.file(
        "unknown.schema.json",
        r#"{"$schema":"https://example.invalid/custom"}"#,
    );
    let (_, text) = project.text(&["validate"]);
    assert!(text.contains("error [schema_dialect] unknown.schema.json:1:1 (/$schema)"));
    assert!(text.contains("Schema: unknown.schema.json:1:1 [unchecked] dialect=? (declared)"));
}

#[test]
fn json_output_is_explicit_pretty_printable_and_preserves_failure_exit_codes() {
    let project = Project::sample();
    let (_, compact) = project.run(&["list"]);
    let (status, pretty) = project.text(&["list", "--json", "--pretty"]);
    assert_eq!(status, 0);
    assert!(pretty.contains("\n  \"command\": \"list\""));
    assert_eq!(serde_json::from_str::<Value>(&pretty).unwrap(), compact);
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .args(["list", "--pretty"])
        .output()
        .unwrap();
    assert_eq!(output.status.code(), Some(2));
    assert!(output.stdout.is_empty());
    assert!(String::from_utf8_lossy(&output.stderr).contains("--json"));
    for args in [
        vec!["get", "unknown"],
        vec!["--root", "missing-root", "list"],
    ] {
        let (json_status, response) = project.run(&args);
        let (text_status, text) = project.text(&args);
        assert_eq!(json_status, 2);
        assert_eq!(text_status, json_status);
        assert_eq!(response["ok"], false);
        assert!(text.contains("Failed: operation could not execute"));
        assert!(text.contains("error ["));
    }
}

#[test]
fn closing_stdout_early_is_graceful_in_both_output_formats() {
    use std::process::Stdio;
    let project = Project::new();
    project.entity(
        "large.md",
        "CAP-large",
        "capability",
        "",
        &"Body\n".repeat(100_000),
    );
    for json in [false, true] {
        let mut command = Command::new(env!("CARGO_BIN_EXE_intent"));
        command
            .current_dir(project.directory.path())
            .env_remove("INTENT_ROOT")
            .args(["get", "CAP-large"]);
        if json {
            command.arg("--json");
        }
        let mut child = command
            .stdout(Stdio::piped())
            .stderr(Stdio::piped())
            .spawn()
            .unwrap();
        drop(child.stdout.take());
        let output = child.wait_with_output().unwrap();
        assert!(output.status.success(), "{output:?}");
        assert!(output.stderr.is_empty());
    }
}

#[test]
fn list_is_the_only_listing_command_and_keeps_filtering_and_body_selection() {
    let project = Project::sample();
    let (_, result) = project.run(&[
        "list",
        "--type",
        "requirement",
        "--text",
        "acceptance",
        "--body",
    ]);
    assert_eq!(result["command"], "list");
    assert_eq!(result["data"]["entities"].as_array().unwrap().len(), 1);
    assert_eq!(result["data"]["entities"][0]["id"], "REQ-admission");
    assert!(
        result["data"]["entities"][0]["body"]
            .as_str()
            .unwrap()
            .contains("Acceptance")
    );
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .arg("query")
        .output()
        .unwrap();
    assert_eq!(output.status.code(), Some(2));
    assert!(output.stdout.is_empty());
    assert!(String::from_utf8_lossy(&output.stderr).contains("unrecognized subcommand"));
}

#[test]
fn server_help_and_format_errors_work_without_a_terminal_and_browse_is_removed() {
    let project = Project::sample();
    let before = tree(project.directory.path());
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .current_dir(project.directory.path())
        .arg("browse")
        .output()
        .unwrap();
    assert_eq!(output.status.code(), Some(2));
    assert!(output.stdout.is_empty());
    assert!(String::from_utf8_lossy(&output.stderr).contains("unrecognized subcommand"));
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .args(["serve", "--json"])
        .output()
        .unwrap();
    assert_eq!(output.status.code(), Some(2));
    assert!(output.stdout.is_empty());
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .args(["serve", "--help"])
        .output()
        .unwrap();
    assert!(output.status.success());
    assert!(String::from_utf8_lossy(&output.stdout).contains("web reader"));
    assert_eq!(before, tree(project.directory.path()));
}

#[test]
fn file_backlinks_match_resolved_paths_not_link_spellings_or_basenames() {
    let project = Project::sample();
    project.file("contracts/invitation.schema.json", r#"{"type":42}"#);
    project.file("other/invitation.schema.json", "true");
    project.entity(
        "public.md",
        "REQ-public",
        "requirement",
        "",
        "[request](contracts/invitation.schema.json) [other](other/invitation.schema.json)",
    );
    project.entity("requirements/shared.md", "REQ-shared", "requirement", "", "[request](../contracts/invit%61tion.schema.json?download=1) [again](../contracts/../contracts/invitation.schema.json)");
    fs::write(
        project.directory.path().join("outside.md"),
        "[request](specs/contracts/invitation.schema.json)",
    )
    .unwrap();
    let before = tree(project.directory.path());
    let path = "specs/contracts/invitation.schema.json";
    let (status, result) = project.run(&["backlinks", "--file", path]);
    assert_eq!(status, 0, "{result}");
    assert_eq!(result["complete"], true);
    assert_eq!(result["data"]["file"], "contracts/invitation.schema.json");
    assert_eq!(result["scope"]["file"], result["data"]["file"]);
    assert_eq!(
        result["scope"]["relations"],
        serde_json::json!(["reference"])
    );
    assert_eq!(result["coverage"]["json_schemas_checked"], false);
    let edges = result["data"]["edges"].as_array().unwrap();
    assert_eq!(edges.len(), 3);
    assert!(edges.iter().all(|edge| edge["relation"] == "reference"
        && edge["target_path"] == "contracts/invitation.schema.json"));
    let absolute = project.root().join("contracts/invitation.schema.json");
    let (_, same) = project.run(&["backlinks", "--file", absolute.to_str().unwrap()]);
    assert_eq!(result["data"], same["data"]);
    let (status, text) = project.text(&["backlinks", "--file", path]);
    assert_eq!(status, 0);
    assert!(text.contains(
        "Scope: backlinks file=contracts/invitation.schema.json direction=in relations=reference"
    ));
    assert!(text.contains("REQ-public reference file:contracts/invitation.schema.json [file]"));
    assert!(text.contains("@ public.md:6:1 destination=contracts/invitation.schema.json"));
    project.file("contracts/unused.schema.json", "false");
    let (_, empty) = project.run(&["backlinks", "--file", "specs/contracts/unused.schema.json"]);
    assert_eq!(empty["data"]["edges"], serde_json::json!([]));
    fs::remove_file(project.root().join("contracts/unused.schema.json")).unwrap();
    assert_eq!(before, tree(project.directory.path()));
}

#[test]
fn file_backlinks_keep_physical_matches_when_ids_or_fragments_are_invalid() {
    let project = Project::new();
    fs::write(project.directory.path().join("public.schema.json"), "true").unwrap();
    project.entity(
        "one.md",
        "REQ-duplicate",
        "requirement",
        "",
        "[public](../public.schema.json)",
    );
    project.entity(
        "two.md",
        "REQ-duplicate",
        "requirement",
        "",
        "[same](../public.schema.json)",
    );
    project.entity("target.md", "CAP-target", "capability", "", "# Known\n");
    project.entity("other.md", "CAP-target", "capability", "", "");
    project.entity(
        "source.md",
        "REQ-source",
        "requirement",
        "specifies: [CAP-target]\n",
        "[target](target.md)",
    );
    let (status, result) = project.run(&["backlinks", "--file", "public.schema.json"]);
    assert_eq!(status, 0);
    assert_eq!(result["ok"], true);
    assert_eq!(result["complete"], false);
    assert_eq!(result["data"]["edges"].as_array().unwrap().len(), 2);
    assert!(
        result["data"]["edges"]
            .as_array()
            .unwrap()
            .iter()
            .all(|edge| edge["resolution"] == "ambiguous")
    );
    let (_, result) = project.run(&["backlinks", "--file", "specs/target.md"]);
    assert_eq!(result["data"]["edges"].as_array().unwrap().len(), 1);
    assert_eq!(result["data"]["edges"][0]["resolution"], "ambiguous");
    fs::remove_file(project.root().join("other.md")).unwrap();
    project.entity(
        "source.md",
        "REQ-source",
        "requirement",
        "specifies: [CAP-target]\n",
        "[target](target.md#missing)",
    );
    let (_, result) = project.run(&["backlinks", "--file", "specs/target.md"]);
    assert_eq!(result["data"]["edges"].as_array().unwrap().len(), 1);
    assert_eq!(result["data"]["edges"][0]["resolution"], "invalid");
    assert!(codes(&result).contains(&"broken_fragment"));
    project.entity(
        "source.md",
        "REQ-source",
        "requirement",
        "specifies: [CAP-target]\n",
        "[target](target.md#%FF)",
    );
    let (_, result) = project.run(&["backlinks", "--file", "specs/target.md"]);
    assert_eq!(result["data"]["edges"].as_array().unwrap().len(), 1);
    assert_eq!(result["data"]["edges"][0]["target_path"], "target.md");
    assert!(codes(&result).contains(&"link_encoding"));
    project.entity(
        "source.md",
        "REQ-source",
        "requirement",
        "specifies: [CAP-target]\n",
        "[target](target.md)",
    );
    project.file("target.md", "Invalid metadata\n");
    let (_, result) = project.run(&["backlinks", "--file", "specs/target.md"]);
    assert_eq!(result["data"]["edges"].as_array().unwrap().len(), 1);
    assert!(codes(&result).contains(&"invalid_reference_target"));
}

#[test]
fn file_backlinks_require_one_existing_file_and_use_full_body_loading() {
    let project = Project::new();
    fs::write(project.directory.path().join("public.schema.json"), "true").unwrap();
    project.entity(
        "source.md",
        "REQ-source",
        "requirement",
        "",
        "[public](../public.schema.json)",
    );
    let mut body = b"---\nid: CAP-unreadable\ntype: capability\ntitle: Unreadable\n---\n".to_vec();
    body.push(0xff);
    fs::write(project.root().join("unreadable.md"), body).unwrap();
    let (status, result) = project.run(&["backlinks", "--file", "public.schema.json"]);
    assert_eq!(status, 0);
    assert_eq!(result["complete"], false);
    assert_eq!(result["data"]["edges"].as_array().unwrap().len(), 1);
    assert!(codes(&result).contains(&"read_file"));
    for path in ["missing.schema.json", "specs"] {
        let (status, result) = project.run(&["backlinks", "--file", path]);
        assert_eq!(status, 2);
        assert_eq!(result["ok"], false);
        let (status, text) = project.text(&["backlinks", "--file", path]);
        assert_eq!(status, 2);
        assert!(text.contains("Failed:"));
    }
    for args in [
        vec!["backlinks"],
        vec!["backlinks", "REQ-source", "--file", "public.schema.json"],
        vec![
            "backlinks",
            "--file",
            "public.schema.json",
            "--relation",
            "reference",
        ],
    ] {
        let output = Command::new(env!("CARGO_BIN_EXE_intent"))
            .args(args)
            .output()
            .unwrap();
        assert_eq!(output.status.code(), Some(2));
        assert!(output.stdout.is_empty());
    }
}

#[cfg(unix)]
#[test]
fn file_backlinks_use_native_paths_and_resolve_symbolic_aliases() {
    use std::os::unix::ffi::OsStringExt;
    use std::os::unix::fs::symlink;
    let project = Project::new();
    fs::create_dir(project.directory.path().join("input")).unwrap();
    fs::write(
        project.directory.path().join("input/data.schema.json"),
        "true",
    )
    .unwrap();
    fs::write(
        project.directory.path().join("input\\data.schema.json"),
        "true",
    )
    .unwrap();
    symlink(
        project.directory.path().join("input\\data.schema.json"),
        project.directory.path().join("alias.schema.json"),
    )
    .unwrap();
    project.entity("source.md", "REQ-source", "requirement", "", "[native](../input%5Cdata.schema.json) [alias](../alias.schema.json) [different](../input/data.schema.json)");
    let (status, result) = project.run(&["backlinks", "--file", "input\\data.schema.json"]);
    assert_eq!(status, 0);
    assert_eq!(result["data"]["edges"].as_array().unwrap().len(), 2);
    let (_, alias) = project.run(&["backlinks", "--file", "alias.schema.json"]);
    assert_eq!(result["data"], alias["data"]);
    let (_, other) = project.run(&["backlinks", "--file", "input/data.schema.json"]);
    assert_eq!(other["data"]["edges"].as_array().unwrap().len(), 1);

    let opaque = project.directory.path().join(std::ffi::OsString::from_vec(
        b"opaque-\xff.schema.json".to_vec(),
    ));
    fs::write(&opaque, "true").unwrap();
    symlink(
        &opaque,
        project.directory.path().join("opaque-alias.schema.json"),
    )
    .unwrap();
    project.entity(
        "opaque.md",
        "REQ-opaque",
        "requirement",
        "",
        "[input](../opaque-alias.schema.json)",
    );
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .current_dir(project.directory.path())
        .env_remove("INTENT_ROOT")
        .args(["backlinks", "--json", "--file"])
        .arg(&opaque)
        .output()
        .unwrap();
    assert!(output.status.success(), "{output:?}");
    assert!(output.stderr.is_empty());
    let result: Value = serde_json::from_slice(&output.stdout).unwrap();
    assert_eq!(result["data"]["edges"].as_array().unwrap().len(), 1);
    assert_eq!(result["data"]["edges"][0]["source"], "REQ-opaque");
}
