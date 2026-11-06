---
id: DEC-manual-refresh
type: decision
title: Refresh the reader snapshot explicitly
addresses: [REQ-input-snapshot]
---

## Choice

Retain the reader's loaded entity graph until the user requests Refresh. Do not
watch files for automatic reloads.

## Rationale and limits

Explicit refresh lets an author finish a batch of edits before rebuilding the
reading view. It does not make file reads atomic. Supporting files are read on
demand and can reflect newer edits than the loaded entity graph.
