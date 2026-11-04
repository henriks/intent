---
id: int-80dh
status: closed
deps: []
links: []
created: 2026-11-04T20:21:48Z
type: task
priority: 2
assignee: Henrik Saksela
---
# Recommend visible specs directory and simple authoring layout

Update README, v2 explanation, and both skill bundles to recommend specs/, descriptive filenames, a flat initial layout, and optional subject folders. Keep current CLI discovery behavior documented accurately and show explicit --root specs usage.

## Acceptance Criteria

Storage and naming guidance is consistent; examples use specs/ and valid relative references; installed skills are synchronized; documented CLI invocation works.


## Notes

**2026-11-04T20:23:47Z**

Scope also includes Mermaid authoring guidance in both skill workflows and explanatory docs. User explicitly chose authoring guidance first; discuss CLI syntax validation separately. No renderer, parser, or CLI behavior change is authorized by this documentation update.

**2026-11-04T20:27:14Z**

Updated README, v2, both skill workflows, shared authoring and CLI references, and interface/discovery notes to recommend specs/, descriptive lowercase filenames, a flat initial layout, optional subject folders, and contracts/. Added a shared Mermaid authoring guide with sequence-first examples, other behavioral views, prose reconciliation, and explicit non-validation/non-rendering boundaries. User chose authoring-only Mermaid support. Synchronized installed skills. Both skill validators, fmt, clippy, and diff checks pass. Three extracted authoring examples validate in a temporary specs/ root and Mermaid source is preserved. Automatic CLI discovery and repository files remain on .intent; docs accurately require --root specs or INTENT_ROOT for the new convention.

**2026-11-04T20:28:55Z**

Correction: the agreed root change is functional, not merely an authoring convention. Complete automatic specs/ discovery and move this repository specification from .intent/ to specs/. Remove the documentation caveats that incorrectly deferred this change.

**2026-11-04T20:30:20Z**

Completed the functional root migration: repository specs moved from .intent/ to specs/, automatic nearest-root discovery and CLI help/error text updated, and all fixtures now use specs/. Expanded discovery integration coverage to assert the selected root, ignore a competing old hidden root, choose the nearest specs/, honor INTENT_ROOT, and prioritize explicit --root. Removed stale documentation caveats and synchronized installed guidance. All 38 tests, fmt, strict clippy, release build, diff checks, and root-free repository validation passed (12 entities, 24 edges). No root override is needed.
