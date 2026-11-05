use super::{
    app::{App, Focus, sanitize},
    tree::{Target, Tree},
};
use crate::{graph::Repository, store::LoadMode};
use crossterm::event::{KeyCode, KeyEvent, KeyModifiers};
use ratatui::{Terminal, backend::TestBackend};
use std::fs;

fn entity(root: &std::path::Path, file: &str, id: &str, kind: &str, fields: &str, body: &str) {
    fs::write(
        root.join(file),
        format!("---\nid: {id}\ntype: {kind}\ntitle: {id}\n{fields}---\n{body}"),
    )
    .unwrap();
}
fn app(root: &std::path::Path) -> App {
    App::new(Repository::load(root.into(), LoadMode::Full), false)
}
fn key(app: &mut App, code: KeyCode) {
    assert!(!app.key(KeyEvent::new(code, KeyModifiers::NONE)));
}
fn select(app: &mut App, id: &str) {
    let index = app.rows.iter().position(|row| matches!(row.target, Target::Entity(index) if app.repository.documents[index].metadata.id == id)).unwrap();
    app.state.select(Some(index));
}
fn screen(app: &mut App, width: u16, height: u16) -> String {
    let mut terminal = Terminal::new(TestBackend::new(width, height)).unwrap();
    terminal.draw(|frame| app.draw(frame)).unwrap();
    let buffer = terminal.backend().buffer();
    (0..height)
        .map(|y| {
            (0..width)
                .map(|x| buffer[(x, y)].symbol())
                .collect::<String>()
        })
        .collect::<Vec<_>>()
        .join("\n")
}

#[test]
fn roots_are_grouped_by_type_and_shared_children_appear_under_each_parent() {
    let directory = tempfile::tempdir().unwrap();
    let root = directory.path();
    entity(root, "a.md", "CAP-a", "capability", "", "# Alpha\n");
    entity(root, "b.md", "CAP-b", "capability", "", "");
    entity(
        root,
        "shared.md",
        "CAP-shared",
        "capability",
        "part_of: [CAP-a, CAP-b]\n",
        "",
    );
    entity(
        root,
        "r.md",
        "REQ-root",
        "requirement",
        "specifies: [CAP-a]\n",
        "",
    );
    entity(
        root,
        "child.md",
        "REQ-child",
        "requirement",
        "refines: [REQ-root]\n",
        "",
    );
    entity(root, "env.md", "ASM-env", "assumption", "", "");
    let mut app = app(root);
    assert_eq!(app.rows.iter().filter(|row| row.depth == 1).count(), 4);
    assert_eq!(
        app.rows
            .iter()
            .filter(|row| matches!(row.target, Target::Section(_)))
            .count(),
        3
    );
    select(&mut app, "CAP-a");
    key(&mut app, KeyCode::Right);
    select(&mut app, "CAP-b");
    key(&mut app, KeyCode::Right);
    assert_eq!(app.rows.iter().filter(|row| matches!(row.target, Target::Entity(index) if app.repository.documents[index].metadata.id == "CAP-shared")).count(), 2);
    let text = screen(&mut app, 150, 35);
    assert!(text.contains("Capabilities (2)"));
    assert!(text.contains("Requirements (1)"));
    assert!(text.contains("Assumptions (1)"));
    assert!(text.contains("← part_of"));
}

#[test]
fn valid_reference_cycles_become_terminal_backreferences_without_hiding_occurrences() {
    let directory = tempfile::tempdir().unwrap();
    entity(
        directory.path(),
        "a.md",
        "CAP-a",
        "capability",
        "",
        "[B](b.md)\n",
    );
    entity(
        directory.path(),
        "b.md",
        "CAP-b",
        "capability",
        "",
        "[A](a.md)\n",
    );
    let mut app = app(directory.path());
    assert_eq!(app.repository.errors(), 0);
    select(&mut app, "CAP-a");
    key(&mut app, KeyCode::Right);
    let child = app
        .rows
        .iter()
        .position(|row| row.depth == 2 && matches!(row.target, Target::Entity(_)))
        .unwrap();
    app.state.select(Some(child));
    key(&mut app, KeyCode::Right);
    assert!(app.rows.iter().any(|row| row.backreference));
    let reference = app.rows.iter().position(|row| row.backreference).unwrap();
    app.state.select(Some(reference));
    let before = app.rows.len();
    key(&mut app, KeyCode::Right);
    assert_eq!(before, app.rows.len());
    assert!(
        app.preview_markdown(app.selected().map(|row| row.target))
            .contains("CAP-a")
    );
}

#[test]
fn invalid_hierarchies_duplicate_ids_and_missing_targets_remain_readable() {
    let directory = tempfile::tempdir().unwrap();
    let root = directory.path();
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
    entity(
        root,
        "lost.md",
        "CAP-lost",
        "capability",
        "part_of: [missing]\n",
        "",
    );
    entity(root, "one.md", "REQ-duplicate", "requirement", "", "");
    entity(root, "two.md", "REQ-duplicate", "requirement", "", "");
    let mut app = app(root);
    assert_eq!(app.rows.iter().filter(|row| row.depth == 1).count(), 5);
    select(&mut app, "CAP-lost");
    key(&mut app, KeyCode::Right);
    assert!(
        app.rows
            .iter()
            .any(|row| matches!(row.target, Target::Terminal(_)))
    );
    let text = screen(&mut app, 130, 35);
    assert!(text.contains("Partial"));
    key(&mut app, KeyCode::Char('!'));
    let text = screen(&mut app, 130, 50);
    assert!(text.contains("Structural findings"));
    assert!(text.contains("cycle"));
}

#[test]
fn collapse_selects_the_actual_occurrence_parent_and_reload_preserves_usable_state() {
    let directory = tempfile::tempdir().unwrap();
    let root = directory.path();
    entity(root, "a.md", "CAP-a", "capability", "", "Old body\n");
    entity(
        root,
        "child.md",
        "CAP-child",
        "capability",
        "part_of: [CAP-a]\n",
        "",
    );
    let mut app = app(root);
    select(&mut app, "CAP-a");
    key(&mut app, KeyCode::Right);
    select(&mut app, "CAP-child");
    key(&mut app, KeyCode::Left);
    assert!(
        matches!(app.selected().unwrap().target, Target::Entity(index) if app.repository.documents[index].metadata.id == "CAP-a")
    );
    entity(root, "a.md", "CAP-a", "capability", "", "New body\n");
    app.reload();
    assert!(
        app.preview_markdown(app.selected().map(|row| row.target))
            .contains("New body")
    );
    let moved = root.with_extension("moved");
    fs::rename(root, &moved).unwrap();
    app.reload();
    assert!(app.error.as_deref().unwrap().contains("Reload failed"));
    assert_eq!(app.repository.documents.len(), 2);
    fs::rename(moved, root).unwrap();
}

#[test]
fn markdown_rendering_scroll_and_resize_handle_tables_code_and_terminal_controls() {
    let directory = tempfile::tempdir().unwrap();
    let body = format!(
        "## Heading\n\n- List item\n\n| Name | Value |\n| --- | --- |\n| One | Two |\n\n```rust\nlet answer = 42;\n```\n\n```mermaid\nsequenceDiagram\n A->>B: Message\n```\n\n{}\n",
        "A long wrapped paragraph with Unicode λ and text. ".repeat(120)
    );
    entity(directory.path(), "a.md", "CAP-a", "capability", "", &body);
    let mut app = app(directory.path());
    let wide = screen(&mut app, 140, 32);
    assert!(wide.contains("Heading"));
    assert!(wide.contains("List item"));
    assert!(wide.contains("One"));
    assert!(wide.contains("answer"));
    assert!(app.max_scroll > 0);
    key(&mut app, KeyCode::Tab);
    assert_eq!(app.focus, Focus::Preview);
    key(&mut app, KeyCode::End);
    assert_eq!(app.scroll, app.max_scroll);
    screen(&mut app, 70, 18);
    assert!(app.scroll <= app.max_scroll);
    key(&mut app, KeyCode::Home);
    assert_eq!(app.scroll, 0);
    screen(&mut app, 140, 32);
    assert!(screen(&mut app, 40, 8).contains("Window too small"));
    assert_eq!(sanitize("bad\u{1b}[2J\u{7}\n\ttext"), "bad[2J\n\ttext");
}

#[test]
fn empty_sections_and_unavailable_bodies_are_explicit() {
    let directory = tempfile::tempdir().unwrap();
    let mut app = app(directory.path());
    let text = screen(&mut app, 120, 24);
    for name in ["Capabilities (0)", "Requirements (0)", "Assumptions (0)"] {
        assert!(text.contains(name));
    }
    fs::write(
        directory.path().join("bad.md"),
        b"---\nid: CAP-bad\ntype: capability\ntitle: Bad\n---\n\xff",
    )
    .unwrap();
    app.reload();
    select(&mut app, "CAP-bad");
    assert!(
        app.preview_markdown(app.selected().map(|row| row.target))
            .contains("Body unavailable")
    );
    assert_eq!(Tree::new(&app.repository).roots[0].len(), 1);
}
