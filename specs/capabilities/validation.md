---
id: CAP-validation
type: capability
title: Validate structural graph invariants
part_of: [CAP-inspection]
---

## Purpose

Identify malformed or structurally inconsistent specification and contract data without
claiming that natural-language intent has been proved correct.

## State

The loaded graph, its file locations, and deterministic structural findings.

## Actions

### Validate

Check required metadata, unique IDs, allowed relation endpoints, resolvable typed
targets, duplicate and self relationships, and cycles in the two hierarchy
relations. Check local file links and optional fragments against the documented
plain-heading convention. Ordinary file-reference cycles are valid.

Check `addresses` from Decision to Requirement and require at least one target
per Decision. This relation is not containment or proof of satisfaction; checking
does not establish whether the chosen approach or accepted limits are good enough.

Require the root `README.md` entry page and check its local links. It has no entity
metadata or typed relationships; an empty page is structurally allowed.

Return findings with stable codes, file locations, and relevant IDs. A failed
check does not erase successfully loaded data. Passing these checks does not
establish semantic consistency, completeness, assumption truth, or correct code.

### Validate contracts

As part of validation, check JSON Schema contracts stored in files named
`*.schema.json`, `*.schema.yaml`, or `*.schema.yml` below the specification root,
or linked from its entities or entry page. Also check closed fences labelled
`json-schema` or `yaml-schema` in entity bodies. Ordinary data examples are not schemas.

Check each contract against the bundled meta-schema for its declared dialect.
An omitted dialect uses Draft 2020-12 and reports that choice. Report schema
errors with JSON Pointers and source locations. Unsupported dialects, unreadable
inputs, and unclosed schema blocks are explicit findings.

This is part of inspecting the specification, not a standalone schema utility.
It does not validate payloads, resolve application `$ref` targets, fetch resources,
or validate an OpenAPI document as a whole. Ordinary queries do not run these checks.
