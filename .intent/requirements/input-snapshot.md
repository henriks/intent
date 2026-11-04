---
id: REQ-input-snapshot
type: requirement
title: Qualify results over changing files
specifies: [CAP-loading, CAP-querying]
refines: [REQ-inspection]
assumes: [ASM-stable-input]
---

## Statement

A result can be interpreted as describing one coherent file snapshot only under
the stable-input assumption. The tool does not claim an atomic multi-file read.
If selected entity metadata changes between discovery and body loading, fail that
lookup explicitly and invite a retry.

## Rationale

The initial CLI reloads files for each invocation. A disk-backed snapshot protocol
is unnecessary for this initial read-only tool; callers should finish a revision
before relying on its validation result.
