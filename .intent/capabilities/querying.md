---
id: CAP-querying
type: capability
title: Query specification content and relationships
part_of: [CAP-inspection]
---

## Purpose

Provide an agent with the content, references, and context needed to reason about
an intent revision.

## State

Loaded entities and distinct typed and file-reference edges, with incoming and
outgoing indexes. An edge records its source location and resolution state.

## Actions

### Query

List entities, optionally filtering by type. Text search requires every
case-insensitive term to occur somewhere in the ID, title, or body. Bodies are
included only when requested. Order results by ID, then source path.

### Get

Return an entity's metadata, path, and original Markdown body for an exact ID.

### References

Return outgoing or incoming edges, optionally restricted by relationship type.
Keep ordinary file references distinct from typed semantic claims.

### Traverse

Gather reachable entities and their bodies in the chosen direction and edge
kinds up to a requested depth. Expose edges that would cross the depth boundary.
Do not traverse missing, invalid, or ambiguous edges. Cycles must terminate.

## Example

An agent reads a requirement, queries its outgoing assumptions and incoming
refinements, and gathers a bounded neighborhood before proposing an edit. The
scope in the response tells it what the query did and did not include.
