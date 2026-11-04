# Reconstruction coverage review

Use this as an investigation guide, not a questionnaire to present all at once.
Select the areas relevant to the application and record why others are outside
the agreed boundary. Read evidence first; interview the user about the meaning,
conflicting cases, and consequential choices it leaves unresolved.

## Coverage record

Maintain a compact table outside the entity root when the task spans several
activities or turns:

| Surface or activity | Evidence inspected | Capability / Requirement IDs | User decisions or open questions | Coverage |
| --- | --- | --- | --- | --- |

Use factual labels such as explored, needs interview, drafted, reviewed, or
explicitly excluded. Track each discovered public surface and material background
activity. A directory being read or a test passing does not establish coverage.
Newly discovered behavior extends the inventory rather than disappearing because
the first proposed capability map omitted it.

## Purpose, actors, and state

- What outcomes does the application provide, and to whom?
- Which identities, resources, relationships, quantities, and lifecycle states are
  meaningful to behavior? What distinguishes an account, a person, and an actor?
- What is true initially? What state survives restart, and what is intentionally
  transient? What creates, changes, expires, or removes each kind of state?
- What are the valid actions and their inputs, preconditions, effects, outputs,
  and relevant unchanged state?

Express this as abstract domain state and behavior. Database schemas and caches
can reveal the answers, but their incidental representation is not the contract.

## Invariants and progress

- What must always hold: uniqueness, conservation, ownership, separation of tenants,
  limits, valid transitions, referential consistency, or ordering constraints?
- What must eventually happen, and within which conditions or meaningful bounds?
- Which obligations span capabilities? What evidence and assumptions are needed
  for their joint fulfillment?
- Can an interaction preserve each local rule while violating a global rule?

Write invariants as Requirements with appropriate scope. Do not add an Invariant
entity type or assume that typed links prove the property.

## External interfaces and compatibility

Use [interface discovery and contracts](interfaces.md) to infer missing or partial
definitions and choose a machine-readable representation where appropriate.

For each relevant boundary, specify enough for an independent client or adapter:

| Boundary | Contract details to investigate |
| --- | --- |
| CLI | Command and flag grammar, positional arguments, defaults, environment precedence, stdin, stdout/stderr, exit codes, working-directory and path behavior |
| HTTP or RPC | Operations, routes or method names, authentication, request and response shapes, field constraints and omission/null semantics, statuses, stable errors, pagination and ordering |
| Messages, events, webhooks | Triggers, payloads, identities, sequencing, duplication, acknowledgement, retry and delivery guarantees |
| Import/export and public files | Names, encoding, schema, versioning, normalization, round-trip behavior, compatibility and error handling |
| UI workflows | Actors, available actions, navigation and visibility conditions, displayed information, validation, feedback, and resulting state; exact visual details only when in scope |
| Dependencies | What is requested or supplied, observable failures, limits, authentication roles, and assumptions about the surrounding system |

Preserve exact names, values, and wire formats when they are compatibility
requirements. Avoid replacing them with "usual API behavior." An external contract
can be a detailed schema without specifying the application's internal layout.

## Failure and competing actions

- What happens on invalid, missing, duplicate, unauthorized, or stale inputs?
- Which effects can occur before a failure is reported? What remains durable?
- What can be retried, how are duplicates recognized, and which effects are
  idempotent? Distinguish business effects from notifications and other follow-ups.
- What ordering or atomicity is required when multiple capabilities interact?
- What happens when operations race, a connection drops, or the process restarts?
- Are timeout, cancellation, expiry, and partial completion distinct outcomes?

Specify externally relevant guarantees. Do not prescribe a transaction manager,
lock, queue, or retry library unless it is itself an agreed external constraint.

## Permissions, data, and lifecycle

- Who can perform each action and see each result? How are authorization and
  identity established, and what happens when access changes?
- Which data must remain isolated? What may be retained, exported, or deleted,
  and what happens to related state after deletion?
- Which clocks, time zones, expiry boundaries, capacity limits, or normalization
  rules affect outcomes?
- What is the behavior on startup, shutdown, recovery, and relevant configuration
  changes? Which background tasks or schedules affect user-visible state?

Ask about requirements grounded in this application; do not invent organizational
policies or regulatory obligations absent from the request and evidence.

## Quality, assumptions, and deliberate freedom

- Which performance, recoverability, availability, accessibility, or interoperability
  properties are part of the intended outcome? What observable criterion applies?
- What conditions are supplied by the environment, and what is the basis for
  relying on them? What changes if they fail?
- Which choices are intentionally left open? Can a different implementation still
  determine the constraints that every allowed choice must preserve?

Do not manufacture numerical targets where none are established. Surface material
uncertainty and resolve it through the interview or an explicit scope decision.

## Final reconstruction test

Review each inventory entry against the written files. For the agreed scope:

1. Every material capability, public contract, and background effect has a home.
2. Initial state, actions, invariants, compositions, and failure behavior are
   sufficiently specified to distinguish acceptable from unacceptable outcomes.
3. Exact compatibility details are available without consulting original handlers,
   database tables, or tests. Contract documents cover the relevant operations,
   payloads, success and failure responses, and references. Examples clarify rather
   than hide missing rules; record which contract checks were actually performed.
4. Observed behavior, intentional deviations, and deliberate implementation freedom
   have been resolved into a coherent target with actual user participation.
5. Material conflicts and questions are resolved, delegated with constraints, or
   explicitly outside the agreed scope. Unknown behavior is not silently excluded.
6. Typed relationships and ordinary links are structurally checked where a compatible
   CLI is available, and any unavailable or failing checks are reported accurately.

If an item fails, continue the relevant investigation or interview branch. Do not
call the specification complete merely because every known file has been read,
every interview topic has been mentioned, or graph validation exits successfully.
