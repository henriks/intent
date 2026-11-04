---
id: REQ-schema-validation
type: requirement
title: Check interface schemas against an explicit JSON Schema dialect
specifies: [CAP-validation]
refines: [REQ-inspection]
---

## Statement

`intent validate` checks both native JSON Schema contract files and explicitly
labelled schema blocks in entity bodies. Native files use `*.schema.json`,
`*.schema.yaml`, or `*.schema.yml`; check matching files under the root and those
linked by entities, once per file. Blocks use `json-schema` or `yaml-schema` fence
labels. Ordinary `json` and `yaml` examples remain data.

Use the bundled meta-schema for the declared dialect, supporting Drafts 4, 6, 7,
2019-09, and 2020-12. If omitted, default to Draft 2020-12 and report that choice.
Boolean schemas are valid in the dialects that support them. Report malformed
inputs, unsupported or malformed dialect declarations, and unclosed schema fences
as findings in the normal validation response. Include source locations and JSON
Pointers for meta-schema findings. These errors make repository validation fail,
while ordinary queries remain usable without running contract validation.

Check identified embedded schema resources in their declared dialect, inheriting
the containing dialect when absent. Unsupported embedded dialects are findings;
objects in examples or annotations are not schema resources. A valid JSON Schema
may contain unknown annotation keywords, including API-related names.

Check physically resolved linked contracts even when the source entity ID is
ambiguous. Use the resolved filesystem path, independently of its display string
or the edge's eligibility for graph traversal.

## Scope

Operate locally without fetching meta-schemas or application references. Validation
does not establish that `$ref` targets exist, that example payloads conform, or
that an interface schema captures the intended behavior. Do not treat a whole
OpenAPI document as a JSON Schema simply because unknown keywords are allowed.
There is no separate JSON Schema validation command.
