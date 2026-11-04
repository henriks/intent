---
id: int-6z6g
status: closed
deps: []
links: []
created: 2026-11-04T20:01:28Z
type: task
priority: 2
assignee: Henrik Saksela
---
# Remove ontology CLI discovery command

Remove the redundant ontology command and update CLI examples, compatibility guidance, and tests. Assess a concise agent-oriented output format without changing it prematurely.

## Acceptance Criteria

Ontology command and dead descriptor code removed; current docs and skills use help/version for discovery; required checks pass; concrete output format recommendation provided.


## Notes

**2026-11-04T20:04:10Z**

Removed ontology command and its unused model descriptor. Updated README, v2 responsibilities, repository and installed skill guidance to use help/version for discovery. Regression verifies help/version without a repository and rejects the removed command. 31 tests, fmt, clippy, release build, skill validation, and repository self-validation passed. Output-format assessment: recommend concise command-specific text by default with opt-in JSON, preserving explicit partial-result, ambiguity, coverage, and traversal-limit reporting; larger output format changes remain a design proposal for discussion.
