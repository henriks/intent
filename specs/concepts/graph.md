---
id: CON-graph
type: concept
title: Specification graph
---

## Definition and role

The specification graph is a derived view of readable [entities](entity.md) and
their connections in a [specification](specification.md). A relationship points
from a source to a target and retains its file location and resolution state.

## Relationships and distinctions

Typed relationships express specific claims:

| Field | Source | Target | Meaning |
| --- | --- | --- | --- |
| `part_of` | Capability | Capability | Constituent activity |
| `specifies` | Requirement | Capability | Scope of an obligation |
| `refines` | Requirement | Requirement | More precise obligation |
| `assumes` | Requirement | Assumption | Environmental reliance |
| `addresses` | Decision | Requirement | Chosen approach |

Ordinary Markdown links are references, including links between Concepts and
mentions from the introduction. Some targets are supporting files or headings,
not entities. A reference does not make a typed claim.

Only capability composition and requirement refinement form checked hierarchies.
Concept references and other mentions may cycle. A displayed tree is a navigation
view of this graph, not proof of containment, completeness, or fulfillment.
