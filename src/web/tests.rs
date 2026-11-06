use super::*;
use axum::{body::to_bytes, http::Request};
use percent_encoding::{NON_ALPHANUMERIC, utf8_percent_encode};
use std::{collections::BTreeSet, fs};
use tempfile::TempDir;
use tower::ServiceExt;

fn write(root: &Path, path: &str, text: &str) {
    let path = root.join(path);
    fs::create_dir_all(path.parent().unwrap()).unwrap();
    fs::write(path, text).unwrap();
}
fn entity(root: &Path, path: &str, id: &str, kind: &str, fields: &str, body: &str) {
    write(
        root,
        path,
        &format!("---\nid: {id}\ntype: {kind}\ntitle: {id}\n{fields}---\n{body}"),
    );
}
fn fixture() -> (TempDir, Shared) {
    let directory = tempfile::tempdir().unwrap();
    let root = directory.path().join("specs");
    write(&root, "README.md", "# Example application\n");
    entity(
        &root,
        "capabilities/root.md",
        "CAP-root",
        "capability",
        "",
        "[Child](child.md#grant)\n",
    );
    entity(
        &root,
        "capabilities/child.md",
        "CAP-child",
        "capability",
        "part_of: [CAP-root]\n",
        "## Grant\nChild body\n",
    );
    entity(
        &root,
        "requirements/rule.md",
        "REQ-rule",
        "requirement",
        "specifies: [CAP-child]\nassumes: [ASM-env]\n",
        "[Contract](../contracts/request.schema.json)\n",
    );
    entity(
        &root,
        "requirements/detail.md",
        "REQ-detail",
        "requirement",
        "refines: [REQ-rule]\n",
        "Detailed consent\n",
    );
    entity(&root, "assumptions/env.md", "ASM-env", "assumption", "", "");
    write(&root, "contracts/request.schema.json", "{\"type\":42}");
    let snapshot = Snapshot::load(root.canonicalize().unwrap(), 1).unwrap();
    (directory, Arc::new(Reader::new(snapshot)))
}
fn runtime<F: std::future::Future>(future: F) -> F::Output {
    tokio::runtime::Builder::new_current_thread()
        .enable_all()
        .build()
        .unwrap()
        .block_on(future)
}
async fn request(state: Shared, uri: &str) -> (StatusCode, Value) {
    let response = router(state)
        .oneshot(Request::builder().uri(uri).body(Body::empty()).unwrap())
        .await
        .unwrap();
    let status = response.status();
    let body = to_bytes(response.into_body(), 8 * 1024 * 1024)
        .await
        .unwrap();
    (status, serde_json::from_slice(&body).unwrap())
}
fn encoded(text: &str) -> String {
    utf8_percent_encode(text, NON_ALPHANUMERIC).to_string()
}

#[test]
fn graph_roots_relationships_and_full_text_search_are_available_without_schema_validation() {
    runtime(async {
        let (_directory, state) = fixture();
        let (status, graph) = request(state.clone(), "/api/graph").await;
        assert_eq!(status, StatusCode::OK);
        assert_eq!(graph["entities"].as_array().unwrap().len(), 5);
        assert_eq!(
            graph["sections"]
                .as_array()
                .unwrap()
                .iter()
                .map(|section| section["roots"].as_array().unwrap().len())
                .collect::<Vec<_>>(),
            [0, 1, 1, 1, 0]
        );
        assert_eq!(graph["complete"], true);
        assert_eq!(graph["coverage"]["json_schemas_checked"], false);
        assert_eq!(graph["files"].as_array().unwrap().len(), 2);
        let child = graph["entities"]
            .as_array()
            .unwrap()
            .iter()
            .find(|entity| entity["id"] == "CAP-child")
            .unwrap();
        let key = child["key"].as_str().unwrap();
        let (_, document) = request(
            state.clone(),
            &format!("/api/document?key={}", encoded(key)),
        )
        .await;
        assert_eq!(document["body"], "## Grant\nChild body\n");
        let (_, search) = request(state.clone(), "/api/search?q=detailed%20consent").await;
        assert_eq!(search["keys"].as_array().unwrap().len(), 1);
        let parent = graph["entities"]
            .as_array()
            .unwrap()
            .iter()
            .find(|entity| entity["id"] == "CAP-root")
            .unwrap();
        let (_, link) = request(
            state.clone(),
            &format!(
                "/api/link?source={}&destination=child.md%23grant",
                encoded(parent["key"].as_str().unwrap())
            ),
        )
        .await;
        assert_eq!(link["key"], child["key"]);
        assert_eq!(link["fragment"], "grant");
        let contract = graph["files"]
            .as_array()
            .unwrap()
            .iter()
            .find(|file| file["schema"] == true)
            .unwrap()["key"]
            .as_str()
            .unwrap();
        let (_, document) =
            request(state, &format!("/api/document?key={}", encoded(contract))).await;
        assert_eq!(document["language"], "json");
        assert_eq!(document["body"], "{\"type\":42}");
    });
}

#[test]
fn entry_page_is_a_snapshot_file_with_references_and_explicit_unreadable_or_missing_states() {
    let (directory, _) = fixture();
    let root = directory.path().join("specs");
    let body = "# Introduction\n[Act](capabilities/child.md#grant)\n";
    write(&root, "README.md", body);
    let snapshot = Snapshot::load(root.clone(), 1).unwrap();
    let graph = snapshot.graph();
    let key = graph["entry_point"].as_str().unwrap();
    assert_eq!(graph["entities"].as_array().unwrap().len(), 5);
    assert_eq!(snapshot.repository.entry_references.len(), 1);
    assert_eq!(snapshot.document(key).unwrap()["entry_point"], true);
    assert_eq!(snapshot.document(key).unwrap()["body"], body);
    write(&root, "README.md", "# New introduction\n");
    assert_eq!(snapshot.document(key).unwrap()["body"], body);
    let updated = Snapshot::load(root.clone(), 2).unwrap();
    assert_eq!(
        updated.document(key).unwrap()["body"],
        "# New introduction\n"
    );

    fs::write(root.join("README.md"), b"\xff").unwrap();
    let unreadable = Snapshot::load(root.clone(), 3).unwrap();
    assert_eq!(unreadable.graph()["entry_point"], key);
    assert_eq!(unreadable.document(key).unwrap()["body"], Value::Null);
    assert_eq!(unreadable.graph()["complete"], false);
    fs::remove_file(root.join("README.md")).unwrap();
    let missing = Snapshot::load(root, 4).unwrap();
    assert_eq!(missing.graph()["entry_point"], Value::Null);
    assert_eq!(missing.graph()["entities"].as_array().unwrap().len(), 5);
    assert!(
        missing.graph()["findings"]
            .as_array()
            .unwrap()
            .iter()
            .any(|finding| finding["code"] == "entry_point")
    );
}

#[test]
fn unknown_files_and_path_escapes_are_rejected_and_mutating_methods_are_unavailable() {
    runtime(async {
        let (directory, state) = fixture();
        write(directory.path(), "secret.json", "private");
        let key = state.snapshot.read().unwrap().keys[0].clone();
        let before =
            fs::read(directory.path().join("specs/contracts/request.schema.json")).unwrap();
        let (status, _) = request(state.clone(), "/api/document?key=../../secret.json").await;
        assert_eq!(status, StatusCode::NOT_FOUND);
        let (status, _) = request(
            state.clone(),
            &format!(
                "/api/link?source={}&destination=../../secret.json",
                encoded(&key)
            ),
        )
        .await;
        assert_eq!(status, StatusCode::NOT_FOUND);
        for method in ["POST", "PUT", "DELETE"] {
            let response = router(state.clone())
                .oneshot(
                    Request::builder()
                        .method(method)
                        .uri("/api/graph")
                        .body(Body::from("mutation"))
                        .unwrap(),
                )
                .await
                .unwrap();
            assert_eq!(response.status(), StatusCode::METHOD_NOT_ALLOWED);
        }
        let response = router(state.clone())
            .oneshot(
                Request::builder()
                    .uri("/")
                    .header("host", "attacker.example")
                    .body(Body::empty())
                    .unwrap(),
            )
            .await
            .unwrap();
        assert_eq!(response.status(), StatusCode::FORBIDDEN);
        let response = router(state)
            .oneshot(
                Request::builder()
                    .uri("/")
                    .header("host", "127.0.0.1:7331")
                    .body(Body::empty())
                    .unwrap(),
            )
            .await
            .unwrap();
        assert_eq!(response.status(), StatusCode::OK);
        assert!(
            response
                .headers()
                .get(header::CONTENT_SECURITY_POLICY)
                .is_some()
        );
        assert_eq!(
            before,
            fs::read(directory.path().join("specs/contracts/request.schema.json")).unwrap()
        );
    });
}

#[test]
fn explicit_external_contracts_are_readable_but_changed_symbolic_targets_are_not() {
    runtime(async {
        let directory = tempfile::tempdir().unwrap();
        let root = directory.path().join("specs");
        write(&root, "README.md", "# Example application\n");
        write(directory.path(), "public.schema.json", "true");
        entity(
            &root,
            "rule.md",
            "REQ-rule",
            "requirement",
            "",
            "[Contract](../public.schema.json)",
        );
        let snapshot = Snapshot::load(root.canonicalize().unwrap(), 1).unwrap();
        assert_eq!(snapshot.files.len(), 2);
        let file = snapshot
            .files
            .iter()
            .find(|(_, path)| store::is_schema_file(path))
            .unwrap()
            .0
            .clone();
        let state = Arc::new(Reader::new(snapshot));
        let (status, result) = request(
            state.clone(),
            &format!("/api/document?key={}", encoded(&file)),
        )
        .await;
        assert_eq!(status, StatusCode::OK);
        assert_eq!(result["body"], "true");
        #[cfg(unix)]
        {
            fs::remove_file(directory.path().join("public.schema.json")).unwrap();
            write(directory.path(), "secret.json", "private");
            std::os::unix::fs::symlink(
                directory.path().join("secret.json"),
                directory.path().join("public.schema.json"),
            )
            .unwrap();
            let (status, _) =
                request(state, &format!("/api/document?key={}", encoded(&file))).await;
            assert_eq!(status, StatusCode::NOT_FOUND);
        }
    });
}

#[test]
fn refresh_updates_content_and_preserves_the_previous_snapshot_on_root_failure() {
    runtime(async {
        let (directory, state) = fixture();
        let root = directory.path().join("specs");
        write(&root, "README.md", "# Example application\n");
        entity(&root, "new.md", "CAP-new", "capability", "", "New body\n");
        let (status, graph) = request(state.clone(), "/api/graph?refresh=true").await;
        assert_eq!(status, StatusCode::OK);
        assert_eq!(graph["revision"], 2);
        assert_eq!(graph["entities"].as_array().unwrap().len(), 6);
        let first = tokio::spawn(request(state.clone(), "/api/graph?refresh=true"));
        let second = tokio::spawn(request(state.clone(), "/api/graph?refresh=true"));
        let revisions = [first.await.unwrap(), second.await.unwrap()].map(|(status, graph)| {
            assert_eq!(status, StatusCode::OK);
            graph["revision"].as_u64().unwrap()
        });
        assert_eq!(BTreeSet::from(revisions), BTreeSet::from([3, 4]));
        let moved = directory.path().join("moved");
        fs::rename(&root, &moved).unwrap();
        let (status, error) = request(state.clone(), "/api/graph?refresh=true").await;
        assert_eq!(status, StatusCode::SERVICE_UNAVAILABLE);
        assert!(
            error["error"]
                .as_str()
                .unwrap()
                .contains("previous snapshot")
        );
        let (_, graph) = request(state, "/api/graph").await;
        assert_eq!(graph["entities"].as_array().unwrap().len(), 6);
        fs::rename(moved, root).unwrap();
    });
}

#[test]
fn cycles_duplicates_and_unavailable_bodies_remain_visible_in_the_web_graph() {
    let directory = tempfile::tempdir().unwrap();
    let root = directory.path();
    write(root, "README.md", "# Example application\n");
    entity(
        root,
        "a.md",
        "CAP-a",
        "capability",
        "part_of: [CAP-b]\n",
        "",
    );
    entity(
        root,
        "b.md",
        "CAP-b",
        "capability",
        "part_of: [CAP-a]\n",
        "",
    );
    entity(root, "r1.md", "REQ-duplicate", "requirement", "", "");
    entity(root, "r2.md", "REQ-duplicate", "requirement", "", "");
    write(root, "broken.md", "No metadata");
    fs::write(
        root.join("body.md"),
        b"---\nid: CAP-body\ntype: capability\ntitle: Body\n---\n\xff",
    )
    .unwrap();
    let snapshot = Snapshot::load(root.into(), 1).unwrap();
    let graph = snapshot.graph();
    assert_eq!(graph["entities"].as_array().unwrap().len(), 5);
    assert_eq!(graph["sections"][1]["roots"].as_array().unwrap().len(), 3);
    assert_eq!(graph["sections"][2]["roots"].as_array().unwrap().len(), 2);
    assert_eq!(graph["complete"], false);
    assert!(
        graph["findings"]
            .as_array()
            .unwrap()
            .iter()
            .any(|finding| finding["code"] == "cycle")
    );
    let body_key = graph["entities"]
        .as_array()
        .unwrap()
        .iter()
        .find(|entity| entity["id"] == "CAP-body")
        .unwrap()["key"]
        .as_str()
        .unwrap();
    assert_eq!(snapshot.document(body_key).unwrap()["body"], Value::Null);
    let keys: BTreeSet<_> = graph["entities"]
        .as_array()
        .unwrap()
        .iter()
        .map(|entity| entity["key"].as_str().unwrap())
        .collect();
    assert_eq!(keys.len(), 5);
}
