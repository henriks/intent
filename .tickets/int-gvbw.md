---
id: int-gvbw
status: closed
deps: []
links: []
created: 2026-11-04T18:24:13Z
type: task
priority: 2
assignee: Henrik Saksela
---
# Specify schema-based interface discovery in reconstruction skill

Extend intent-from-code to identify and author machine-readable external contracts such as OpenAPI and JSON Schema, reconcile them through the interview, and link and validate them alongside Intent requirements.

## Acceptance Criteria

Focused interface guidance covers formats, exact compatibility, shared authoritative shapes, artifact placement, schema validation boundaries, and remaining behavioral obligations. Update and validate the installed skill copy.


## Notes

**2026-11-04T18:25:53Z**

Scope expanded by user: bundle jsonschema crate meta-schema checking in the Rust CLI, and explicitly guide inferring incomplete or absent interface contracts from code, callers, tests, and observations with interactive resolution of uncertainty.

**2026-11-04T18:48:31Z**

Implemented contract checking inside intent validate, without a standalone schema command. It checks native *.schema.json/yaml/yml files under the root or linked by entities, plus json-schema/yaml-schema fences. Bundled jsonschema meta-validators use known dialects locally; errors include source locations and JSON Pointers, and coverage excludes payloads, application references, and OpenAPI. Added explicit interface inference, contract-format, and interview guidance; updated both installed skills. All 23 Rust tests, formatting, Clippy, release build, self-validation, skill validation, and the interface guide example pass.
