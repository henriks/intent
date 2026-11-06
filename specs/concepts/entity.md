---
id: CON-entity
type: concept
title: Specification entity
---

## Definition and identity

An entity is an independently addressable part of a [specification](specification.md).
One Markdown file holds its stable ID, type, and title in leading YAML front
matter, followed by its original body. Its ID survives title and path changes.

## Kinds

- Concept: the canonical meaning, role, and relationships of an important domain thing.
- Capability: a coherent activity, described by purpose, abstract state, and actions.
- Requirement: an intended outcome, constraint, or invariant.
- Assumption: an environmental condition relied upon.
- Decision: a chosen approach addressing one or more Requirements, with rationale and limits.

The type field determines the kind; folder names and ID prefixes are conventions.
An entity's [relationships](graph.md) identify connections to other descriptions.
Ordinary references can connect all kinds; typed links have specific endpoint rules.

The root introduction and native interface contracts are supporting documents,
not entities. A malformed entity file remains a diagnostic rather than silently
becoming a different kind of document.
