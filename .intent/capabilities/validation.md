---
id: CAP-validation
type: capability
title: Validate structural graph invariants
part_of: [CAP-inspection]
---

## Purpose

Identify malformed or structurally inconsistent specification data without
claiming that natural-language intent has been proved correct.

## State

The loaded graph, its file locations, and deterministic structural findings.

## Actions

### Validate

Check required metadata, unique IDs, allowed relation endpoints, resolvable typed
targets, duplicate and self relationships, and cycles in the two hierarchy
relations. Check local file links and optional fragments against the documented
plain-heading convention. Ordinary file-reference cycles are valid.

Return findings with stable codes, file locations, and relevant IDs. A failed
check does not erase successfully loaded data. Passing these checks does not
establish semantic consistency, completeness, assumption truth, or correct code.
