## Intent Tooling

This project uses the `intent` CLI as a local API for structured product and feature intent. Treat it as the preferred interface for reading and updating intent artifacts.

### What intent is for

Use intent artifacts to:
- understand why a change exists before coding
- discover the intended behavior, domain concepts, and risky invariants
- co-plan new work with the user when intent is missing or incomplete
- create or update intent artifacts alongside implementation work

Intent artifacts live under `.intent/` and are one-file-per-artifact Markdown documents with YAML front matter.

### Agent workflow

For any non-trivial feature or behavior change:

1. Inspect intent first.
   - Use `intent search`, `intent list`, `intent get`, `intent refs`, `intent backlinks`, `intent impact`, `intent trace`, and `intent verify`.
   - Summarize the current feature intent to the user before coding when it materially affects scope.

2. If intent is missing or underspecified, plan it with the user.
   - Propose the smallest useful set of artifacts to add or update.
   - Typical set:
     - `Feature` for outcome and scope
     - `Concept` for important domain terms
     - `Scenario` for expected behavior examples
     - `Note` for local design rationale
     - `Invariant` only for risky or critical truths

3. Prefer the CLI over raw front matter editing.
   - Use `intent new`, `intent set-field`, `intent add-item`, `intent remove-item`, `intent set-body`, `intent rename-id`, and `intent supersede`.
   - Use raw file editing only for larger Markdown body changes or unusual bulk edits.

4. Validate after every mutation.
   - Run `intent validate <id>` after focused edits when possible.
   - Use `intent validate <id> --trace` when you need validation plus an explicit semantic trace in one step.
   - Run `intent validate` before finishing larger changes.
   - Prefer `--json` when you need machine-readable results.

5. Use intent artifacts during implementation.
   - Treat them as the current source of truth for outcome, scope, behavior examples, and domain vocabulary.
   - If implementation changes intent, update the intent artifacts in the same task.

### Important semantics

- The repository root for intent is `.intent/`, not `intent/`.
- If `.intent/` does not exist yet, create it first with `mkdir -p .intent`.
- Prefer `--json` for automation-facing reads and validation.
- Canonical ownership links are child-to-parent:
  - `Scenario.feature` is canonical
  - `Note.feature` is canonical
- Use semantic trace queries when raw refs are too low-level.
  - `intent trace <id>` answers questions like what specifies, constrains, or supersedes an artifact.
  - `intent verify <id>` shows invariant-to-scenario verification evidence.
- Treat `Feature.specified_by` and `Feature.notes` as convenience mirrors, not the source of truth.
  - Do not manually maintain those mirror fields unless there is a specific reason.
  - Prefer creating or updating `Scenario.feature` and `Note.feature`.
- Mutating commands support first-class rationale:
  - `--reason` for a short why
  - `--change-note` for a brief audit note
  - `--link <ID>` to associate the change with a Feature or Note
- Mutation rationale is recorded in `.intent/history.ndjson`.
  - Prefer supplying rationale on agent-authored changes when the reason would not be obvious from the field diff alone.

### Useful commands

Read and query:
- `intent list --json`
- `intent list --type feature --json`
- `intent search "<query>" --json`
- `intent get <ID> --json`
- `intent refs <ID> --json`
- `intent backlinks <ID> --json`
- `intent impact <ID> --json`
- `intent trace <ID> --json`
- `intent verify <ID> --json`
- `intent validate <ID> --json`
- `intent validate <ID> --trace --json`
- `intent validate --json`

Create:
- `intent new feature --id FEAT-... --title "..." --json`
- `intent new concept --id CON-... --title "..." --json`
- `intent new scenario --id SCN-... --feature FEAT-... --title "..." --json`
- `intent new note --id NOTE-... --feature FEAT-... --title "..." --json`
- `intent new invariant --id INV-... --title "..." --json`

Update:
- `intent set-field <ID> <field> <value> --validate --reason "..." --json`
- `intent add-item <ID> <field> <value> --validate --reason "..." --json`
- `intent remove-item <ID> <field> <value> --reason "..." --json`
- `intent set-body <ID> --from-file <path> --change-note "..." --json`

Refactor:
- `intent rename-id <old-id> <new-id> --reason "..." --json`
- `intent supersede <old-id> <new-id> --reason "..." --link FEAT-... --json`

### Typical artifact creation flow

Feature:
- `intent new feature --id FEAT-... --title "..."`
- `intent set-field FEAT-... outcome "..."`
- `intent add-item FEAT-... touches CON-...`

Scenario:
- `intent new scenario --id SCN-... --feature FEAT-... --title "..."`
- `intent add-item SCN-... given "..."`
- `intent add-item SCN-... when "..."`
- `intent add-item SCN-... then "..."`

Note:
- `intent new note --id NOTE-... --feature FEAT-... --title "..."`
- `intent set-field NOTE-... decision "..."`
- `intent add-item NOTE-... because "..."`
- `intent add-item NOTE-... rejected "..."`

Invariant:
- `intent new invariant --id INV-... --title "..."`
- `intent set-field INV-... statement "..."`
- `intent add-item INV-... applies_to FEAT-...`
- `intent add-item INV-... verified_by SCN-...`

Trace and verification:
- `intent trace FEAT-... --json`
- `intent verify FEAT-... --json`
- `intent validate FEAT-... --trace --json`

### Collaboration expectations

When working with the user:
- If relevant intent already exists, cite it in your plan or implementation summary.
- If relevant traceability exists, cite it explicitly.
  - What specifies the feature
  - What constrains it
  - What verifies it
  - What supersedes it or is superseded by it
- If intent is incomplete, explicitly ask whether to:
  - update the existing artifact
  - create a new feature, scenario, note, concept, or invariant
  - proceed with implementation and backfill intent afterward
- When mutating intent through the CLI, include `--reason`, `--change-note`, or `--link` when that improves auditability.
- Do not invent important product semantics silently when they should be confirmed with the user.
- Keep intent artifacts concise and concrete; avoid essays.

### Completion criteria

A task that changes behavior is not complete until:
- the code changes are done
- related intent artifacts are added or updated if needed
- `intent validate` passes for the changed scope
