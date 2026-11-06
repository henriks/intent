# Model and authoring guidelines

## Files and identity

Use `specs/` for a new specification, or follow the project's agreed existing root.
Place one Markdown file per entity in a shallow folder for its type:
`concepts/`, `capabilities/`, `requirements/`, `assumptions/`, or `decisions/`. Keep native interface files
in `contracts/` unless an established shared contract location is more useful.
Prefer descriptive lowercase filenames with hyphens where needed, such as
`membership.md` or `invitation-admission.md`.

For example:

```text
specs/
  README.md
  concepts/
    registry.md
    credential.md
  capabilities/
    invitations.md
    membership.md
  requirements/
    invitation-expiry.md
    membership-consent.md
    invitation-admission.md
  assumptions/
    authenticated-identity.md
  decisions/
    replay-log-limit.md
  contracts/
    invitation.schema.json
```

Use this layout by default when creating specifications. Add subject subfolders
when a type folder spans distinct areas, such as `requirements/billing/`. Respect
an explicitly agreed existing layout; do not reorganize unrelated files as a
side effect of an edit. When moving files, update relative links and preserve IDs.
Folders help people browse; front matter remains authoritative, and the CLI does
not require a folder to match an entity's type or infer graph edges from folders.

Each entity file has leading YAML front matter. Its ID is canonical and stable
across title and path changes; a filename need not include the ID or its type
prefix. One commitment has one authoritative home; other descriptions reference
it. The CLI discovers `specs/` automatically; see the [CLI guide](cli.md) for
selecting another root with `--root` or `INTENT_ROOT`.

Required fields are `id`, `type`, and `title`. Only these optional relationship
fields are supported: `part_of`, `specifies`, `refines`, `assumes`, `addresses`. Their values
are lists of target IDs, including `[]` for an empty list. Omission means empty.
Do not use null or a scalar where a list is expected. IDs and titles are nonempty
strings; IDs contain no whitespace. Quote numeric or boolean-looking strings.
A Decision must have at least one `addresses` target, each a Requirement.

Do not add front matter fields such as `status`, `confidence`, `evidence`, or
`verified_by`: the current schema rejects unknown fields. Place relevant context,
rationale, examples, and open questions in the body. Investigation notes and
coverage records that are not entities belong outside the specification root.

## Required entry page

Create `README.md` at the specification root (`specs/README.md` by default).
It is plain Markdown, with no front matter, entity type, or ID. The web reader
opens it first; validation reports its absence and checks its local links.

Give a new reader a compact narrative: purpose, actors, system boundary, and the
relationships between important Concepts. Link their canonical definitions in a
useful reading order, then introduce capabilities through the main ordinary flow.
Use an overview diagram where it helps explain how the activities fit together.
Signpost important shared rules and assumptions. A generated entity inventory
does not replace this introduction.

Keep detailed obligations in their owning entities and link to them. Maintain the
entry page as the model evolves; review the reading path from it before finishing.
It has no typed relationships and does not replace a top-level Capability.

Use readable IDs, commonly `CON-...`, `CAP-...`, `REQ-...`, `ASM-...`, and `DEC-...`; the explicit type,
not the prefix, determines meaning. Folders provide browsing locality only.

## Entities

| Type | Responsibility | Useful body sections |
| --- | --- | --- |
| `concept` | An important domain thing, role, or relationship with a canonical meaning | Definition, Role, Relationships, Distinctions |
| `capability` | A coherent activity with a purpose and an abstract behavioral model | Purpose, ordinary Flow, State, Actions; a short Example where helpful |
| `requirement` | An intended outcome, constraint, or invariant | Statement, Rationale; relevant interface contract or open questions |
| `assumption` | A condition relied upon about the surrounding environment | Statement, Basis, Limits |
| `decision` | A chosen approach to addressing one or more Requirements | Choice, Rationale, Limits |

A capability is a state-machine description in the broad sense. State can contain
sets, relationships, identities, quantities, and time-related facts; it need not be
a small diagram of named lifecycle states. It includes the model needed to
explain its actions. Shared domain definitions have designated homes in Concept
files; capabilities introduce the roles they use and link those definitions.
Keep local state/action details with their capability.

Goals and invariants are Requirements at different scopes. Decisions have their
own identities and explain chosen approaches, including accepted limits and
trade-offs. They need not produce further Requirements. Scenarios remain examples.
Do not expand the ontology simply to classify more prose.

## Domain model and Concepts

Give each important project-specific concept one canonical definition under
`concepts/`, using `id`, `type: concept`, and `title`. This includes relevant external
systems and actors as well as resources and identities. Explain its domain role,
relationships, responsibility/ownership boundaries, and distinctions readers need.
Use consistent terms; ordinary computing vocabulary needs no separate entity
unless this application gives it a special meaning.

Use ordinary Markdown links from Concepts, capabilities, and Requirements. There
is no new `uses` or `defines` field or Concept hierarchy. Precise obligations,
protocols, and chosen approaches retain their homes in capabilities, Requirements,
contracts, and Decisions. A Concept is not a container for implementation details.

The entry page explains how the Concepts fit together; it is not a generated
glossary. Capabilities give a short introduction at first use, with a definition
link, before relying on that meaning. Brief explanatory reminders are useful;
avoid copying whole definitions or making readers infer the model from later files.
Use the [narrative guide](narrative.md) for examples and separate reader tests.

The tool checks Concept IDs, file/heading references, and existing relationship
endpoint rules. It cannot establish that every unfamiliar noun was introduced or
that two prose definitions agree. Those are semantic review responsibilities.

## Relationships

Write only the source-to-target direction. Backlinks are derived.

| Source | Field | Target | Semantic claim |
| --- | --- | --- | --- |
| Capability | `part_of` | Capability | Source is a constituent activity of target |
| Requirement | `specifies` | Capability | Source states an obligation governing target |
| Requirement | `refines` | Requirement | Source makes part or all of target's obligation more precise |
| Requirement | `assumes` | Assumption | Fulfilling source relies on target being true |
| Decision | `addresses` | Requirement | Source records a chosen approach to target |

All five permit multiple targets. `part_of` and `refines` must be acyclic. Duplicate
and self relationships are invalid. Multiple parents can represent shared activity.
Containment does not import state or automatically apply a parent's requirements
to its children; identify the governed capabilities explicitly.

A refinement is a partial elaboration, not an assertion of grouped logical
sufficiency. Explain which parent case it addresses, what companion obligations
and assumptions it needs, and what remains uncovered. A refinement cannot quietly
relax a still-accepted parent rule. Record unselected alternatives as rationale,
not as additional binding refinements.

`specifies` identifies scope, not fulfillment. A requirement can specify several
capabilities to describe their interaction. The prose states the trigger,
conditions, and consequences; the links do not imply sequencing or atomicity.

## Decisions

Give consequential chosen approaches their own Decision file, linked by
`addresses` to one or more Requirements. Read Requirements alongside their attached
Decisions. Keep the choice, rationale, and relevant limits compact. An accepted
limit may be considered good enough without fully meeting the original aspiration;
explain it openly. `addresses` does not prove fulfillment. No extra categories,
satisfaction relationships, or status fields are needed.

For example, `specs/decisions/replay-log-limit.md`:

```markdown
---
id: DEC-replay-log-limit
type: decision
title: Retain at most 512 replay records
addresses: [REQ-replay-prevention]
---

## Choice

Retain a maximum of 512 records in the message replay prevention log.

## Rationale and limits

Bounded storage is an accepted trade-off for this application. Protection is
limited by the retained history; this does not promise indefinite replay memory.
```

For a paired Requirement and Decision with concrete permitted outcomes, see the
[bounded receipt example](example/specs/decisions/receipt-limit.md).

The Requirement must exist. Use actual agreed rationale; do not invent acceptable
risk or promote every implementation detail to a Decision. Ordinary prose links
can introduce Decisions from Requirements or capabilities.

## Ordinary references

Use relative, single-line inline links such as
`[Membership](../capabilities/membership.md)` from a Requirement file. These are
file references, not typed claims. IDs in relationship fields and paths in explanatory links serve
different purposes. Update path links when moving files; keep IDs stable.

By default, link each Requirement that directly `specifies` a Capability from that
Capability's body. Weave links into brief prose where the rule matters: beside an
action, state constraint, or purpose. Place broad rules in a short overview.
Explain the connection rather than adding a bare list of IDs or copying the rule.
Keep `specifies` on the Requirement; these are ordinary reading links, not inverse
typed metadata. This is authoring guidance, not a validation invariant.

Prefer a file link unless a section makes the reference meaningfully more
precise. An optional `#grant` fragment can identify a plain `## Grant` heading.
The utility lowercases heading text, preserves alphanumeric characters, `_`, and
`-`, converts each whitespace character to `-`, and removes other characters.
Repeated anchors receive `-1`, `-2`, and so on. Keep referenced headings simple.

The scanner supports a narrow subset, not arbitrary Markdown: no reference-style
links, nested labels, link titles, multiline links, custom heading attributes, or
HTML anchors. Percent-encode spaces and parentheses in paths. Fenced code,
indented code, single-line backtick spans, and images do not create graph links.
External citations are not traversed. Consult the actual CLI documentation if a
different installed v2 version extends these conventions.

## Structured interface contracts

Use native contract files for substantial or shared interfaces, and a small
inline schema when it belongs locally to one Requirement. Link the authoritative
contract from the governing Requirement; do not maintain two copies of its shape.
Keep behavioral obligations such as permissions, error selection, ordering, and
state changes in prose where the contract format does not express them.

Native JSON Schema files named `*.schema.json`, `*.schema.yaml`, or `*.schema.yml`
can live under `specs/contracts/` or in an established location linked by the
entities. They have no Intent front matter. Closed `json-schema` and `yaml-schema`
fences in entity bodies are another recognized schema source. Declare `$schema`
when possible. Ordinary `json` examples remain data, not schema declarations.

`intent validate` checks both forms against supported bundled meta-schemas. It
does not validate payload examples or application `$ref` resolution. OpenAPI
documents need OpenAPI-specific checks; use their native format rather than
mislabeling them as JSON Schema. An inferred interface's constraints still need
semantic review and resolution of material uncertainties with the user.

## Diagrams

Actively look for behavior a person would grasp faster visually. Default to a
focused diagram for nontrivial interactions, lifecycles, or branching behavior;
skip it when compact text is clearer. Use sequence diagrams for interactions,
state diagrams for lifecycles, and flowcharts for decisions. Place closed
`mermaid` fences beside the explanation they support and reconcile both together.
Use the [diagram guide](diagrams.md) for scope, authoring, and an example.

Diagrams do not add entity types or typed graph relationships. Put references to
other specification files in ordinary Markdown outside the fence. The CLI
preserves diagram source in inspection output; the web reader renders diagrams
and keeps their source available. `intent validate` parses Mermaid fences in
entities and the required entry page using the bundled Pele parser, without
rendering. Resolve its syntax/fence errors and report unchecked types or limits.
It does not extract participants and arrows into the graph or establish agreement
with prose.

## Writing rules

Prefer compact text over long-form prose: short paragraphs, precise action
descriptions, and lists or tables for parallel facts. Lead with purpose and the
behavior a reader needs to understand. Use diagrams to make structure visible;
keep exact conditions, guarantees, and errors explicit. Avoid repeating the same
explanation in an overview, diagram caption, and rule.

1. **Give capabilities a coherent purpose and local behavior.** Describe the
   benefit, actors, and the ordinary flow before detailed rules and exceptions.
   Introduce the domain roles and relationships needed for that flow. A reader should understand the
   local outcomes without reading all product-specific interactions. Split
   activities when unrelated purposes pull their rules in different directions.
   Aggregate capabilities may explain how constituent activities fit together.
2. **Include the model the behavior needs.** Define identities, relevant
   relationships, units, initial conditions, and meaningful distinctions, using
   canonical Concept definitions. State
   what changes and what must remain unchanged. A shared person or resource ID
   does not make all of its properties shared between capabilities.
3. **Make actions implementable from the description.** Identify actors, inputs,
   conditions, effects, outputs, and observable errors. Specify relevant retries,
   concurrent actions, ordering, restart behavior, and time boundaries. Distinguish
   permitted transitions from obligations to eventually make progress.
4. **Describe composition explicitly.** Give an interaction its own Requirement
   when it needs a stable identity. Name the initiating action or request,
   conditions, receiving capability actions, and observable consequences. Define
   relevant partial failures and consistency guarantees. Keep a readable overview
   when several obligations jointly determine an end-to-end flow.
5. **Preserve external contracts precisely.** Document the agreed compatibility
   surface: request and response forms, command grammar, events, error categories
   and codes, units, default values, normalization, ordering, and durable formats
   where relevant. Exact field names or bytes can be necessary even though the
   internal implementation remains open.
6. **Separate control from reliance.** Explain what the software observes and
   controls, and what an external actor or dependency must supply. Give an
   Assumption its basis, limits, and impact on the promised behavior. Put an
   assumption-dependent guarantee in a Requirement so the dependency is queryable.
7. **Use examples to discover and explain rules.** A short story can explain how
   an activity delivers its purpose. Test generalizations with counterexamples
   and boundary cases, then state the resulting obligation generally. A handful
   of happy paths does not define all admissible behavior.
8. **Keep one authoritative home at useful granularity.** Local state and action
   rules normally stay in the capability. Extract Requirements for independent
   revision, rationale, refinement, assumptions, or cross-capability scope. Link
   instead of duplicating obligations. Do not make every action or sentence a node.
9. **Distinguish decisions, gaps, and freedom.** Explain significant policy
   choices in Decisions addressing Requirements; keep alternatives in their
   rationale. Mark unresolved questions explicitly. When a choice
   is deliberately left to the implementer, state the conditions all choices must
   preserve. Silence does not make a product decision optional.
10. **Reconcile the current specification.** Read relevant incoming and outgoing
    relationships before revising a commitment. Update affected definitions,
    obligations, assumptions, and explanations together. Check meaning as well as
    structure; resolve affected contradictions before relying on the revision for
    implementation. Existing unrelated open work can remain visible.

## Choosing the level of detail

Describe behavior with domain language and externally observable effects. Keep
frameworks, class names, handler decomposition, database tables, query plans,
queues, and algorithms out of normative statements unless the user has made a
particular choice part of the compatibility boundary or an accepted Decision.

For example, replace "the handler uses an UPSERT into project_members" with
"granting membership twice leaves exactly one membership for that person and
project." Preserve an externally consumed database layout or export format when
it really is an interface; do not hide required compatibility behind abstraction.

The test is whether an implementer could use a different internal design while
still knowing exactly which behavior must be preserved. Specify abstract durable
state and recovery guarantees when they matter, without prescribing storage.

## Complete worked example

Read the [message inbox specification](example/specs/README.md) for a small,
fully linked example: an introduction, canonical Concepts, two capabilities,
composition and replay Requirements, a trust Assumption, a bounded Decision,
and complete operation schemas. The example's concrete policies are illustrative,
not default obligations for other applications.

Validate it with `intent --root PATH/TO/intent-specs/references/example/specs validate`.
Meta-schema and graph checks do not execute the example or prove its behavior.

## Review before relying on the specification

Check that every material obligation has a home, that linked descriptions agree,
and that a fresh implementer can identify initial state, actions, invariants,
external interfaces, failure behavior, and implementation freedom for the agreed
scope. Identify coverage limits and unresolved choices explicitly. Structural
validation can establish graph integrity, not these semantic conclusions.

Use the [narrative guide's separate reader tasks](narrative.md#review-from-distinct-perspectives)
for explanation and reconstruction. Record the capabilities and flows actually
sampled; a clear introduction to one flow is not evidence of whole-spec readability.
