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
        project
    }

    fn root(&self) -> std::path::PathBuf {
        self.directory.path().join(".intent")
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
    let (_, query) = project.run(&["query", "--type", "requirement"]);
    assert_eq!(query["data"]["entities"].as_array().unwrap().len(), 2);
    assert!(query["data"]["entities"][0].get("body").is_none());
    assert_eq!(query["coverage"]["markdown_references_checked"], false);
    let (_, search) = project.run(&["query", "--text", "ACCEPTANCE membership", "--body"]);
    assert_eq!(search["data"]["entities"].as_array().unwrap().len(), 1);
    assert_eq!(search["data"]["entities"][0]["id"], "REQ-admission");
    let (_, get) = project.run(&["get", "CAP-membership"]);
    assert_eq!(
        get["data"]["entity"]["body"],
        "## Grant\nGrant membership.\n"
    );
    let (_, ontology) = project.run(&["ontology"]);
    assert_eq!(
        ontology["data"]["relationships"].as_array().unwrap().len(),
        4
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
    assert_eq!(project.run(&["query"]).0, 0);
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
fn ontology_does_not_require_a_repository_and_missing_roots_return_json_errors() {
    let project = Project::new();
    fs::remove_dir(project.root()).unwrap();
    assert_eq!(project.run(&["ontology"]).0, 0);
    let (status, response) = project.run(&["query"]);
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
    let nested = project.directory.path().join("src/nested");
    fs::create_dir_all(&nested).unwrap();
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .current_dir(&nested)
        .env_remove("INTENT_ROOT")
        .arg("query")
        .output()
        .unwrap();
    assert!(output.status.success());
    let output = Command::new(env!("CARGO_BIN_EXE_intent"))
        .current_dir(&nested)
        .env("INTENT_ROOT", "nonexistent")
        .arg("--root")
        .arg(project.root())
        .arg("validate")
        .output()
        .unwrap();
    assert!(
        output.status.success(),
        "{}",
        String::from_utf8_lossy(&output.stdout)
    );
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
