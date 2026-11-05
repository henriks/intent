---
id: ASM-stable-input
type: assumption
title: Files stay stable during a read when snapshot consistency is required
---

## Statement

For an invocation or web refresh whose result is used as a coherent snapshot,
the caller ensures that specification files are not concurrently changed during
that read.

## Basis

The intended authoring workflow is edit, then query or validate. The caller
controls its own edits. Other editors or processes may violate the assumption;
in that case results can reflect different moments and should be queried again.
