# Teach the domain before specifying its edge cases

Write for an engineer who knows software but is unfamiliar with this project.
Do not assume that a plausible name explains a domain role. Compact writing still
needs enough context to teach the model.

## Give the model a home

| Artifact | Responsibility |
| --- | --- |
| Concept | Canonical meaning, role, relationships, ownership, and important distinctions |
| Entry page | Explain how the Concepts fit together and introduce the capabilities |
| Capability | Explain a coherent activity involving those Concepts, beginning with its ordinary flow |
| Requirement or contract | Precise obligations, representations, and exceptional outcomes |

Definitions are not enough. The entry page should explain the system boundary,
neighboring systems, and what each owns or supplies. Link the Concept entities
as their meanings are introduced. A diagram can connect them, with a short textual
explanation. The entry page teaches a model; a list of entity links does not.

For example, a Concept file might begin (linked files must also exist):

```markdown
---
id: CON-registry
type: concept
title: Registry
---

## Definition and role

Registry is the external hardware inventory queried by the authenticator. Its
hardware IDs help determine which legacy authentication records should exist.

## Relationships and distinctions

The authenticator separately holds [credentials](credential.md) and
[enrollment permissions](enrollment-permission.md). Inventory membership is
distinct from proof of a terminal's identity.
```

Use actual agreed domain facts. Do not invent ownership rules or guarantees to
make an explanation sound complete. A contradiction between definitions needs
resolution; a link check cannot establish semantic consistency.

## Explain a capability in reading order

1. Give its purpose and place in the ordinary application flow.
2. Introduce the actors and Concepts it relies on: what they are, what they own,
   and why their relationships matter. Briefly explain and link each unfamiliar
   term at first use; a definition found much later is not an introduction.
3. Explain one ordinary end-to-end flow in compact prose, optionally with a diagram.
4. Then describe abstract state, actions, precise obligations, interfaces, and
   exceptions. Weave Requirement and Decision links into the relevant explanation.

"Registry supplies hardware IDs" is insufficient when the reader does not yet
know Registry's role. In this example, a useful introduction also explains
that the authenticator owns credentials and enrollment permissions, that Registry
membership does not itself authenticate a terminal, and that removing hardware
from Registry does not immediately revoke credentials. Link the owning rules for
the precise behavior. Do not substitute a query protocol or cleanup catalog for
this explanation.

## Review from distinct perspectives

| Perspective | Question | Evidence |
| --- | --- | --- |
| Source-informed fidelity and relevance (reconstruction work) | Does this preserve relevant agreed behavior without inventing constraints? | Original contracts, consumers, observations, and user Decisions |
| Unfamiliar reader | Did the intended reading path introduce the model clearly? | Definitions and explanations available at first use, plus recorded assumptions |
| Implementer | Can the full specification determine required behavior and allowed freedom? | Concrete flows, outcomes, failures, and references across the corpus |

Keep findings and conclusions separate. A correct implementation inferred from
the whole corpus cannot clear a failed unfamiliar-reader review. Neither reader
test establishes source fidelity or the relevance of every obligation.

### Unfamiliar-reader task

Use a fresh project context. Start with the entry page and one capability; follow
their explicit definition/context links as needed, without searching the entire
corpus to fill gaps. Record this assessment before broader reconstruction:

> Read as an engineer unfamiliar with the project. At each project-specific term's
> first use, cite its definition and explain whether its role was introduced there.
> Mark missing definitions, definitions found only later, and explanations requiring
> inference. Explain the actors, responsibilities, relationships, and one ordinary
> end-to-end flow. Separate what the documents state from what you supplied yourself.

Report the term/use location, definition location, and any missing context. An
existing definition with an unexplained first use is a presentation defect, not
evidence that a new obligation is needed. Address gaps in explanation directly.
Record the capabilities and reading paths actually reviewed. Sample more paths
where different terminology or actors matter; do not generalize one successful
sample into a whole-application readability claim.

### Full-specification reconstruction task

Only after the unfamiliar-reader findings are recorded, allow the full handoff
and ask for concrete behavioral reconstruction, including failures and boundaries.
One fresh reviewer may perform both phases in that order. If it has already read
the whole corpus, use another fresh context for the unfamiliar-reader task.
The `intent-from-code` skill defines the mandatory completion gates and evidence.
These are Markdown/meaning reviews, not browser appearance checks.

## Sources adapted

- [Anthropic doc-coauthoring](https://github.com/anthropics/skills/blob/main/skills/doc-coauthoring/SKILL.md): fresh-reader testing of assumed knowledge and ambiguity.
- [arc42 context](https://docs.arc42.org/section-3/) and [glossary](https://docs.arc42.org/section-12/): domain roles, boundaries, shared meanings, and relationships.
- [Diataxis explanation](https://diataxis.fr/explanation/): explanations connect information into understanding; reference detail has a different job.
- Google technical writing on [audience](https://developers.google.com/tech-writing/one/audience) and [terminology](https://developers.google.com/tech-writing/one/words): distinguish general expertise from project knowledge and introduce unfamiliar terms.
