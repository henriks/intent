# Model and authoring guidelines

## Files and identity

Use `specs/` for a new specification, or follow the project's agreed existing root.
Place one Markdown file per entity in a shallow folder for its type:
`capabilities/`, `requirements/`, `assumptions/`, or `decisions/`. Keep native interface files
in `contracts/` unless an established shared contract location is more useful.
Prefer descriptive lowercase filenames with hyphens where needed, such as
`membership.md` or `invitation-admission.md`.

For example:

```text
specs/
  README.md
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

Give a new reader a compact narrative: the application's purpose, actors, and main
flow; introduce its capabilities with contextual links in a useful reading order.
Use an overview diagram where it helps explain how the activities fit together.
Signpost important shared rules and assumptions. A generated entity inventory
does not replace this introduction.

Keep detailed obligations in their owning entities and link to them. Maintain the
entry page as the model evolves; review the reading path from it before finishing.
It has no typed relationships and does not replace a top-level Capability.

Use readable IDs, commonly `CAP-...`, `REQ-...`, `ASM-...`, and `DEC-...`; the explicit type,
not the prefix, determines meaning. Folders provide browsing locality only.

## Entities

| Type | Responsibility | Useful body sections |
| --- | --- | --- |
| `capability` | A coherent activity with a purpose and an abstract behavioral model | Purpose, State, Actions; a short Example where helpful |
| `requirement` | An intended outcome, constraint, or invariant | Statement, Rationale; relevant interface contract or open questions |
| `assumption` | A condition relied upon about the surrounding environment | Statement, Basis, Limits |
| `decision` | A chosen approach to addressing one or more Requirements | Choice, Rationale, Limits |

A capability is a state-machine description in the broad sense. State can contain
sets, relationships, identities, quantities, and time-related facts; it need not be
a small diagram of named lifecycle states. It includes the model needed to
explain its actions. Shared terms can be defined there and linked elsewhere.
There is no separate domain-term entity in the initial ontology.

Goals and invariants are Requirements at different scopes. Decisions have their
own identities and explain chosen approaches, including accepted limits and
trade-offs. They need not produce further Requirements. Scenarios remain examples.
Do not expand the ontology simply to classify more prose.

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
and keeps their source available. `intent validate` does not check Mermaid syntax
or extract participants and arrows into the specification graph.

## Writing rules

Prefer compact text over long-form prose: short paragraphs, precise action
descriptions, and lists or tables for parallel facts. Lead with purpose and the
behavior a reader needs to understand. Use diagrams to make structure visible;
keep exact conditions, guarantees, and errors explicit. Avoid repeating the same
explanation in an overview, diagram caption, and rule.

1. **Give capabilities a coherent purpose and local behavior.** Describe the
   benefit and the activity that provides it. A reader should understand the
   local outcomes without reading all product-specific interactions. Split
   activities when unrelated purposes pull their rules in different directions.
   Aggregate capabilities may explain how constituent activities fit together.
2. **Include the model the behavior needs.** Define identities, relevant
   relationships, units, initial conditions, and meaningful distinctions. State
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

## Small example

The following two capabilities have local meaning independent of their
application-specific composition.

`specs/capabilities/invitations.md`:

```markdown
---
id: CAP-invitations
type: capability
title: Invitations
---

## Purpose

Let a named recipient accept or decline an offer to participate in a target.

## State

Each invitation identifies its inviter, recipient, and target, and is open,
accepted, declined, or withdrawn. Initially there are no invitations.

## Actions

### Accept

An actor matching the recipient can accept an open invitation. It becomes
accepted and returns the recipient and target. Other invitations are unchanged.
A closed invitation cannot be newly accepted.

For project invitations, [admission](../requirements/admission.md) defines how
acceptance leads to membership.
```

`specs/capabilities/membership.md`:

```markdown
---
id: CAP-membership
type: capability
title: Membership
---

## Purpose

Track which people belong to each project.

## State

A set of person-project memberships, initially empty.

## Actions

### Grant

Given a person and project identity, ensure their membership exists. Repeating
the operation has no additional effect. Other memberships are unchanged.

[Invitation admission](../requirements/admission.md) governs when accepting a
project invitation must grant membership.
```

`specs/requirements/admission.md`:

```markdown
---
id: REQ-admission
type: requirement
title: Acceptance admits the invitee
specifies: [CAP-invitations, CAP-membership]
---

## Statement

For invitations whose targets are projects, a successful acceptance must grant
the returned recipient membership in the target project through
[Membership's Grant action](../capabilities/membership.md#grant).

## Open questions

What may a caller observe if acceptance succeeds but granting membership fails?
```

This is a format and composition example, not a complete application. The open
question is a real specification gap. Other invitation actions and external
contracts must also be specified before claiming the activity is complete.

## Review before relying on the specification

Check that every material obligation has a home, that linked descriptions agree,
and that a fresh implementer can identify initial state, actions, invariants,
external interfaces, failure behavior, and implementation freedom for the agreed
scope. Identify coverage limits and unresolved choices explicitly. Structural
validation can establish graph integrity, not these semantic conclusions.

Read from the entry page as a person new to the application. Introduce purpose,
actors, and terms before using them; explain how capabilities fit into the main
flow before presenting local details. Each link should explain why the reader
would follow it. Check that prose and diagrams connect actions to their governing
Requirements and Decisions without making the reader assemble the story from
disconnected files. Remove repetition and unexplained jumps in context.
