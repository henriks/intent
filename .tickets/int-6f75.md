---
id: int-6f75
status: closed
deps: []
links: []
created: 2026-11-04T19:34:51Z
type: bug
priority: 2
assignee: Henrik Saksela
---
# Fix seven review findings and independently rereview

Correct contract source paths and resource dialect handling, preserve partial metadata, make root JSON safe, distinguish API documents, and scan escaped image markers.

## Acceptance Criteria

Regression coverage for all seven findings, required Rust checks pass, and three independent reviews completed.


## Notes

**2026-11-04T19:42:46Z**

Fixed all seven reported findings. Added eight integration tests covering native and non-UTF-8 paths, body-read ambiguity, mixed and unknown embedded dialects, API annotations, escaped image markers, and contract checks from duplicate sources. Three independent read-only rereviews found no actionable issues. cargo test --locked (31 tests), cargo fmt --check, cargo clippy --locked --all-targets -- -D warnings, release build, and repository self-validation all passed.
