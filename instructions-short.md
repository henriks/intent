## Intent Tooling

Use the `intent` CLI as the preferred API for reading and updating structured intent artifacts under `.intent/`.

### Default workflow

1. Inspect intent before coding.
   - Use `intent search`, `intent list`, `intent get`, `intent refs`, `intent backlinks`, `intent impact`, `intent trace`, and `intent verify`.

2. If intent is missing or incomplete, plan it with the user.
   - Add or update the smallest useful set of artifacts:
     - `Feature` for outcome and scope
     - `Concept` for domain meaning
     - `Scenario` for behavior examples
     - `Note` for local rationale
     - `Invariant` only for risky or critical truths

3. Prefer CLI mutations over raw front matter edits.
   - Use `intent new`, `intent set-field`, `intent add-item`, `intent remove-item`, `intent set-body`, `intent rename-id`, and `intent supersede`.

4. Validate after intent changes.
   - Run `intent validate <id>` for focused edits.
   - Use `intent validate <id> --trace` when you also need explicit traceability.
   - Run `intent validate` before finishing larger work.
   - Prefer `--json` for automation.

### Important rules

- Intent root is `.intent/`.
- If missing, create it with `mkdir -p .intent`.
- `Scenario.feature` and `Note.feature` are canonical.
- Use `intent trace <id>` and `intent verify <id>` for semantic trace queries.
- Treat `Feature.specified_by` and `Feature.notes` as convenience mirrors, not the source of truth.
- Mutating commands support `--reason`, `--change-note`, and `--link <ID>`.
- Mutation audit history is written to `.intent/history.ndjson`.
- If implementation changes intent, update the intent artifacts in the same task.

### Useful commands

- `intent list --json`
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
- `intent new feature --id FEAT-... --title "..." --json`
- `intent new scenario --id SCN-... --feature FEAT-... --title "..." --json`
- `intent new note --id NOTE-... --feature FEAT-... --title "..." --json`
- `intent new concept --id CON-... --title "..." --json`
- `intent new invariant --id INV-... --title "..." --json`
- `intent set-field <ID> <field> <value> --validate --reason "..." --json`
- `intent add-item <ID> <field> <value> --validate --reason "..." --json`
- `intent remove-item <ID> <field> <value> --reason "..." --json`
- `intent set-body <ID> --from-file <path> --change-note "..." --json`

### Completion criteria

For behavior changes, do not consider the task complete until:
- code is updated
- relevant intent artifacts are added or updated if needed
- `intent validate` passes for the changed scope
