# Reconstruction coverage review

Use this as an investigation guide, not a questionnaire to present all at once.
Select the areas relevant to the application and record why others are outside
the agreed boundary. Read evidence first; interview the user about the meaning,
conflicting cases, and consequential choices it leaves unresolved.

## Compatibility matrix

Before drafting an external operation, establish its compatibility matrix in the
investigation record outside the entity root. Start with the known evidence and
explicit gaps; extend it during analysis and the interview rather than waiting
for the whole application to be understood. Reuse an existing coverage record.

For each relevant operation, record inputs, outputs, errors, state effects, ordering,
retries, concurrency, and configuration dependencies. Mark a facet as unknown or
inapplicable with a reason instead of silently leaving it out. Distinguish
omitted, null, empty, malformed, unknown, and duplicate values where relevant to
the agreed boundary. Investigate permissive parsing and normalization as well as
rejection rules; apply the relevance gate before making observed quirks binding.

Use a row per consequential distinction or related set of cases, with enough
context to identify different outcomes. This compact layout is a starting point;
equivalent records are fine:

| Operation / case | Observed outcome and evidence | Role / evidence status | Disposition and decision | Target entity / contract and review status |
| --- | --- | --- | --- | --- |

Use the discovery reference's roles, evidence statuses, and relevance gate. For
each material distinction, record its grounding and preserve it, intentionally
change it by a recorded Decision, or explicitly exclude it with a reason. Reducing
the agreed compatibility boundary requires a scope decision. Incidental observations
can remain investigation evidence without becoming obligations. Uncertain effects
on an in-scope guarantee remain open for investigation. Delegated choices identify
the constraints every outcome must preserve. Do not drop relevant distinctions
merely to shorten the specification or require incidental ones merely for fidelity.

Link rows to authoritative entity IDs and contract locations, rather than copying
normative obligations into the record. Track each discovered public surface and
material background activity, including interactions between operations. Use
factual review states such as explored, needs interview, drafted, and reconciled.
A directory being read or a test passing does not establish coverage. Newly
discovered behavior extends the inventory even if the first capability map
omitted it. The matrix is an investigation and review aid, not a new Intent
entity type or scenario specification format.

## Purpose, actors, and state

- What outcomes does the application provide, and to whom?
- Which identities, resources, relationships, quantities, and lifecycle states are
  meaningful to behavior? What distinguishes an account, a person, and an actor?
- What is true initially? What state survives restart, and what is intentionally
  transient? What creates, changes, expires, or removes each kind of state?
- What are the valid actions and their inputs, preconditions, effects, outputs,
  and relevant unchanged state?
- Which object kinds are distinct, how are they created, and can their kind change?
  Can each proposed counterexample start from a reachable state and proceed through
  supported actions or explicitly in-scope failure/adversarial conditions?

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

## Materiality gate for findings and completion

Assess findings before treating them as blockers or reopening a handoff. Identify:

- The affected contract, guarantee, durable-state dependency, consumer, or actual
  user Decision, with its spec location and grounding.
- A reachable input or action sequence and the concrete consequence of the gap.
- Why that consequence falls outside deliberately delegated implementation freedom.

Missing authorization-result fields, altered access decisions, or incompatible
durable data can block required behavior. Different log counters or diagnostic
wording do not block reconstruction without an established dependency or Decision.
Two implementations producing different observable results is insufficient alone.

A source-isolated reader may correctly flag ambiguity in an unnecessarily strict
written rule. The author must recheck that rule's relevance before adding precision.
Remove or relax unsupported agent-added obligations; reconcile changes to accepted
contracts and user Decisions with the user. Do not silently discard uncertain
security or data effects as incidental.

Completion requires sufficiently specified required workflows, security guarantees,
interfaces, durable-state compatibility, and accepted Decisions, with both review
gates satisfied. Classify remaining observations explicitly in the investigation
record. A new incidental difference triggers relevance assessment; only a material
gap or change reopens the affected scope and its reconstruction check.

## Review rounds

Review each coherent draft, then review complete flows and the combined scope.
The source-informed review checks fidelity to relevant behavior and challenges
unnecessary constraints as actively as omissions. The source-isolated check tests
two perspectives separately: newcomer understanding in reading order, then
reconstruction from the complete specification. A definition existing somewhere
does not prove it was introduced before use. Successful inference cannot clear a
failed explanation review. Use the shared narrative guide's concrete reader task.
A reader's PASS proves neither source fidelity nor the relevance of each obligation;
record these review conclusions separately.
Use successive rounds to challenge the current artifacts from different angles:
source and contract evidence against the specs, reconstruction from the specs
alone, and counterexamples involving failures, boundaries, and competing actions.
Do not limit later rounds to confirming fixes from the first review; keep looking
for missing obligations and unsupported constraints.

For each material finding, investigate its cause, take unresolved behavioral
choices back to the user, revise the affected entities and contracts, and
re-review the changed behavior and its interactions. Repeat as needed. Record
each round's scope, material findings, disposition, and follow-up review in the
existing investigation record; a round count alone is not evidence of coverage.

There is no fixed number of sufficient rounds. Before declaring completion, run
a fresh review against the revised artifacts covering the whole agreed scope.
It must yield no new material discrepancies, and previous findings must be
resolved or explicitly delegated or excluded within the agreed boundary. Apply
the reconstruction test below as part of that review. Triage new findings through
the materiality gate before continuing the cycle. If user input or evidence remains
unavailable, preserve and report the gap rather than treating repeated reviews as
a substitute for it.

## Mandatory independent reconstruction check

Run this after reconciling the draft and before claiming reconstruction
sufficiency. A general document review or another pass by the author does not
satisfy the gate.

1. **Freeze the input.** Identify the artifact revision using a commit or file
   hashes. Supply the current entry page, entities, contracts, and any relevant
   implementation-independent conformance definitions in an artifact-only directory
   or equivalent isolated handoff.
2. **Use a genuinely fresh context.** Start a new agent or thread without inherited
   conversation history. Initially give it the entry page and one capability,
   allowing their explicit definition/context links, and the newcomer task from
   the shared narrative guide. Do not preload the full corpus. Require first-use
   locations, cited definitions, missing introductions, and assumptions/inferences,
   then an explanation of actors, responsibilities, and one ordinary flow.
   Exclude original code, source-bearing discovery notes, baseline implementation
   adapters, expected answers, and the author's suspected conclusions. Asking a
   source-aware agent to ignore what it knows is not a fresh-context check.
3. **Require concrete reconstruction separately.** After newcomer findings are
   recorded, provide the full handoff. The same fresh reviewer can perform these
   phases in order; if it already knows the corpus, use a new context for the
   newcomer task. Have it derive a representative end-to-end
   flow across capabilities: inputs, initial state, state changes, outputs, failures,
   and boundary cases. Require concrete permitted outcomes and supporting spec
   references. It must identify missing rules and ambiguities rather than fill
   them with guesses. The default deliverable is a written behavioral reconstruction;
   building or executing a replacement remains an explicit scope extension.
4. **Compare independently derived behavior.** The source-aware author compares
   the returned reconstruction with the agreed intent and compatibility evidence,
   including attached Decisions and accepted limits. Apply the materiality gate:
   a written ambiguity may expose an unjustified obligation rather than a missing
   implementation constraint. Investigate material discrepancies, interview the
   user about consequential choices, and correct the authoritative files.
   Address missing introductions by improving definitions, context, and reading
   order; do not invent more behavioral constraints. A newcomer-understanding
   finding remains open even if the implementation can be inferred correctly.
   After material corrections, repeat the affected exercise in a fresh context
   against the revised artifacts.
5. **Record the evidence.** In the existing investigation record, keep the artifact
   revision, reviewer/context identity, task and covered flows, returned findings,
   author's comparison, resolutions, and any follow-up check. Keep separate outcomes
   for source fidelity/relevance, newcomer understanding, and full-corpus
   reconstruction. Record a no-findings
   result explicitly; neither a bare "reviewed" label nor case counts suffice.

The gate passes only when both reader tasks have run against the current material
intent and their material findings, including missing domain introductions, are
resolved. If a fresh context cannot be obtained,
report **reviewed specification candidate** and identify the missing check. Keep
the gate unmet in the current status; do not claim reconstruction sufficiency.

## Final reconstruction test

Reconcile every compatibility-matrix row against the actual written files. A link
to an entity alone is insufficient: read its obligations and applicable schema
entrypoint and confirm the recorded distinction is expressed there, or has an
accounted-for change or exclusion. Review representative boundary cases, failure
ordering, overlapping operations, and ambiguous outcomes as well as successful
flows. For the agreed scope:

1. Every material capability, public contract, and background effect has a home.
   Domain Concepts have canonical definitions; the entry page connects them and
   capabilities introduce their roles before relying on them.
2. Initial state, actions, invariants, compositions, and failure behavior are
   sufficiently specified to distinguish acceptable from unacceptable outcomes.
3. Exact compatibility details are available without consulting original handlers,
   database tables, or tests. Contract documents cover the relevant operations,
   payloads, success and failure responses, and references. Examples clarify rather
   than hide missing rules. Each schema has a defined role and validation
   entrypoint; definition libraries are not mistaken for operation validators.
   Record which contract checks were actually performed.
4. Observed behavior, intentional deviations, and deliberate implementation freedom
   have been resolved into a coherent target with actual user participation.
   Consequential chosen approaches have Decision files addressing Requirements;
   their rationale and accepted limits are explicit, and observations alone have
   not been promoted into binding choices.
5. Material conflicts and questions are resolved, delegated with constraints, or
   explicitly outside the agreed scope. Unknown behavior is not silently excluded.
6. Typed relationships and ordinary links are structurally checked where a compatible
   CLI is available, and any unavailable or failing checks are reported accurately.
7. Review in both directions: the matrix reveals omitted obligations, and each
   consequential constraint in the written artifacts has contract evidence or an
   actual decision behind it. Do not require exact serialization bytes, policy
   formatting, log messages, internal retry counts, or storage quirks unless their
   compatibility significance is established. Do not generalize a narrow security
   invariant into a stronger concurrency guarantee without a decision.
   Source-informed review has challenged the relevance of added obligations;
   remaining incidental observations are classified without constraining the replacement.
8. The mandatory independent reconstruction check has run, its evidence is
   recorded, and its material findings are resolved against the current artifacts.

If an item fails, continue the relevant investigation or interview branch. Do not
call the specification complete merely because every known file has been read,
every interview topic has been mentioned, or graph validation exits successfully.
Structural validation is necessary when available, but does not establish this
behavioral reconciliation. Report unresolved rows and substantive departures from
the earlier accepted baseline when describing the covered scope.
