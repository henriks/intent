---
id: int-yt4t
status: closed
deps: []
links: []
created: 2026-11-06T21:29:28Z
type: feature
priority: 2
assignee: Henrik Saksela
---
# Add Concepts and distinguish newcomer understanding from reconstruction

Add concept entities referenced through Markdown, canonical domain-definition homes, and entry-page context connecting them. Update skills with capability narratives and distinct source-fidelity, newcomer first-use, and full-corpus reconstruction reviews. Support Concept queries, validation, and reader navigation without new typed relations.


## Notes

**2026-11-06T21:41:32Z**

Implemented Concept metadata, list/get/reference traversal and validation through existing read-only graph operations; reader shows Concepts first with searchable definitions. Added canonical Concept homes and explanatory entry/capability guidance, with distinct source fidelity/relevance, newcomer first-use, and full-corpus reconstruction reviews. Updated own specs and synchronized both installed skills after checking for independent edits. Validation: 61 Rust tests, 11 Playwright tests, cargo fmt --check, clippy -D warnings, release build, both skill validators, and own specs (17 entities/48 edges/1 Mermaid diagram) passed.
