---
id: REQ-input-snapshot
type: requirement
title: Qualify results over changing files
specifies: [CAP-loading, CAP-querying, CAP-reading]
refines: [REQ-inspection]
assumes: [ASM-stable-input]
---

## Statement

A result can be interpreted as describing one coherent file snapshot only under
the stable-input assumption. The tool does not claim an atomic multi-file read.
If selected entity metadata changes between discovery and body loading, fail that
lookup explicitly and invite a retry.

## Rationale

Inspection reloads files for each invocation. The web reader loads entity files
following the [manual refresh choice](../decisions/manual-refresh.md); native supporting files are read on demand
and may reflect more recent edits. These are not atomic multi-file snapshots.
Callers should finish a revision before relying on its validation result.
