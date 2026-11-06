---
name: intent-from-code
description: Reconstructs an existing application's intended behavior as implementation-independent Intent v2 specifications through codebase analysis and an interactive user interview. Use when the user wants specifications sufficient to rebuild or replace an application while preserving its agreed behavior and external contracts.
---

# Reconstruct intent from an application

Reconstruction bootstraps a living specification. Write the specification entry
page and entities as current product intent, not as a reconstruction report. Keep
baseline provenance, review milestones, and readiness assessments outside the
specification root. Subsequent development revises the canonical specification
before implementation.

Produce compact, human-readable specs from which another implementer could build
a behaviorally equivalent application within the agreed scope, without consulting
the original implementation. This is an interactive discovery workflow, not an
automatic conversion of code into requirements.

Equivalent results preserve the same agreed external contracts, behavioral
guarantees, allowed outcomes, exclusions, and explicitly delegated choices.
Wording, entity decomposition, and file organization may differ. Every
consequential behavioral difference must be grounded in a contract, selected by
the user, or visibly unresolved; an unresolved difference prevents claiming
completion for its affected scope.

## Required shared guidance

Read and apply the sibling [intent-specs skill](../intent-specs/SKILL.md), including
its authoring reference, before writing specification files. Resolve that path
relative to this skill's directory, not the application directory. If skill
resources are exposed by name, load `intent-specs` through that mechanism instead.
Both skills must be available together; do not substitute the legacy v1 skill if
the dependency is missing. Report a missing dependency before authoring.

Read [discovery and interview guidance](references/discovery.md) for analysis and
session management. Use [the coverage review](references/coverage.md) to check that
the agreed application boundary is specified beyond its happy paths.
Read the shared [Mermaid guide](../intent-specs/references/diagrams.md) when modeling
behavior. Use diagrams during the interview and in the delivered specifications,
especially sequences for interactions and state diagrams for lifecycles.
When identifying external interfaces, read
[interface discovery and contracts](references/interfaces.md) for inferring
missing definitions and producing OpenAPI, JSON Schema, or other suitable contracts.
When executable conformance work is explicitly in scope, read
[conformance guidance](references/conformance.md). Building adapters, a new suite,
or CI integration is an extension of reconstruction work; identify when it would
help without making it a default deliverable. Existing tests and small controlled
observations remain useful discovery tools.

## Workflow

1. **Establish scope with the user.** Identify the application, version or baseline,
   actors, external boundaries, and required compatibility. Clarify whether the
   target preserves observed behavior or intentionally changes selected behavior.
   Reconcile existing specifications and recorded decisions before proposing changes.
   Begin useful read-only investigation while unresolved scoping answers arrive.
2. **Map the application from its boundaries inward.** Inventory commands, APIs,
   UI workflows, incoming and outgoing messages, durable formats, integrations,
   and relevant background activity. Trace representative paths through code and
   tests. Infer candidate contracts where definitions are missing; distinguish
   observed fields and behavior from unconfirmed constraints and user decisions.
   Before drafting each external operation, establish its compatibility matrix
   using the coverage reference; extend it as investigation reveals distinctions.
   Start with one representative end-to-end flow before expanding the corpus.
3. **Propose a behavioral model.** Group coherent activities into candidate
   capabilities, with shared terminology, abstract state, and actions. Identify
   local rules, global invariants, compositions, and environmental assumptions.
   Establish object kinds, creation paths, and permitted transitions before
   proposing counterexamples; use reachable states and in-scope action sequences.
   Record consequential selected approaches as Decisions with `addresses` links
   to Requirements. Capture accepted limits and rationale without inventing a
   separate classification for compromises or claiming satisfaction.
   Sketch nontrivial interactions and lifecycles for discussion. Use the source as
   evidence without copying its component decomposition.
4. **Interview and draft incrementally.** Discuss a coherent behavior or interaction
   at a time. Bring concrete findings and counterexamples, ask focused questions,
   incorporate actual answers, and write the corresponding files as understanding
   develops, including machine-readable interface contracts where useful. Material
   unknowns stay open; do not invent answers to finish the set.
   Walk through diagrams with the user and refine them alongside compact text.
   Weave governing Requirement links into the relevant capability explanations.
   Maintain the required root `README.md` as the model takes shape: narrate the
   application and introduce its capabilities in a useful reading order.
   Classify consequential observations as contracts, intended guarantees,
   mechanisms, or suspected defects using the discovery reference. Resolve
   outcome-changing interpretations with the user; observability alone does not
   make a mechanism or defect a requirement.
5. **Review complete flows and cross-cutting rules.** Cover failures, permissions,
   concurrency, recovery, and exact interfaces using the coverage reference. Follow
   inconsistencies back to their causes and resolve them with the user. Repeat
   investigation, dialogue, revision, and review as findings emerge; one drafting
   or review pass is not a completion criterion. Re-review the changed obligations
   and affected interactions after corrections, then review the whole scope.
6. **Check reconstruction sufficiency.** Reconcile every compatibility-matrix row
   against the actual written entities and contracts, checking both omitted
   obligations and invented constraints. Review boundary cases, failure ordering,
   and overlapping operations. Review narrative flow from the entry page: purpose,
   introduced terms, how capabilities fit together, and links that explain their
   context. Read the Markdown; this is not a browser appearance review.
   Structural validation does not establish this reconciliation. Resolve material
   ambiguities or report them as gaps before the independent check.
7. **Run the independent reconstruction completion gate.** After reconciling the
   draft, perform the [mandatory fresh-context check](references/coverage.md#mandatory-independent-reconstruction-check).
   Do not claim reconstruction sufficiency until it has run and its material
   findings are resolved. If it cannot run, report **reviewed specification
   candidate**, identify the missing check, and keep the gate visibly unmet.
   Author self-review or passing structural checks cannot substitute for it.

## Interaction and authority

- The interview is essential. Do not read the code, generate all files, and call
  them accepted without meaningful discussion of the model and material choices.
- Sustain the dialogue throughout discovery and review. Bring newly exposed
  choices and counterexamples back to the user, incorporate the answers, and
  investigate their consequences. An initial interview or a final approval request
  does not replace that continuing exchange. Keep progressing on independent work
  while material questions await answers; silence is not agreement.
- Ask one or a small connected set of questions at a time. Investigate answers
  available in the repository before asking the user to explain code mechanics.
- An observed behavior, a passing test, or an old document is evidence, not
  automatic authority. Surface conflicts and likely bugs; ask what must be kept.
- Capture clear existing contracts as grounded drafts. Ask about consequential
  interpretations, omissions, and policy choices rather than seeking approval for
  every file write or re-confirming decisions the user has already supplied.
- If the user pauses the interview or cannot resolve a necessary question, retain
  the draft and open questions and state the gap. Do not claim a complete replica
  specification on the basis of unanswered questions.

## Deliverables

- A required `README.md` at the specification root: a compact narrative entry page
  with capability links and an overview diagram where useful. It is plain Markdown,
  without entity metadata. Review the specification starting from this page.
- Capability, Requirement, Assumption, and Decision files under the agreed specification
  root, normally in `specs/capabilities/`, `specs/requirements/`, and
  `specs/assumptions/`, and `specs/decisions/`, following the shared filename guidance. Use these type
  folders by default rather than placing every entity at the root.
- Native interface-contract files or small explicitly labelled schema blocks,
  referenced by their governing Requirements, where the interface warrants them.
- A compact compatibility matrix, coverage, and investigation record outside that root;
  reuse an existing investigation record where available. Keep implementation
  evidence there, rather than making source paths necessary to understand the
  normative specification.
  Accepted choices live in Decision entities when they need an authoritative home;
  discovery notes retain their evidence and interview history.
- A final account of scope covered, external contracts, intentional differences,
  unresolved gaps or delegated choices, and checks performed. Distinguish document
  review, observations of the existing application, and independent reconstruction
  evidence; report unperformed checks rather than implying practical readiness.
- The independent check's artifact revision, reviewer/context, task, findings,
  comparison with agreed intent, and resolutions in the investigation record.

Do not implement the replacement or refactor the original as part of this skill
unless the user also requests that work.
