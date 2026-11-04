---
id: REQ-query-scope
type: requirement
title: State query coverage and traversal boundaries
specifies: [CAP-querying]
refines: [REQ-inspection]
---

## Statement

Every response identifies the root and operation scope. Coverage distinguishes
metadata and typed checks from body-reference checks. Bounded traversal returns
frontier IDs and boundary edges and marks omitted reachability as incomplete.

For file backlinks, identify the resolved file in the response and inspect only
references originating within the discovered specification root. Different files
with identical basenames remain distinct.

## Rationale

A local neighborhood provides context; it does not establish every consequence
of a proposed change. A metadata-only query does not validate the unread body.
