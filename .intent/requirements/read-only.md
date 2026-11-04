---
id: REQ-read-only
type: requirement
title: Keep inspection read-only
specifies: [CAP-loading, CAP-querying, CAP-validation]
---

## Statement

Commands must not create or modify specification files, caches, logs, or other
repository files. They write results to stdout and command usage errors to stderr.
The agent performs edits using its normal text-editing tools.
