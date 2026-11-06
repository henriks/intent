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
Wording, entity decomposition, and file organization may differ. A behavioral
difference is consequential when it affects the agreed contract, guarantee, data
compatibility, consumer, or user Decision. Material unresolved differences block
completion for their affected scope; incidental differences within implementation
freedom do not.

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
Read the shared [domain explanation and reader-review guide](../intent-specs/references/narrative.md)
before drafting the model and capability narratives. Definition coverage, newcomer
understanding, and full-corpus reconstruction are different review questions.
When identifying external interfaces, read
[interface discovery and contracts](references/interfaces.md) for inferring
missing definitions and producing OpenAPI, JSON Schema, or other suitable contracts.
When executable conformance work is explicitly in scope, read
[conformance guidance](references/conformance.md). Building adapters, a new suite,
or CI integration is an extension of reconstruction work; identify when it would
help without making it a default deliverable. Existing tests and small controlled
observations remain useful discovery tools.

## Workflow

1. **Establish scope with the user.** Identify the application, baseline, actors,
   external boundaries, required compatibility, and intended changes. Reconcile
   accepted specs and Decisions. Continue independent inspection while material
   scoping answers are pending.
2. **Map boundaries and shared dependencies early.** Start with one representative
   end-to-end flow before expanding the corpus. Inventory public operations and
   relevant background activity. Audit parsing, cryptography, configuration, and
   persistence semantics across operations, including versions and effective
   defaults; use the [shared dependency audit](references/discovery.md#shared-dependency-audit).
   Build the compatibility matrix from relevant evidence and explicit gaps.
3. **Apply the relevance gate before creating obligations.** For each consequential
   constraint or coherent group, identify its public contract, security guarantee,
   durable-data dependency, known consumer, or actual user Decision. Record that
   grounding in the investigation notes. Observed behavior alone remains evidence.
   Exact parser quirks, formatting, counters, and diagnostics need a compatibility
   rationale before becoming binding. Use the [gate and examples](references/discovery.md#relevance-gate-before-obligations)
   for constraints in capability prose, Requirements, Decisions, and schemas alike.
4. **Establish and explain the domain model.** Give important domain concepts,
   external systems, and roles canonical Concept files. Explain their relationships
   and ownership boundaries in the entry page before introducing the capabilities.
   Group coherent activities into capabilities; teach their ordinary flow before
   protocol details, abstract state/actions, and exceptions. Establish object kinds, creation paths,
   and permitted transitions before proposing counterexamples; use reachable
   states and supported or explicitly in-scope failure/adversarial conditions.
   Record consequential chosen approaches as Decisions addressing Requirements,
   with actual rationale and accepted limits. Sketch nontrivial interactions and
   lifecycles without copying the implementation's component decomposition.
5. **Interview and draft incrementally.** Discuss a coherent behavior or interaction
   at a time. Group related material choices, bring evidence and counterexamples,
   incorporate actual answers, and draft as understanding develops. Keep unknowns
   open. Walk through diagrams together, use compact text and contextual Requirement
   links, and maintain the required root `README.md` as current product intent.
   Introduce and link Concepts at first use; definitions discovered later through
   corpus search do not establish that the narrative taught them.
   Distinguish contracts, guarantees, mechanisms, and suspected defects; resolve
   consequential interpretations without promoting incidental observations.
6. **Run the source-informed fidelity and relevance review.** Challenge omitted
   behavior and unnecessary constraints equally. Each finding must identify the
   affected contract or guarantee, grounding, and concrete consequence. Different
   observable results alone are insufficient within delegated freedom. If an
   ambiguity comes from an unjustified added obligation, challenge that obligation
   before inventing more precision. Apply the [materiality gate](references/coverage.md#materiality-gate-for-findings-and-completion).
7. **Reconcile the handoff for material coverage.** Check the matrix against actual
   files: required workflows, security guarantees, interfaces, durable-state
   compatibility, and accepted Decisions. Classify remaining observations and
   confirm the shared dependency audit before freezing the handoff. Review narrative
   flow from the entry page directly in Markdown; this is not browser appearance QA.
   Where useful, recommend specification validation, reference checks, and stable
   payload examples through existing project check commands or CI; integrate within
   the agreed scope. These checks establish artifact consistency, not intended
   behavior, source fidelity, or completeness.
8. **Run the independent reconstruction completion gate.** After reconciling the
   draft, perform the [mandatory fresh-context check](references/coverage.md#mandatory-independent-reconstruction-check).
   First run the newcomer task in reading order, recording definitions at first
   use and knowledge the reader supplied. Then allow full-corpus behavioral
   reconstruction. Record separate conclusions for source fidelity/relevance,
   newcomer understanding, and reconstruction; no PASS substitutes for another.
   Do not claim completion until all three perspectives have been checked and their
   material findings are resolved. If the independent check cannot run, report
   **reviewed specification candidate**, identify the missing check, and keep the
   gate visibly unmet. Author self-review or structural checks cannot substitute.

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
  connecting Concepts, introducing capabilities, and showing an overview diagram
  where useful. It is plain Markdown,
  without entity metadata. Review the specification starting from this page.
- Concept, Capability, Requirement, Assumption, and Decision files under the agreed
  specification root, normally in `specs/concepts/`, `specs/capabilities/`,
  `specs/requirements/`, `specs/assumptions/`, and `specs/decisions/`, following the
  shared filename guidance. Use these type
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
