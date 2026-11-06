# Executable conformance as an explicit extension

Identify when execution would resolve material uncertainty. Propose a bounded
extension if adapters, a new suite, or CI work are needed; proceed when that work
is authorized. Reconstruction itself produces specs, contracts, and an honest
account of evidence. It does not routinely require Docker or a large test corpus.

## Start small

Run one representative end-to-end flow against the agreed original baseline
before scaling the corpus. Establish the necessary starting state and supported
actions. Record configuration, dependencies, observations, and limitations.
Choose an adapter that fits the application; containers are one option.

Keep three things distinct in cases and reports:

- Observed baseline behavior, with evidence.
- Agreed target behavior, linked to its owning specification.
- Intentional differences, distinguishing selected bug corrections from future
  policy changes. An expected difference must have an actual recorded decision.

Report expected differences separately from unexpected discrepancies. Internal
schema or fixture checks establish artifact consistency; only runs against the
application characterize the exercised behavior. Neither establishes all behavior.

## Make artifacts reproducible

- Prefer the project's existing check command and CI for useful specification
  validation, reference checks, and stable payload examples; integrate within the
  agreed scope. These checks establish artifact consistency, not source fidelity,
  intended behavior, or completeness. They do not replace either review gate.
- Declare the runtime and dependencies. A documented command should work without
  selecting an undocumented interpreter or inheriting an author's environment.
- Keep generators and their inputs in the repository, or use small maintained case
  files with shared fixtures. Essential sources must not remain only in `/tmp`.
- Integrate authorized checks into the actual CI entry point and applicable lint
  and formatting commands; verify they execute. Document commands beside the
  artifacts. Keep workflow guidance in the skill and `AGENTS.md` compact.

## Handoff and readiness

State which cases ran, against which baseline and configuration, and what remains
unverified. A passing subset does not justify a whole-application readiness claim.

For an eventual replacement, use a fresh implementation context supplied only the
reviewed specifications, contracts, and implementation-independent conformance
definitions. Keep source-aware investigation notes and baseline implementation
adapters out of that handoff. Ambiguities discovered there feed back into the
specification; implementing the replacement remains a separately authorized task.
