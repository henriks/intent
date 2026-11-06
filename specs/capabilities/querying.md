---
id: CAP-querying
type: capability
title: Browse specification content and relationships
part_of: [CAP-inspection]
---

## Purpose

Provide an agent with the content, references, and context needed to reason about
an intent revision.

An agent starts from a [specification entity](../concepts/entity.md), reads its
meaning, and follows the [graph](../concepts/graph.md) to related descriptions.
Concept references explain vocabulary; other links expose governing obligations,
chosen approaches, and environmental reliance. Queries return the available data
with its scope, rather than deciding whether the combined behavior is correct.
The [CLI contract](../requirements/cli-contract.md) supplies exact command options
and defaults, and [output](../requirements/output.md) defines returned projections.

## State

Loaded entities and distinct typed and file-reference edges, with incoming and
outgoing indexes. An edge records its source location and resolution state.

## Actions

### List

List entities, optionally filtering by type. Text search requires every
case-insensitive term to occur somewhere in the ID, title, or body. Bodies are
included only when requested. Order results by ID, then source path.
Expose this as `list`; do not provide a `query` command or alias.

### Get

Return an entity's metadata, path, and original Markdown body for an exact ID.

### References

Return outgoing or incoming edges, optionally restricted by relationship type.
Keep ordinary file references distinct from typed semantic claims.

Incoming references may also select an existing file with `backlinks --file PATH`.
Interpret this filesystem path relative to the working directory, independently
of the specification root, or accept an absolute path. Match resolved native paths
so different relative links, percent encodings, and symbolic aliases to the same
file are found together. Return only Markdown reference edges from discovered
entities, including their resolution and source locations. Preserve ambiguity or
fragment failures even when the physical target is known. This physical lookup
does not resolve an ambiguous entity ID or traverse the file.

Choose either an entity ID (with optional relation filters) or a file path (with
no relation filter). A missing target or a directory fails lookup; an existing
file without references returns an empty result. Do not infer references inside
native contracts or Mermaid blocks.

### Traverse

Gather reachable entities and their bodies in the chosen direction and edge
kinds up to a requested depth. Expose edges that would cross the depth boundary.
Do not traverse missing, invalid, or ambiguous edges. Cycles must terminate.
Default to both directions, all edge kinds, and depth 2. At depth zero include
the starting entity and report qualifying edges to omitted entities as boundaries.

## Example

An agent reads a requirement, queries its outgoing assumptions and incoming
refinements, and gathers a bounded neighborhood before proposing an edit. The
scope in the response tells it what the query did and did not include.
