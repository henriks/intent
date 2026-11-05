---
id: int-qwu2
status: closed
deps: []
links: []
created: 2026-11-04T21:43:07Z
type: feature
priority: 2
assignee: Henrik Saksela
---
# Add read-only graph tree and Markdown reader

Build an interactive reader inspired by ../ticket tree navigation and Markdown preview. Start from hierarchy roots, expand labeled graph relationships, preserve shared nodes and partial diagnostics, and guard repeated traversal paths. Keep file authoring external.

## Acceptance Criteria

Root view and graph expansion are usable; Markdown preview and scrolling work; no entities disappear on invalid/cyclic/shared graphs; real terminal verified; required Rust checks pass.


## Notes

**2026-11-04T21:56:23Z**

Implemented intent browse: type-section hierarchy roots, collapsed entity entry points, labeled incoming/outgoing graph expansion, shared occurrences with branch-local backreferences, terminal unresolved/file edges, and promotion of invalid hierarchy members. Added a cached Markdown preview with tables/code highlighting, width-aware scroll bounds, navigation, light theme, findings view, manual reload and snapshot preservation on root-read failure. Adapted ticket-browser navigation/preview techniques and retained its MIT notice. Updated intent, README/v2, AGENTS scope and installed CLI skill guide. All 50 tests, cargo fmt --check, strict clippy, release build, skill validation and own-spec validation pass. Real tmux captures exercised expansion, child selection, focus, scrolling and quit; stty before/after is identical and quit status is zero.
