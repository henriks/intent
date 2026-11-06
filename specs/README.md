# Intent

Intent helps a person and an agent agree what an application should do, in a
specification people can read and another implementer can rebuild from. Intent
leads implementation; agents edit the specification files directly.

## The authoring loop

Agree on behavior, record it, then inspect and review the resulting specification.
Checks expose structural problems; people and agents resolve meaning together.

```mermaid
flowchart LR
    A[Agree on behavior] --> B[Write intent]
    B --> C[Inspect and validate]
    C --> D[Read and review]
    D -->|Refine| A
```

## Explore the specification

[Inspection](capabilities/inspection.md) brings together four activities:

- [Loading](capabilities/loading.md) finds the specification root and reads its
  files while preserving diagnostics and usable data.
- [Querying](capabilities/querying.md) finds capabilities, requirements, assumptions, decisions,
  and their relationships. Use it to understand behavior and the impact of a revision.
- [Validation](capabilities/validation.md) checks identities, relationships, local
  links, and supported schema declarations.
- [Reading](capabilities/reading.md) presents the introduction, graph, Markdown,
  diagrams, and contracts as a browsable local website.

## What to rely on

[Read-only inspection](requirements/read-only.md) keeps authorship in normal text
editing. [Explicit results](requirements/inspection.md) and
[partial results](requirements/partial-results.md) explain how incomplete specs
remain useful. [Output](requirements/output.md) defines the agent-facing formats.

Structural success does not establish behavioral completeness or prose consistency.
[Snapshot limits](requirements/input-snapshot.md) explain how changing files affect
results and the [stable-input assumption](assumptions/stable-input.md).
The [manual refresh decision](decisions/manual-refresh.md) records the selected
approach to the reader's snapshot lifetime.
