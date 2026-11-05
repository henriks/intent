---
id: int-gyo5
status: closed
deps: []
links: []
created: 2026-11-05T06:41:37Z
type: task
priority: 2
assignee: Henrik Saksela
---
# Default authored specifications to shallow type folders

Replace flat-root authoring defaults with specs/capabilities, requirements, assumptions and contracts. Update both skills, README/v2 and worked examples, preserving authoritative front matter and graph semantics.

## Acceptance Criteria

New artifact placement is explicit in both skills; example links validate under the type-folder layout; installed skills synchronized.


## Notes

**2026-11-05T06:42:45Z**

Updated both skill entrypoints and shared authoring guidance to default new entities to capabilities/, requirements/, assumptions/, with native contracts in contracts/. Descriptive filenames, optional subject subfolders, authoritative type metadata and stable IDs remain explicit. Updated README/v2, Mermaid examples, interface links and all worked example paths. Synchronized installed skills. Both skill validators pass; three extracted entity examples validate with cross-folder links; fmt, strict clippy and diff checks pass. Existing repository already uses this layout.
