---
id: CAP-inspection
type: capability
title: Inspect a specification graph
---

## Purpose

Let an agent understand and revise a software specification through queries and
structural feedback, while the agent edits its source files directly.

A [specification](../concepts/specification.md) states agreed product intent. Its
[graph](../concepts/graph.md) connects domain definitions, activities, obligations,
reliance, and choices. Inspection lets an agent read and question that account;
it does not establish its meaning or completeness.

## Structure

[Loading](loading.md) reads entity files. [Querying](querying.md) retrieves their
content and relationships. [Validation](validation.md) checks structural claims.
[Reading](reading.md) provides a local website for browsing the graph, rendered
Markdown, diagrams, and contracts.
These are constituent activities rather than a prescribed implementation layout.
The graph is derived from files on every invocation and explicit web refresh.

## Boundary

This capability does not author files, prove prose correct, or
determine product decisions. The agent and user resolve meaning together.
