---
id: REQ-partial-results
type: requirement
title: Keep partial repositories queryable
specifies: [CAP-loading, CAP-querying, CAP-validation]
refines: [REQ-inspection]
---

## Statement

When some files or relationships are invalid, queries must still return usable
data and expose the errors. A successful query may return incomplete results.
Missing or duplicate entity IDs cannot be selected as query roots.

## Rationale

An agent edits several text files over time. Temporary inconsistency must remain
inspectable. This addresses failed loads and structural ambiguity; it does not
establish that the remaining prose is consistent.
