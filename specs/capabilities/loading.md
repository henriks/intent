---
id: CAP-loading
type: capability
title: Read specification files
part_of: [CAP-inspection]
---

## Purpose

Build a queryable account of a [specification](../concepts/specification.md) with
explicit diagnostics. Its [entities](../concepts/entity.md) have stable identities;
supporting documents such as the introduction are not entities.

An ordinary read selects the root, discovers files, loads the information needed
by the operation, then resolves relationships. It retains usable descriptions
while reporting files or links it cannot interpret.

## State

A command holds its discovered file paths, successfully loaded entities, ID and
path indexes, and load findings. Each entity has a stable ID, type, title, typed
relationship lists, and an optional original body. Bodies are loaded only when
needed by the operation. There is no persistent index.

Entity types are concept, capability, requirement, assumption, and decision. A Decision
records a chosen approach, rationale, and relevant limits. It uses `addresses`
to link to one or more Requirements. Its body remains ordinary Markdown.

## Actions

### Discover

Choose the root from an explicit directory, INTENT_ROOT, or the nearest ancestor
containing specs, in that order. Recursively enumerate Markdown files in a
deterministic order. Report unreadable entries and symbolic links.

Require `README.md` at the selected root as a plain Markdown entry page. It has
no entity type or ID and is excluded from entity counts. Only that root file is
special; other Markdown files still require entity front matter. A missing entry
page produces an `entry_point` finding without hiding available entities.

### Load

Read leading YAML front matter and validate its schema. Lightweight operations
stop after the header. Full operations additionally read the body and scan the
documented subset of inline file links and plain section headings. Loading errors
remain separate from successfully loaded entities.

Full reads also load the entry page and check its local links and headings.
Metadata-only reads check its presence without decoding its body.

### Resolve

Resolve exact IDs independently of their filenames. Missing IDs fail lookup.
Multiple definitions remain ambiguous and are never resolved by choosing a file.
