# Mermaid diagrams in specifications

Human readability is a specification deliverable. Default to diagrams for
nontrivial interactions, lifecycles, and decisions, rather than waiting for the
user to request them. Skip diagrams that add less clarity than compact text;
there is no diagram quota or requirement for one in every entity.

Store the editable source in a closed `mermaid` fence in the owning entity's
Markdown body. Use standalone, unquoted fences outside list containers so the
CLI's small scanner can check them. Keep local lifecycle views with the Capability, and views of
cross-capability interactions with their governing Requirement. Avoid a separate
diagram copy that must be maintained alongside the specification.

## Choose the view

| View | Useful question |
| --- | --- |
| Sequence diagram | Which actors and capabilities interact, through which actions, and with what ordering and responses? |
| State diagram | Which lifecycle transitions are permitted, and under which conditions? |
| Flowchart | Which decisions lead to which observable outcomes? |
| Entity relationship or class diagram | Which domain identities and relationships are needed to explain behavior? |

Prefer sequence diagrams for interactions. Other Mermaid diagram types are welcome
when they answer a specific specification question. Keep every view at the domain
or external-interface level: a class diagram need not prescribe program classes,
and an entity relationship diagram need not prescribe database tables. A finite
state diagram may show a useful lifecycle abstraction without describing every
value in a Capability's abstract state.

## Author and review

- During drafting, identify the flows, lifecycle transitions, or decisions a reader
  would otherwise have to assemble from several paragraphs or files. Give those
  a focused visual explanation; put an overview before detailed rules when useful.
- Introduce each diagram with a short statement of what it explains. Use concise
  labels and keep participants and branches readable. Split crowded diagrams;
  avoid restating every arrow in prose.
- Name participants with the specification's actors, capabilities, and external
  systems. Introduce unfamiliar domain roles before the diagram and link their
  canonical Concept definitions. Use established action names and terminology. Put ordinary
  Markdown links to the relevant entity files outside the fence; labels and arrows
  inside it are not graph references or typed relationships.
- Give each diagram a clear scope. Say whether it illustrates one scenario or
  states a general behavioral rule. A successful trace does not establish failure
  handling or every permitted interaction.
- In sequence diagrams, use `alt`/`else` for alternatives, `opt` for an optional
  interaction, `loop` for repetition, and `par` for parallel activity when the
  intended behavior calls for them. Avoid making independent work look obligatorily
  sequential. Define conditions, delivery, retries, atomicity, and failure
  guarantees explicitly in the surrounding specification; arrows alone do not
  establish those properties. See the [sequence syntax reference](https://mermaid.js.org/syntax/sequenceDiagram.html).
- Keep one focused interaction readable. Separate substantial failure or recovery
  flows when putting everything in one diagram obscures the decisions. Label
  unresolved behavior as an open question rather than drawing an invented answer.
- Reconcile prose and diagrams together when intent changes. Explain the normative
  trigger, conditions, obligations, and outcomes in prose where needed to make
  the behavior unambiguous. Resolve contradictions while authoring; do not silently
  choose one representation as the winner or duplicate an entire spec in diagrams.

During reconstruction, use a small diagram as an interview aid: walk through the
participants and messages with the user, challenge the happy path with a failure
or competing action, and capture the agreed general rules in the owning entities.
Observed implementation calls are evidence, not automatically required messages
in the intended interaction.

Before finishing, read the diagrams and surrounding text in narrative order.
Are the actors and terms introduced? Does each diagram explain how the behavior
fits together, and do its surrounding links lead naturally to the relevant rules?
Add missing explanations and preserve precise guarantees in compact text.

## Example

In `specs/requirements/admission.md`, use
`[Invitations](../capabilities/invitations.md)` and
`[Membership](../capabilities/membership.md)` in the surrounding prose. This is an
illustrative successful interaction after acceptance and grant both succeed;
it does not decide the partial-failure or atomicity policy:

```mermaid
sequenceDiagram
    actor Invitee
    participant Application
    participant Invitations
    participant Membership
    Invitee->>Application: Accept invitation
    Application->>Invitations: Accept
    Invitations-->>Application: Recipient and target
    Application->>Membership: Grant membership for recipient and target
    Membership-->>Application: Membership exists
    Application-->>Invitee: Acceptance completed
```

`Application` denotes the software boundary. The arrows show abstract actions,
not prescribed internal function calls or services. Record the actual interface
and any guarantees beyond this successful trace in the governing specification.

## Tooling boundary

Intent inspection commands return Mermaid source unchanged as part of entity
bodies. `intent serve` renders diagrams locally with Pele in the web reader,
keeping source available and showing rendering failures beside it. Labels and
arrows do not create graph edges. When a compatible CLI is available, run
`intent validate` after authoring or changing diagrams. It parses Mermaid fences
in entities and the entry page with the bundled Pele parser and reports located
syntax/model errors and unclosed fences. Unsupported types, resource limits, and
engine failures are explicitly unchecked failures, not successful validation.

These checks need no browser, Node runtime, server, or SVG rendering. A successful
check establishes parser acceptance, not behavioral correctness or consistency
with prose. Keep the narrative review separate and report the checks actually run.

Consult Mermaid's [state diagram](https://mermaid.js.org/syntax/stateDiagram.html),
[flowchart](https://mermaid.js.org/syntax/flowchart.html), and
[other diagram references](https://mermaid.js.org/intro/) for syntax as needed.
