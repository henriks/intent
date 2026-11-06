---
name: intent-specs
description: Authors, revises, reviews, and navigates Intent v2 specifications expressed as concepts, capabilities, requirements, assumptions, and decisions. Use when working with these specification files, normally in specs/, or specifying software behavior in this format, including selective use of the read-only intent CLI.
---

# Intent specifications

Develop a coherent specification from which another implementer can reproduce
the agreed software behavior and a person can readily understand it. Prefer compact
text to long-form prose. Intent leads implementation. An implementation
discovery can reveal a missing decision, but does not authorize changing intent
to match accidental behavior.

## Read the relevant guidance

- Before creating files or materially changing behavior, read
  [the model and authoring guidelines](references/authoring.md).
- Before writing the entry page, Concepts, or capability narratives, read
  [domain explanation and reader reviews](references/narrative.md).
- For a complete example, follow the [message inbox specification](references/example/specs/README.md),
  including its bounded Decision and interface schemas. Its policies are illustrative.
- When graph navigation or checking would help, read
  [the CLI guide](references/cli.md). Direct file reading and editing remain the
  normal authoring tools; using the CLI is not a prerequisite for every edit.
- When drafting behavior, read [the Mermaid guide](references/diagrams.md).
  Actively use diagrams to explain interactions, lifecycles, and decisions;
  sequence diagrams are the default view for interactions.
- For interactive reconstruction from an existing application, use the companion
  `intent-from-code` skill. This skill supplies its shared authoring contract.

## Working approach

1. Identify the requested scope and existing specification root. Read its required
   `README.md` entry page, then the relevant
   entities and definitions. Reuse their stable identities and terminology.
2. Establish the intended behavior from the user's request and accepted intent.
   Ask about material gaps or contradictions. A decision already supplied by the
   user needs no extra confirmation.
3. Establish the domain model with canonical Concept definitions and an entry-page
   introduction connecting them. Introduce roles and relationships before protocols
   or exceptions. Describe each capability's ordinary flow, then abstract state and
   actions. Express
   independently addressable obligations as Requirements and environmental
   reliance as Assumptions. Record consequential chosen approaches as Decisions
   addressing Requirements, with rationale and limits in the body. Keep interaction
   obligations explicit. Link governing
   Requirements from capability prose. Use focused diagrams for nontrivial behavior.
4. Place new entities in the shared guide's type folders (`concepts/`, `capabilities/`,
   `requirements/`, `assumptions/`, `decisions/`) under the specification root. Edit the smallest
   coherent set of text files, including affected links,
   refinements, assumptions, and rationale. Keep the current system consistent;
   Git records the sequence of changes. Create or maintain the root `README.md`
   as a compact explanation connecting Concepts and introducing capabilities.
5. Use queries when discovering references or reviewing impact would otherwise
   require reconstructing the graph manually. After a coherent batch of edits,
   run structural validation when a compatible CLI is available.
6. Review from the distinct perspectives in the narrative guide: an unfamiliar
   reader following the introduction, and an implementer using the full spec.
   Check definitions at first use and distinguish stated facts from reader inference.
   Review rules, counterexamples, contracts, and gaps separately. Reconstruction
   success does not establish that the documents taught the model clearly.
   Report scope, what was written, validation performed, and material remaining gaps.

## Essential boundaries

- Use the five v2 entity types and five typed relationships. Concepts define domain
  meaning and connect through ordinary Markdown references. Do not introduce
  Feature, Scenario, Note, or Invariant artifacts from the v1 tooling.
- Files are authoritative; the graph is derived. The CLI is read-only. Do not
  invent mutation commands or require an editing API.
- Specify behavior and externally relevant constraints. Internal modules,
  frameworks, database layouts, and algorithms remain open unless an explicit
  compatibility requirement or accepted Decision selects one. Do not turn
  incidental implementation observations into Decisions automatically.
- Preserve exact interface details when clients depend on them. Abstraction is
  not permission to omit command syntax, message fields, errors, or file formats.
- Examples explain and challenge the model. General obligations belong in the
  capability descriptions or Requirements, not solely in examples.
- Keep unresolved product choices distinct from deliberately delegated
  implementation freedom. Do not infer permission from silence.
- Structural success is not proof of semantic correctness or completeness.
  Inspect findings and reported coverage, even when the exit code is zero.
- Assess readability by reading the Markdown for narrative flow and understanding.
  Do not start a server, launch browser automation, or capture screenshots to
  review the spec's appearance. Visual QA of the reader is a separate task.

## Tool availability

Use `intent --version` and `intent --help` to check that an available executable
matches the documented v2 CLI, with read-only inspection and validation commands.
A v1 executable or skill is not a substitute. A known local v2 binary is also
usable. If none is available, continue authoring from this skill, check references
and metadata directly, and state that CLI validation was unavailable. Installing
or building the utility is a separate action unless already within the task.
