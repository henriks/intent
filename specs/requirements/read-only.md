---
id: REQ-read-only
type: requirement
title: Keep inspection read-only
specifies: [CAP-loading, CAP-querying, CAP-validation, CAP-reading]
---

## Statement

Inspection and reading must not create or modify specification files, caches,
logs, or other repository files. Results are returned through command output or
read-only HTTP responses; command usage errors go to stderr. The agent performs
edits using its normal text-editing tools.
