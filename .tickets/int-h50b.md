---
id: int-h50b
status: closed
deps: []
links: []
created: 2026-11-04T20:06:09Z
type: feature
priority: 2
assignee: Henrik Saksela
---
# Use concise agent-facing text with opt-in JSON responses

Make command-specific plain text the default output; preserve the v2 JSON response behind --json. Keep scope, coverage, partial data, ambiguity, schema diagnostics, and traversal boundaries visible. Update specs, docs, skills, and integration coverage.

## Acceptance Criteria

Text output supports every command and failure; --json preserves structured semantics; bodies are unescaped; required checks and meaningful integration tests pass.


## Notes

**2026-11-04T20:13:43Z**

Implemented command-specific text defaults with opt-in --json and --json --pretty. Kept one shared operation result and JSON envelope. Text retains root/scope, completion and coverage, findings, ambiguity, edge resolution, depth-limit boundaries, schema dialect/resource outcomes, and raw byte-counted bodies. Updated intent, README, CLI skill guide, and installed guide. Added seven integration tests and extended native-path coverage: 38 tests pass, cargo fmt --check and strict clippy pass, release build succeeds.
