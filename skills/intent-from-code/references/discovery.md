# Discovery and interactive specification

## Establish the reconstruction boundary

Start from the user's named application and stated goal. Inspect enough of the
repository to ask informed questions. Resolve material ambiguity about:

- Which application or deployable is included, and which version or baseline.
- Who or what uses it, and which surrounding services remain outside it.
- Whether compatibility means the same workflows, wire interfaces, CLI behavior,
  persistent file formats, or some agreed subset.
- Which known behavior should change intentionally, and which must be preserved.
- Where the resulting specs belong and which existing intent is already accepted.

Use ordinary judgment for filenames and investigation order. Do not turn those
mechanical choices into an approval queue. If a product boundary is unresolved,
continue independent inspection but do not silently fix that boundary yourself.

## Investigate from externally meaningful behavior

Use the repository's navigation tools. Begin with entry points, user-facing
documentation, public contracts, existing specs, tests, and sample fixtures. Trace
representative operations far enough to understand their state changes, outcomes,
and failure behavior. Read implementation detail to discover behavior, then
translate it into the application's vocabulary.

Begin with one representative end-to-end flow and its domain invariants before
expanding the corpus. Trace it through the existing application; run existing
tests or a small controlled example where practical. Record which conclusions
come from source inspection and which were observed during execution. A large
internally consistent fixture set does not establish fidelity to the application.

When an interface lacks a solid definition, follow the
[interface discovery workflow](interfaces.md). Recover candidate contracts from
entry points, callers, validation, serialization, tests, and controlled observations.
Do not equate a generated schema or a few example payloads with an accepted,
complete interface. Take consequential uncertainties into the interview.

Look beyond exposed request handlers: background actions, scheduled work, imports,
exports, callbacks, hooks, configuration, recovery, and interactions with external
systems can change what users observe. Trace an action through its full lifecycle
and affected roles rather than treating one successful function call as the unit
of specification.

Run existing local tests or controlled examples where they help establish an
unclear behavior and fit the task's authorization. Prefer isolated fixtures for
experiments. Describe an experiment's limits; a tested example does not establish
a universal rule. Discovery does not authorize changing production state, fixing
application bugs, or contacting users or maintainers.

Do not mirror files, classes, services, tables, or internal layers as capability
boundaries. A single activity can span several modules, and one module can mix
unrelated activities. Look for a coherent purpose and independently explainable
behavior.

## Establish the domain before protocols

Identify the important domain things, actors, and neighboring systems. Explain
what each is, what it owns or supplies, and distinctions the behavior relies on.
Give their definitions canonical Concept files, and connect them in the entry
page with ordinary Markdown links. Apply the relevance gate to domain facts too;
do not invent authority, ownership, or lifecycle guarantees to fill an explanation.

For the Registry example, "supplies hardware IDs" does not explain that it is an
external hardware inventory, distinct from the authenticator's credentials and
enrollment permissions. Introduce those roles before query protocols and cleanup
rules. Interview the user about missing domain relationships before expanding
exception catalogs.

Use the shared narrative guide's unfamiliar-reader prompt. A reviewer who can
infer a model after searching every file has demonstrated a different ability
from a newcomer being taught it clearly by the intended reading path.

## Shared dependency audit

Audit shared behavior after tracing the first representative flow and before
freezing the handoff. Inspect the versions and effective configuration actually
used, including library defaults and wrappers. Review cross-operation effects:

| Dependency | Relevant semantics to trace |
| --- | --- |
| Parsing | Accepted forms, normalization, duplicate values, units, and boundary/error behavior |
| Cryptography | Configured signing and verification behavior, accepted key/credential forms, validation defaults, and failures |
| Configuration | Precedence, defaults, missing values, conversions, and startup/reload behavior |
| Persistence | Encoding, durable identities, constraints, atomicity, migrations, and restart compatibility |

Keep one cross-operation map in the investigation record and revisit affected
operations when a shared default changes an interpretation. Apply the relevance
gate to the consequences; preserve required semantics, not a library choice merely
because the original uses it. Unknown effects on security or durable data require
investigation rather than being dismissed as incidental.

## Relevance gate before obligations

Before creating or tightening a binding constraint, identify its grounding and
the concrete consequence of changing it. A public contract, security guarantee,
durable-data dependency within the agreed scope, known consumer, or actual user
Decision can justify it. Record the evidence and rationale in the investigation
record for each consequential constraint or coherent group.

| Observation | Relevance assessment |
| --- | --- |
| An authorization response field controls a client's next action | Preserve the established field and semantics; omission changes the client contract |
| An ordinary logging counter has no established consumer or user Decision | Keep it as evidence; do not require its presence or an exact counting formula |
| A diagnostic format is parsed by an existing integration | Preserve the consumed format where that compatibility is in scope |
| A parser default changes credential acceptance or required stored-data compatibility | Trace its effect and ground the required semantics before drafting a constraint |

Observability and precision alone do not establish relevance. Exact parser quirks,
formatting, and diagnostic fields need a compatibility rationale. Investigate
uncertain dependencies; bring material policy choices to the user. Do not invent
a consumer or guarantee to justify an interesting implementation detail. A change
within explicitly delegated freedom is not a compatibility defect.

## Keep evidence and intent distinguishable

For material findings, record their epistemic status in the investigation notes:

| Status | Meaning | Next use |
| --- | --- | --- |
| Observed | Supported by a code path, test, interface definition, or controlled run | A grounded draft candidate; identify context and limitations |
| Inferred | A plausible generalization, purpose, or interpretation | Challenge with evidence and the interview |
| Decided | A material policy or interpretation actually supplied or resolved by the user | Encode the accepted commitment and useful rationale |
| Open | Missing, conflicting, or inaccessible evidence or a pending decision | Ask, investigate, or mark explicitly outside the agreed scope |

These are working-note labels, not new entity types or YAML fields. A user can
decide to preserve an observed contract, replace it, or delegate a choice. Do not
equate confidence in an observation with agreement that it should be normative.

Separately classify what each consequential observation represents:

| Role | Treatment |
| --- | --- |
| External contract | Identify the boundary and compatibility evidence; preserve established commitments unless explicitly revised |
| Intended behavioral guarantee | Identify the accepted obligation, scope, and assumptions; distinguish it from an inferred intention |
| Implementation mechanism | Explain the behavior it supports without prescribing the mechanism unless compatibility requires it |
| Suspected defect | Record evidence and competing interpretations; do not silently preserve or repair it in the target specification |

These roles are independent of evidence status. A mechanism can be observed with
certainty while its intended guarantee remains open. A suspected defect may also
affect an established contract; record that conflict rather than forcing a single
label. Observability alone does not make a mechanism or suspected defect a
requirement.

Before escalating a counterexample, establish the relevant kinds of object, their
creation paths, and whether their kinds or states can change. Supply a reachable
starting state and a supported action sequence, or an explicitly in-scope failure
or adversarial condition. An arbitrary database mutation does not establish a
supported workflow. Uncertain reachability is a domain-model question first.

When interpretations would produce materially different replacement behavior,
apply the relevance gate, then present the
concrete input or interleaving and its alternative outcomes to the user. Record
the selected guarantee precisely. Do not strengthen a narrow invariant into a
broader concurrency or consistency guarantee without an explicit decision. For
example, retiring an old credential path does not by itself specify which
overlapping authentication attempts must succeed or fail, or establish
linearizability across all credential operations. Specify those outcomes only
when grounded in an accepted contract or resolved through the interview.

Keep source paths, line references, and experiment results in these notes where
they help audit a finding. The normative specification must stand on its own;
"behaves like handler X" or "see this test" is not an adequate rule. Existing
tests are evidence, not a substitute for explaining the behavior they exercise.

## Conduct the interview around concrete choices

Capture consequential chosen approaches in Decision files under `decisions/`,
using `addresses` to attach them to Requirements. For example, a selected replay
log limit belongs in a Decision with its actual rationale and accepted limits.
No special compromise relationship is needed. Keep raw observations and interview
history in the investigation record; do not turn every clarification or internal
mechanism into a Decision or force it to generate additional Requirements.

Present a concise behavioral finding, explain the consequential uncertainty, and
ask a focused question. For example:

> The retry path accepts the same request identifier twice, and the tests expect
> one order. The notification path can still send two emails. Should the contract
> guarantee one order only, or should the notification also be deduplicated?

This question distinguishes an observed invariant from an unconfirmed global
guarantee. It does not ask the user to explain internal helper functions.

Investigate related paths, then group consequential choices into a coherent
interview round. Keep the questions small and connected; avoid repeatedly
interrupting the user with speculative edge cases from the same unsettled model.

For each important activity, explore:

- The purpose, relevant actors, and vocabulary.
- Initial state, valid actions, conditions, and outcomes.
- What must never happen and what must eventually happen.
- Which boundaries must remain compatible and which details are flexible.
- Failure and counterexamples that could invalidate the proposed rule.
- What the software controls versus what it relies on externally.

Use one representative flow to make the model tangible, then vary it. Ask how
retries, missing information, different actors, partial failures, and competing
actions affect the outcome. Generalize the answers into capabilities and
Requirements instead of retaining a large scenario catalog as the specification.

Let the user's answers steer subsequent exploration. Summarize consequential
decisions and the next uncertainty; avoid repeatedly presenting the entire model.
If input is asynchronous, investigate independent paths while waiting. Elapsed
time is not an answer. If the user cannot answer, retain the gap or negotiate an
explicit limit to the target scope.

Return to the dialogue as evidence, drafts, and review findings evolve. After an
answer changes a guarantee, trace its effects on related operations and bring
back any newly exposed choice with a concrete example. Persist until material
questions are resolved or the user explicitly defers or limits the work. A
deferred question remains a gap for its affected scope. Avoid re-asking settled
questions or inventing questions merely to prolong the interview.

## Write while understanding develops

Write the entry page and entities as the application's current intended behavior.
Keep reconstruction provenance, review milestones, and readiness assessments in
the investigation record outside the specification root.

After a coherent part of the interview, draft or revise its entities using the
base skill. Do not wait for every question in the application to be answered
before making the understanding inspectable. Conversely, do not create a complete
normative graph from inferred decisions before the interview has occurred.

Reconcile newly discovered interactions with existing files. Extract cross-cutting
invariants as Requirements with all relevant `specifies` targets. Describe chosen
composition in prose and explain the assumptions behind guarantees. Keep exact
external names, values, and structures where compatibility requires them.

When behavior is accidental or contradictory, bring it to the user. The source
need not become the target specification in every detail. Record intentional
differences from the baseline in the investigation record; write the agreed target
behavior directly in the canonical entities. Reconstruction bootstraps that living
specification. Subsequent development revises accepted intent before changing code.

## Preserve continuity

Keep the compatibility matrix and a compact investigation record outside the
specification root (normally `specs/`), using the repository's established
documentation location or a file such as
`docs/spec-discovery.md`. Include:

- Agreed scope, baseline, compatibility, and exclusions.
- The current activity/interface inventory and proposed entity IDs.
- The [compatibility matrix](coverage.md#compatibility-matrix), including the
  disposition and target-specification location of consequential distinctions.
- Evidence for consequential findings and actual interview decisions.
- Open questions, conflicts, and the current interview focus.
- Coverage status, review rounds and their material findings, corrections and
  follow-up checks, and validation results, including unavailable tools.

Maintain one authoritative current view of scope, decisions, coverage, blockers,
and checks performed. Update stale tables and completion claims when findings
change. Keep the chronological journal separate or below that current view;
historical notes must not compete with it as the current status.

Reference authoritative entity IDs instead of duplicating their requirements.
The record supports the process; it is not an extra source of binding policy.
On resumption, read it and inspect the current linked specs before asking resolved
questions again. Existing specifications and actual decision records are inputs
to reconciliation. Preserve accepted commitments unless explicitly revised.
Missing specification files do not invalidate recorded decisions: recover their
commitments into the current artifacts. Historical completion claims do not
substitute for inspecting those artifacts. Report substantive departures from an
earlier baseline, including intentional changes and remaining reconciliation gaps.

## Readiness review

Use the coverage reference to review the whole agreed boundary. Then reason from
the specs alone: could an implementer enumerate the actions and interface
contracts, construct the initial abstract state, preserve the invariants, and
handle required failures without asking what the original code does?
Keep the source-informed fidelity/relevance conclusion separate from the
independent reconstruction result. Apply the materiality gate before reopening
the handoff for another observed difference.

Turn each substantive remaining ambiguity into a focused interview question.
An unavailable dependency or inaccessible subsystem with unknown in-scope effects
is a coverage gap, not evidence that it has no behavior. Completion requires material gaps to be resolved,
deliberately delegated within explicit constraints, or excluded by the agreed
scope. The conclusion is reconstruction sufficiency for that scope, not a proof
of exhaustive correctness for every conceivable environment.

Report evidence separately: structural consistency, source-based characterization,
actual execution against the original, and fresh-context reconstruction review.
State the scope and limits of each, including unavailable or unperformed checks.
The [independent reconstruction completion gate](coverage.md#mandatory-independent-reconstruction-check)
is mandatory before claiming reconstruction sufficiency. Record its evidence in
the current status. If it cannot run, use **reviewed specification candidate**,
name the missing check, and leave the gate unmet. Case counts and repeated author
reviews alone do not establish practical readiness.
