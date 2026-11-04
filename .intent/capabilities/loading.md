---
id: CAP-loading
type: capability
title: Read specification files
part_of: [CAP-inspection]
---

## Purpose

Build a queryable account of the current entity files with explicit diagnostics.

## State

A command holds its discovered file paths, successfully loaded entities, ID and
path indexes, and load findings. Each entity has a stable ID, type, title, typed
relationship lists, and an optional original body. Bodies are loaded only when
needed by the operation. There is no persistent index.

## Actions

### Discover

Choose the root from an explicit directory, INTENT_ROOT, or the nearest ancestor
containing .intent, in that order. Recursively enumerate Markdown files in a
deterministic order. Report unreadable entries and symbolic links.

### Load

Read leading YAML front matter and validate its schema. Lightweight operations
stop after the header. Full operations additionally read the body and scan the
documented subset of inline file links and plain section headings. Loading errors
remain separate from successfully loaded entities.

### Resolve

Resolve exact IDs independently of their filenames. Missing IDs fail lookup.
Multiple definitions remain ambiguous and are never resolved by choosing a file.
