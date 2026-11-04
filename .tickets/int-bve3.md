---
id: int-bve3
status: closed
deps: []
links: []
created: 2026-11-04T17:11:43Z
type: task
priority: 2
assignee: Henrik Saksela
---
# Author Intent v2 and interactive reconstruction skills

Create a reusable Intent v2 specification skill and a dependent workflow for discovering an existing application with an interactive interview and specifying its behavior independently of implementation.

## Acceptance Criteria

Two portable skill bundles with the v2 schema, writing guidelines, optional CLI use, an evidence-led interactive reconstruction workflow, and explicit completeness criteria; validate their metadata and references.


## Notes

**2026-11-04T17:22:39Z**

Created versioned intent-specs and intent-from-code skill bundles and installed matching copies in ~/.codex/skills. The general skill includes the v2 authoring rules and optional CLI use; the specialized skill loads it and defines an evidence-led interactive reconstruction workflow, coverage review, and reconstruction-sufficiency criteria. Both pass the official skill validator; linked references, UI metadata, and example graphs validate. Independent RSVP trial produced structurally valid drafts and surfaced a docs/code conflict as an interview question instead of inventing a policy. Formatting and Clippy checks pass; no Rust source changed.
