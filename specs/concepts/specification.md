---
id: CON-specification
type: concept
title: Specification
---

## Definition and role

A specification is the canonical statement of an application's agreed intent:
its domain meanings, behavior, obligations, assumptions, and chosen approaches.
People and agents revise it before implementation changes.

## Files and boundary

The specification root is the directory containing its required `README.md`
introduction, [entity](entity.md) files, and supporting interface contracts.
The introduction explains how the domain Concepts and capabilities fit together;
it has no entity ID or type. Contracts describe external representations.

These files are authoritative. The CLI derives a [specification graph](graph.md)
from them for inspection; it does not author the files. Baseline provenance,
reconstruction reviews, and readiness records belong outside the root.
