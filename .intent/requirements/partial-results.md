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

An unreadable body does not erase valid front matter or resolve duplicate IDs.
Return the metadata with a read finding and an unavailable body, rather than
presenting the body as empty. Filesystem paths remain distinct from their display
strings; non-UTF-8 names must not prevent a response in either output format.

## Rationale

An agent edits several text files over time. Temporary inconsistency must remain
inspectable. This addresses failed loads and structural ambiguity; it does not
establish that the remaining prose is consistent.
