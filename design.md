# Intent Files and TUI Tooling Design

## Status

Draft

## Purpose

This document defines a lightweight intent-modeling approach for day-to-day feature development and specifies the file format, semantics, validation rules, and user workflows for a terminal UI (TUI) tool that manages these artifacts.

The intended audience is the team implementing the tooling.

The central goal is to preserve the intent of software changes over time, including when implementation is performed partly or primarily by agents. The system should help make feature intent explicit, navigable, and mechanically validated without becoming so formal that it is ignored during normal development.

---

# 1. Problem Statement

Software teams usually encode intent in scattered forms:

* tickets and issues
* freeform requirements
* design documents
* test cases
* commit messages
* code comments

These are useful, but they do not usually provide a durable, structured model of intent that survives long-term iteration. In particular, they often fail to preserve:

* why a feature exists
* what business concepts it depends on
* what behavior is expected
* what implementation assumptions matter
* what must never regress in risky areas

This becomes more important when agents are involved in implementation. Agents can produce syntactically valid code while gradually eroding the original purpose or semantics of the system. To counter this, the repository should contain a lightweight, explicit, text-first representation of intent.

This document proposes such a representation.

---

# 2. Design Goals

## 2.1 Primary goals

The system should:

1. Encode day-to-day feature intent in a lightweight but structured form.
2. Remain easy for humans to read and edit in Git.
3. Be easy for agents to parse and update.
4. Support mechanical validation of metadata and references.
5. Preserve stable identities for artifacts across time.
6. Support a TUI for creation, editing, navigation, validation, and review.
7. Avoid over-modeling broad concerns that are better left informal.

## 2.2 Non-goals

This system is not intended to:

* replace issue trackers
* replace long-form architecture documentation
* fully formalize all nonfunctional requirements
* model every organizational decision
* replace source code or tests
* provide a complete knowledge graph platform in v1

The emphasis is on a pragmatic subset that covers most feature development work.

---

# 3. Chosen Scope of Intent Modeling

The full conceptual stack of software intent can be large. For the purposes of everyday feature development, the model is intentionally reduced to a small core.

## 3.1 Core artifact types

The recommended day-to-day subset consists of:

* **Feature**: the primary unit of change
* **Concept**: a domain term or business concept with stable meaning
* **Scenario**: an example of intended behavior
* **Note**: a short local design or implementation rationale

## 3.2 Optional artifact type

* **Invariant**: a concise statement of something that must always remain true in a risky area

Invariants are optional because not every feature merits them. They should be used for areas such as payments, permissions, idempotency, protocol state, and critical state transitions.

## 3.3 Why this subset

This subset was chosen because it covers the most common sources of day-to-day intent loss:

* lost feature purpose
* ambiguous domain meaning
* unclear expected behavior
* forgotten local design rationale
* accidental regression of critical rules in sensitive areas

It intentionally does **not** formalize general nonfunctional aspirations on a per-feature basis. Broad performance, maintainability, operability, and architectural concerns may be documented elsewhere in less formal ways.

---

# 4. Why Front Matter + Markdown

The proposed artifact format is Markdown files with YAML front matter.

## 4.1 Why this format is used

This format is chosen because it balances four needs:

* human readability
* Git-friendly diffs
* machine-readable metadata
* compatibility with common editing tools

YAML front matter gives structured metadata that can be validated. Markdown provides a flexible body for human explanation, examples, and notes.

## 4.2 Why this is preferable to pure YAML for v1

A pure YAML format would be easier to validate but less pleasant to read and review for longer explanatory content. A Markdown-only format would be pleasant to read but too weakly structured for reliable tooling.

Front matter plus Markdown is a reasonable compromise because:

* the metadata can be treated as the authoritative structured payload
* the body can remain concise but expressive
* humans can review artifacts without requiring custom tooling
* agents can update metadata while preserving explanatory prose

## 4.3 Tradeoffs

This choice has downsides:

* front matter parsing requires care
* some editors treat front matter less cleanly than standalone YAML
* cross-file reference validation is not solved by front matter alone

These are acceptable in exchange for the readability and practicality of the format.

---

# 5. File and Repository Model

## 5.1 One artifact per file

Each artifact must live in its own file.

This is required because it improves:

* stable identity
* clean diffs
* referenceability
* tooling simplicity

## 5.2 Stable IDs

Every artifact must have a stable `id` field.

IDs are the canonical identity of artifacts. Titles may change. File paths may change. IDs should generally not change after creation.

## 5.3 Suggested repository layout

The repository layout should encode a **weak working hierarchy**, not the full semantic model.

The filesystem is useful for:

* browsing
* locality of related artifacts
* feature-centered workflows
* keeping day-to-day authoring convenient

The filesystem must **not** be treated as the authoritative representation of meaning. Semantics come from metadata and references, not from directory position.

The recommended v1 layout is hybrid:

```text
.intent/
  features/
    FEAT-checkout-retry/
      feature.md
      scenarios/
        SCN-retry-after-timeout.md
        SCN-provider-late-success.md
      notes/
        NOTE-checkout-retry-ledger-choice.md
  concepts/
    CON-payment-attempt.md
    CON-checkout-session.md
  invariants/
    INV-payment-atomicity.md
```

This layout reflects the expected day-to-day authoring pattern:

* a **Feature** is the primary working unit
* **Scenarios** and **Notes** are usually local to a Feature and benefit from being stored near it
* **Concepts** are shared across many Features and should remain global
* **Invariants** may apply across Features or Concepts and should usually remain global in v1

This is intentionally a partial hierarchy. It supports feature-centered work without forcing the entire model into a tree.

## 5.4 Filesystem semantics

The filesystem may encode:

* locality
* ownership
* feature-centered grouping
* authoring convenience

The filesystem must not encode authoritative semantic meaning such as:

* whether one artifact truly depends on another
* whether a Concept belongs exclusively to one Feature
* whether an Invariant applies only within one directory subtree
* whether two artifacts are related merely because they are nearby in the tree

All meaningful relationships must still be represented explicitly in metadata.

## 5.5 File naming

Suggested convention:

* global artifacts use filenames beginning with the artifact ID
* feature-local artifacts may use either ID-first filenames or short descriptive filenames, but the `id` field remains authoritative
* the feature root file should be named `feature.md`

Examples:

* `.intent/features/FEAT-checkout-retry/feature.md`
* `.intent/features/FEAT-checkout-retry/scenarios/SCN-retry-after-timeout.md`
* `.intent/features/FEAT-checkout-retry/notes/NOTE-checkout-retry-ledger-choice.md`
* `.intent/concepts/CON-payment-attempt.md`
* `.intent/invariants/INV-payment-atomicity.md`

The tooling must not rely solely on filenames or paths for identity. The `id` field in front matter is authoritative.

---

# 6. Artifact Model

## 6.1 Common fields

All artifact types share a common core of metadata.

Required common fields:

* `id`
* `type`
* `title`
* `status`

Recommended common fields:

* `tags`
* `created`
* `updated`
* `owners`

Suggested allowed `status` values:

* `draft`
* `active`
* `deprecated`
* `superseded`

## 6.2 Feature

A Feature describes a user-visible or system-visible unit of intended change.

### Purpose

A Feature captures:

* what outcome is being changed
* what is in scope
* what is out of scope
* which concepts it touches
* which scenarios specify its behavior

### Required fields

* `id`
* `type: feature`
* `title`
* `status`
* `outcome`

### Optional fields

* `in_scope`
* `out_of_scope`
* `touches`
* `specified_by` *(optional convenience mirror; not canonical in v1)*
* `notes` *(optional convenience mirror; not canonical in v1)*
* `supersedes`

### Example

```md
---
id: FEAT-checkout-retry
type: feature
title: Retry payment authorization safely
status: active
outcome: Allow checkout to recover from timeout ambiguity without risking duplicate charge.
in_scope:
  - retry after provider timeout
  - preserve idempotency across retries
out_of_scope:
  - changes to provider selection
  - UI redesign of checkout errors
touches:
  - CON-payment-attempt
  - CON-checkout-session
---

This feature introduces retry behavior when payment authorization outcome is unknown due to timeout.
```

## 6.3 Concept

A Concept defines a domain term with stable meaning.

### Purpose

Concepts reduce semantic drift by making business vocabulary explicit.

### Required fields

* `id`
* `type: concept`
* `title`
* `status`
* `definition`

### Optional fields

* `aliases`
* `related_to`

### Example

```md
---
id: CON-payment-attempt
type: concept
title: Payment attempt
status: active
definition: A single authorization attempt against a payment provider for a specific checkout session.
aliases:
  - authorization attempt
related_to:
  - CON-checkout-session
---

A payment attempt may be pending, succeeded, failed, or unknown.
```

## 6.4 Scenario

A Scenario describes a concrete example of behavior.

### Purpose

Scenarios make expected behavior specific and reviewable.

### Required fields

* `id`
* `type: scenario`
* `title`
* `status`
* `feature`
* `given`
* `when`
* `then`

### Optional fields

* `tags`
* `touches`

### Example

```md
---
id: SCN-retry-after-timeout
type: scenario
title: Retry after provider timeout
status: active
feature: FEAT-checkout-retry
given:
  - checkout session exists
  - first payment attempt timed out without final status
when:
  - system retries authorization using the same idempotency key
then:
  - at most one successful charge exists
  - checkout completes if provider confirms success
  - user is not double charged
touches:
  - CON-payment-attempt
---

This scenario captures the main ambiguity-handling path.
```

## 6.5 Note

A Note records local design rationale for a feature.

### Purpose

Notes preserve implementation-relevant reasoning without requiring a full ADR process.

### Required fields

* `id`
* `type: note`
* `title`
* `status`
* `feature`
* `decision`

### Optional fields

* `because`
* `rejected`
* `consequences`

### Example

```md
---
id: NOTE-checkout-retry-ledger-choice
type: note
title: Use append-only payment events for retry tracking
status: active
feature: FEAT-checkout-retry
decision: Record retry-relevant payment state changes as append-only events.
because:
  - preserves reconstructable history
  - supports ambiguity resolution after timeout
rejected:
  - overwrite-in-place payment status
consequences:
  - retry resolution logic reads event history
---

This note explains why append-only storage was chosen for this feature.
```

## 6.6 Invariant

An Invariant states something that must always remain true.

### Purpose

Invariants protect critical rules that should not be left implicit.

### Required fields

* `id`
* `type: invariant`
* `title`
* `status`
* `statement`

### Optional fields

* `applies_to`
* `verified_by`

### Example

```md
---
id: INV-payment-atomicity
type: invariant
title: Payment is atomic
status: active
statement: A checkout session results in at most one successful external charge.
applies_to:
  - FEAT-checkout-retry
verified_by:
  - SCN-retry-after-timeout
---

This invariant protects against duplicate charge behavior.
```

---

# 7. Reference Model

## 7.1 Explicit references

All meaningful relationships between artifacts should be encoded explicitly in metadata.

The system should not rely on vague textual mentions in the Markdown body when the relationship affects validation or navigation.

## 7.2 Reference fields are typed by usage

Different metadata fields imply different relation semantics.

Examples:

* `touches` links a Feature or Scenario to one or more Concepts
* `specified_by` links a Feature to one or more Scenarios
* `feature` links a Scenario or Note to exactly one Feature
* `notes` links a Feature to one or more Notes
* `applies_to` links an Invariant to one or more Features or Concepts
* `verified_by` links an Invariant to one or more Scenarios
* `supersedes` links an artifact to an older artifact of the same or closely related kind

The TUI and validation engine should interpret these field names semantically.

## 7.3 Canonical versus convenience references

Not all references are equally authoritative.

In v1, the canonical ownership direction for feature-local artifacts is:

* `Scenario.feature` is canonical
* `Note.feature` is canonical

This means a Scenario or Note must explicitly point to its owning Feature.

Parent-side fields on Feature are treated differently:

* `Feature.specified_by` is an optional convenience mirror
* `Feature.notes` is an optional convenience mirror

These parent-side fields may be useful for readability, export, or interoperability, but they are not required for semantic correctness in v1. The repository index and TUI should be able to derive the effective set of linked Scenarios and Notes from canonical child-to-parent references alone.

This decision is intended to reduce duplication and simplify authoring. The feature-local filesystem layout already gives users a practical parent-child grouping, so requiring both directions in source metadata would add maintenance burden without sufficient benefit.

If optional convenience mirrors are present, they must be validated for consistency against the canonical child-to-parent links.

## 7.4 Allowed target types

Validation must enforce allowed target types for each reference field.

Examples:

* `Feature.touches` → `Concept[]`
* `Feature.specified_by` → `Scenario[]`
* `Feature.notes` → `Note[]`
* `Scenario.feature` → `Feature`
* `Scenario.touches` → `Concept[]`
* `Note.feature` → `Feature`
* `Invariant.applies_to` → `Feature[] | Concept[]`
* `Invariant.verified_by` → `Scenario[]`

This protects semantic correctness.

## 7.5 Backlinks

The system should derive backlinks automatically. Backlinks are useful for navigation and review, but they should be generated rather than manually maintained.

Example:

* if `SCN-retry-after-timeout.feature = FEAT-checkout-retry`, the TUI should show the Scenario as linked from the Feature even if the Feature does not manually enumerate all incoming references

The system may still allow redundant forward links such as `Feature.specified_by` if that improves authoring ergonomics, but validation should ensure consistency.

## 7.6 Trace relations

The tool should expose a small number of named semantic trace relations in addition to raw refs and backlinks.

These relations are intended to answer questions such as:

* what specifies this Feature?
* what constrains this Feature or Concept?
* what verifies this risky rule?
* what changed if this artifact is superseded?

In v1, the most useful named trace relations are:

* `specified_by`
  * for a Feature, typically incoming `Scenario.feature`
* `explained_by`
  * for a Feature, typically incoming `Note.feature`
* `constrained_by`
  * typically incoming `Invariant.applies_to`
* `verified_by`
  * invariant-to-scenario evidence, usually `Invariant.verified_by`
* `supersedes`
  * outgoing replacement link
* `superseded_by`
  * incoming replacement link

These named relations should be derived from the repository graph and exposed directly so that users and agents do not need to reconstruct them from generic graph primitives every time.

---

# 8. Validation Rules

Validation is a core requirement of the system.

## 8.1 Local structural validation

The metadata in front matter should be validated against a schema.

Local validation should catch:

* missing required fields
* wrong data types
* illegal enum values
* malformed dates or arrays
* unknown fields where schema disallows them

## 8.2 Cross-file reference validation

The tool must build a repository index of all artifact IDs and validate references against it.

Reference validation should catch:

* unknown IDs
* duplicate IDs
* wrong target type for a field
* self-references where disallowed
* references to superseded or deprecated artifacts when disallowed or suspicious

## 8.3 Consistency validation

The system should perform graph-level consistency checks.

Examples:

* a Scenario's `feature` should correspond to a valid Feature
* a Note's `feature` should correspond to a valid Feature
* if a Feature lists a Scenario in `specified_by`, that Scenario should point back to the same Feature
* if a Feature lists a Note in `notes`, that Note should point back to that Feature
* a feature-local Scenario file should normally point to the enclosing Feature
* a feature-local Note file should normally point to the enclosing Feature
* if an artifact `supersedes` another artifact, the older artifact should not already supersede something incompatible

## 8.4 Optional lint rules

The system should support advisory lint rules in addition to hard validation.

Useful lint rules include:

* active Feature with no Scenario
* Feature that touches no Concept
* Scenario with too many `given` or `then` clauses
* Note with no stated rejected alternative
* Invariant with no verification link
* very long Markdown body suggesting the artifact should be split

Lint findings should be distinguishable from hard errors.

---

# 9. Authoring Guidelines

## 9.1 General writing guidance

Artifacts should be:

* short
* single-purpose
* explicit
* concrete
* linked to related artifacts

They should not become essays.

## 9.2 Feature guidance

A Feature should focus on one meaningful change. It should describe outcome and scope, not implementation details.

## 9.3 Concept guidance

A Concept should define meaning, not process. It should stay relatively stable across many features.

## 9.4 Scenario guidance

A Scenario should describe one behavioral example. It should be concrete enough to guide implementation and review.

Strict Gherkin syntax is not required. The shape should be structured, but prose may remain natural.

## 9.5 Note guidance

A Note should be used when implementation shape matters and future readers may otherwise remove or misunderstand the reasoning.

## 9.6 Invariant guidance

Invariants should be rare and precise. They should not restate obvious implementation details. They are for important truths whose accidental violation would be costly.

---

# 10. TUI Product Requirements

This section defines the expected capabilities of the TUI.

## 10.1 Core principles

The TUI should:

* work directly on repository files
* avoid hiding the file model behind an opaque database
* make structured editing easier than manual editing
* provide validation feedback early
* support both browsing and focused editing
* expose a stable non-interactive command surface for agent use

## 10.2 Primary user tasks

The TUI must support these workflows:

1. Create a new Feature as a feature-local directory structure
2. Open an artifact by ID, search query, or feature context
3. Edit metadata fields safely
4. Edit Markdown body text
5. Validate current artifact
6. Validate repository
7. Navigate references and backlinks
8. Navigate from a Feature to its local Scenarios and Notes
9. Rename an artifact ID safely across repository files
10. Show impact of an artifact across the graph
11. Mark an artifact as superseded or deprecated

## 10.3 Minimum viable screens or panels

A practical TUI may provide:

* artifact list/search view
* artifact detail/edit view
* validation/problems view
* backlinks/references pane
* preview pane for rendered Markdown or structured summary

## 10.4 Editing modes

The TUI should support at least two editing modes:

* structured metadata editing for front matter fields
* plain text editing for Markdown body

This is important because freeform raw editing of front matter is error-prone. The TUI should make the structured portion safer to edit.

## 10.5 Search and navigation

The TUI should support:

* search by ID
* search by title text
* filter by artifact type
* filter by status
* navigation to referenced artifact
* navigation to referring artifacts
* navigation within a Feature-local subtree
* jumping from a local artifact to shared global artifacts such as Concepts and Invariants
* viewing Feature-local Scenarios and Notes even when parent-side mirror fields are absent

## 10.6 Reference assistance

When editing reference fields, the TUI should provide:

* autocomplete of known IDs
* target type filtering
* display of target title next to ID
* warnings for invalid targets

## 10.7 Rename support

A safe rename operation for IDs is highly valuable.

Rename must:

* update the artifact's own `id`
* update all metadata references across repository files
* preserve file integrity
* ideally also rename the file itself

## 10.8 Validation UX

Validation output should distinguish:

* fatal parse errors
* schema errors
* reference errors
* consistency errors
* lint warnings

The user should be able to jump from a validation issue directly to the affected artifact and field.

## 10.9 Impact view

Given an artifact ID, the TUI should be able to show nearby graph information.

Examples:

* a Feature should show linked Concepts, Scenarios, Notes, and Invariants
* a Concept should show which Features and Scenarios touch it
* an Invariant should show which Features it applies to and which Scenarios verify it

This does not require a general graph UI in v1. A structured neighborhood view is sufficient.

The TUI should derive Feature-local Scenarios and Notes primarily from canonical child-to-parent references and repository structure, rather than requiring parent-side mirror fields to be present.

## 10.10 Agent-oriented command surface

Although this tool is described as a TUI, it should also expose a stable non-interactive command surface suitable for LLM agents, scripts, and CI.

This command surface should be treated as a public automation interface for repository-local intent operations.

The goals of this interface are:

* make valid modifications easier than raw file editing
* make validation easy to invoke before and after changes
* provide machine-readable output for verification
* reduce the need for agents to understand every formatting detail of the files

The command surface does not need to be a network API. A CLI-style local API is sufficient for v1.

## 10.11 Design requirements for the command surface

The command surface should be:

* deterministic
* scriptable
* idempotent where practical
* explicit about success or failure
* able to emit machine-readable output, preferably JSON
* usable without launching a full-screen interactive UI

Human-oriented interactive flows may still exist, but every important repository operation should also have a non-interactive equivalent.

## 10.12 Command categories

The command surface should cover at least these categories:

* read and query
* create
* update
* refactor
* validate
* inspect impact

Representative commands are described below. Names are illustrative; exact spelling may vary.

### Read and query

* `intent get <id>`
* `intent list --type <type> --status <status>`
* `intent search <query>`
* `intent refs <id>`
* `intent backlinks <id>`
* `intent impact <id>`
* `intent trace <id>`
* `intent verify <id>`

### Create

* `intent new feature --id <id> --title <title>`
* `intent new scenario --id <id> --feature <feature-id> --title <title>`
* `intent new note --id <id> --feature <feature-id> --title <title>`
* `intent new concept --id <id> --title <title>`
* `intent new invariant --id <id> --title <title>`

### Update

* `intent set-field <id> <field> <value>`
* `intent add-item <id> <field> <value>`
* `intent remove-item <id> <field> <value>`
* `intent set-body <id> --from-file <path>`
* `intent edit-body <id>`

### Refactor

* `intent rename-id <old-id> <new-id>`
* `intent supersede <old-id> <new-id>`
* `intent move <id> --feature <feature-id>`

### Validate

* `intent validate`
* `intent validate <id>`
* `intent validate --trace <id>`
* `intent validate --changed`
* `intent validate --json`

### Inspect impact

* `intent impact <id>`
* `intent neighborhood <id> --depth 1`
* `intent trace <id>`
* `intent verify <id>`

## 10.13 Validation command requirements

Validation is a first-class operation and should be cheap and reliable enough to run frequently.

The tool must provide a command named `intent validate` or an equivalent obvious spelling.

At minimum, validation should support:

* validating the entire repository
* validating a single artifact by ID or path
* emitting human-readable output
* emitting machine-readable JSON output
* non-zero process exit on hard validation errors

Recommended modes:

* `intent validate` for full repository validation
* `intent validate <id>` for one artifact and its immediate semantic dependencies
* `intent validate --changed` for validating files changed relative to the current working tree or a chosen revision
* `intent validate --json` for structured output

## 10.14 Machine-readable validation output

The validation command should be easy for agents and CI to consume.

Suggested JSON shape:

```json
{
  "ok": false,
  "error_count": 2,
  "warning_count": 1,
  "findings": [
    {
      "severity": "error",
      "code": "unknown_reference",
      "artifact_id": "SCN-retry-after-timeout",
      "path": ".intent/features/FEAT-checkout-retry/scenarios/SCN-retry-after-timeout.md",
      "field": "touches[0]",
      "message": "Referenced concept CON-missing does not exist"
    }
  ]
}
```

Each finding should include enough information for an agent to:

* identify the affected artifact
* identify the affected field or location
* understand the failure category
* decide whether an automated fix is appropriate

## 10.15 Update command semantics

Update commands should operate on semantic fields rather than raw text whenever possible.

Examples:

* `intent set-field FEAT-checkout-retry outcome "Allow retry after timeout without duplicate charge"`
* `intent add-item FEAT-checkout-retry touches CON-payment-attempt`
* `intent add-item SCN-retry-after-timeout then "user is not double charged"`

The goal is to let agents perform safe intent edits without directly rewriting front matter syntax.

These commands should:

* preserve file structure and Markdown body unless explicitly changed
* preserve field ordering where practical
* reject invalid type operations early
* optionally run validation after mutation
* support recording change rationale for later audit

Recommended mutation rationale flags:

* `--reason <text>` for a short why
* `--change-note <text>` for a compact audit note
* `--link <artifact-id>` to associate the mutation with a Feature or Note

Mutation commands should record this rationale in a durable append-only audit history rather than only echoing it to stdout.

## 10.16 Recommended safety features for agent use

For agent-facing workflows, the tool should support:

* `--json` output on read, write, and validate commands
* `--dry-run` for mutations where practical
* `--check` or `--validate` after mutation
* clear exit codes
* a way to emit the resulting file path and artifact ID after creation

Useful examples:

* `intent new scenario --id SCN-retry-after-timeout --feature FEAT-checkout-retry --title "Retry after provider timeout" --json`
* `intent add-item FEAT-checkout-retry touches CON-payment-attempt --validate --json`
* `intent validate --json`

## 10.17 Relationship to raw file editing

Agents may still edit files directly when necessary, but the command surface should be preferred for common operations.

Direct file editing is most appropriate for:

* larger Markdown body changes
* unusual bulk edits
* migrations not yet modeled by dedicated commands

The expected agent workflow is:

1. inspect repository state
2. perform semantic mutation through command surface where possible
3. run validation
4. inspect findings
5. only fall back to raw file editing when necessary

## 10.18 Command contract

The non-interactive command surface should be treated as a stable contract for automation.

For v1, the contract should define:

* command success and failure semantics
* exit codes
* output envelopes
* atomicity guarantees for mutations
* validation scope semantics

This contract should be documented and versioned alongside the tool.

## 10.19 Exit codes

Commands should return consistent exit codes so that agents and CI can make decisions without parsing human-readable text.

Recommended exit codes:

* `0` — command completed successfully and no validation errors were produced
* `1` — command completed, but validation errors were found
* `2` — command failed due to invalid user input, invalid arguments, or an invalid requested operation
* `3` — command failed due to repository state problems such as parse failure, duplicate IDs, or inability to build a usable index
* `4` — command failed during mutation or serialization and no partial write should remain
* `5` — unexpected internal tool failure

Notes:

* warnings alone should not cause a non-zero exit unless an explicit strict mode is enabled
* `intent validate` should use `1` when validation findings of severity `error` are present
* mutation commands run with `--validate` may also use `1` if the mutation succeeded but validation failed afterward

## 10.20 Standard JSON output envelope

When `--json` is supplied, commands should emit a stable top-level envelope.

Suggested shape:

```json
{
  "ok": true,
  "command": "set-field",
  "version": "v1",
  "data": {},
  "warnings": [],
  "errors": []
}
```

Envelope rules:

* `ok` indicates command-level success, not repository validity beyond what the command explicitly checked
* `command` is the canonical command name
* `version` identifies the output contract version
* `data` contains command-specific payload
* `warnings` contains non-fatal issues
* `errors` contains command-level errors when `ok` is false

This top-level shape should be shared across read, write, query, and validate commands.

## 10.21 Command-specific JSON payloads

### Read/query payloads

`intent get <id> --json` should return at least:

```json
{
  "ok": true,
  "command": "get",
  "version": "v1",
  "data": {
    "artifact": {
      "id": "FEAT-checkout-retry",
      "type": "feature",
      "path": ".intent/features/FEAT-checkout-retry/feature.md",
      "metadata": {},
      "body": "..."
    }
  },
  "warnings": [],
  "errors": []
}
```

`intent refs <id> --json` and `intent backlinks <id> --json` should return typed edges with enough information to identify target IDs, types, fields, and paths.

`intent trace <id> --json` should return named semantic sections such as:

* `specified_by`
* `explained_by`
* `constrained_by`
* `verified_by`
* `supersedes`
* `superseded_by`

`intent verify <id> --json` should return explicit verification evidence linking an Invariant to one or more verifying Scenarios.

### Create payloads

Create commands should return at least:

* created artifact ID
* artifact type
* written file path
* whether a new directory was created
* optional validation summary when `--validate` is used

### Update payloads

Mutation commands should return at least:

* mutated artifact ID
* written file path or paths
* changed fields
* whether the operation was a no-op
* audit metadata and audit log location when rationale logging is enabled
* optional validation summary when `--validate` is used

### Validate payloads

`intent validate --json` should return:

```json
{
  "ok": false,
  "command": "validate",
  "version": "v1",
  "data": {
    "scope": {
      "mode": "repository"
    },
    "error_count": 2,
    "warning_count": 1,
    "findings": [
      {
        "severity": "error",
        "code": "unknown_reference",
        "artifact_id": "SCN-retry-after-timeout",
        "path": ".intent/features/FEAT-checkout-retry/scenarios/SCN-retry-after-timeout.md",
        "field": "touches[0]",
        "message": "Referenced concept CON-missing does not exist"
      }
    ]
  },
  "warnings": [],
  "errors": []
}
```

The `scope` object should state what was validated so agents can interpret the result correctly.

When `intent validate --trace <id> --json` is used, the payload should also include the derived semantic trace and verification evidence for that artifact.

## 10.22 Validation scope semantics

The semantics of `intent validate <id>` should be explicit.

Recommended behavior for `intent validate <id>` in v1:

* validate the target artifact's local schema
* validate all references originating from the target artifact
* validate incoming canonical references that materially affect the artifact's consistency
* validate feature-local children when the target is a Feature
* validate linked Feature when the target is a Scenario or Note
* validate linked Scenarios when the target is an Invariant through `verified_by`
* validate linked Features or Concepts when the target is an Invariant through `applies_to`

This is a semantic neighborhood validation, not a full repository validation.

The output should make this explicit, for example:

```json
"scope": {
  "mode": "artifact-neighborhood",
  "root_id": "FEAT-checkout-retry",
  "included_ids": [
    "FEAT-checkout-retry",
    "SCN-retry-after-timeout",
    "NOTE-checkout-retry-ledger-choice",
    "CON-payment-attempt"
  ]
}
```

`intent validate` without an ID should remain the authoritative full-repository validation mode.

## 10.23 Atomicity and write guarantees

Mutation commands should have explicit write semantics.

Recommended guarantees:

* a mutation command is atomic at the repository-file level for the set of files it declares it will modify
* if a command fails before commit, no target file should be partially rewritten
* rename and multi-file reference updates should be all-or-nothing within a single repository workspace
* commands should use temporary files plus atomic replace where practical

If a mutation cannot provide all-or-nothing behavior for a given operation, that limitation should be documented and surfaced in the JSON output.

Suggested mutation result shape:

```json
{
  "ok": true,
  "command": "rename-id",
  "version": "v1",
  "data": {
    "atomic": true,
    "changed_files": [
      ".intent/concepts/CON-payment-attempt.md",
      ".intent/features/FEAT-checkout-retry/feature.md"
    ],
    "root_artifact_id": "CON-payment-attempt"
  },
  "warnings": [],
  "errors": []
}
```

## 10.24 Change rationale and audit trail

Mutation auditability should be treated as a first-class requirement for agent use.

The command surface should support carrying rationale with mutations, for example through:

* `--reason`
* `--change-note`
* `--link <feature-or-note-id>`

The tool should persist this metadata in an append-only repository-local audit log, for example `.intent/history.ndjson`.

Each audit entry should include at least:

* timestamp
* command name
* changed artifact IDs
* changed paths where available
* optional rationale text
* optional linked Feature or Note IDs

This makes agent-driven intent changes more reviewable and helps preserve not only what changed, but why it changed.

## 10.25 Dry-run and check semantics

When `--dry-run` is used on a mutation command, the tool should:

* compute the intended semantic change
* report affected files and fields
* avoid writing files
* still be able to perform validation against the projected result when practical

When `--validate` or `--check` is used on a mutation command, the tool should:

* apply the mutation
* run validation on the configured scope
* include the validation summary in the output envelope
* use exit code `1` if the write succeeded but produced validation errors

This distinction is important for agents, which often need to separate “can I apply this?” from “is the resulting repository valid?”

---

# 11. Internal Tool Architecture

## 11.1 Overview

The tool should separate five concerns:

1. file parsing
2. schema validation
3. repository indexing
4. mutation and command execution
5. TUI presentation and editing

## 11.2 Parser layer

The parser layer is responsible for:

* reading Markdown files
* extracting front matter
* parsing YAML metadata
* preserving Markdown body text
* reporting source locations for errors where possible

## 11.3 Schema layer

The schema layer validates per-artifact shape.

It should know:

* common fields
* type-specific required fields
* allowed value types
* allowed enum values

## 11.4 Repository index

The repository index is the semantic backbone of the system.

It should contain at least:

* `id -> artifact`
* `id -> file path`
* `id -> type`
* forward references
* backlinks
* derived semantic trace relations
* validation state

This index should be rebuildable from the file tree at any time.

## 11.5 Validation engine

The validation engine should run on top of the repository index.

It should produce a machine-readable set of findings with:

* severity
* artifact ID
* field or location
* message
* optional suggested fix

This engine should be reusable from both the interactive TUI and the non-interactive validation command.

## 11.6 Mutation and command layer

The mutation and command layer should provide:

* semantic operations over artifacts
* stable non-interactive commands for agents and scripts
* round-tripping back to repository files
* optional immediate validation after mutations
* command-level output envelopes and exit codes defined by contract
* atomic or explicitly documented write behavior
* append-only mutation audit logging with optional rationale metadata

This layer should be defined in terms of repository semantics rather than terminal widgets so that the same operations can back both the TUI and automation use cases.

## 11.7 TUI layer

The TUI should consume the parsed artifacts and validation findings.

The TUI itself should not become the sole owner of business rules. Semantic rules should remain in reusable lower layers so that batch validation and future editor integrations can share the same logic.

---

# 12. File Parsing and Serialization Requirements

## 12.1 Round-tripping

The tool should preserve formatting reasonably well when editing files.

It does not need to preserve every whitespace detail perfectly in v1, but it must avoid destructive rewrites.

Especially important:

* preserve Markdown body text unless intentionally edited
* preserve field ordering where practical
* avoid dropping unknown but permitted fields

## 12.2 Source of truth

The file on disk is the source of truth.

The index is derived and may be rebuilt at any time.

## 12.3 Front matter boundary

The parser must explicitly recognize YAML front matter at the beginning of the file, delimited by `---` markers.

Only leading front matter should be treated as metadata.

---

# 13. Suggested Validation Semantics by Artifact Type

## 13.1 Feature rules

Hard rules:

* must have `outcome`
* every `touches` reference must target a Concept
* every `specified_by` reference, if present, must target a Scenario
* every `notes` reference, if present, must target a Note

Lint rules:

* active Feature should usually have at least one Scenario
* active Feature should usually touch at least one Concept
* use of `specified_by` and `notes` should remain consistent with canonical child-to-parent references

## 13.2 Concept rules

Hard rules:

* must have `definition`

Lint rules:

* Concept should not be superseded frequently
* Concept should avoid excessive alias lists

## 13.3 Scenario rules

Hard rules:

* must point to exactly one Feature
* `touches` must target Concepts
* `given`, `when`, `then` must be non-empty

Lint rules:

* Scenario should remain concise
* Scenario should avoid overloading multiple concerns
* if stored under a Feature-local `scenarios/` directory, it should normally reference that enclosing Feature

## 13.4 Note rules

Hard rules:

* must point to exactly one Feature
* must have `decision`

Lint rules:

* should usually have at least one `because`
* should ideally mention at least one rejected alternative
* if stored under a Feature-local `notes/` directory, it should normally reference that enclosing Feature

## 13.5 Invariant rules

Hard rules:

* must have `statement`
* `applies_to` must target Features or Concepts
* `verified_by` must target Scenarios

Lint rules:

* active Invariant should usually have at least one verification link

---

# 14. Example User Workflows

## 14.1 Create a new feature

1. User creates a new Feature from template.
2. TUI prompts for ID, title, outcome, and status.
3. TUI creates a feature-local directory under `.intent/features/`.
4. TUI creates `feature.md` in that directory.
5. User adds touched Concepts and linked Scenarios.
6. Validation runs and indicates missing references if necessary.

## 14.2 Add a scenario to an existing feature

1. User opens Feature.
2. User chooses “new linked Scenario”.
3. TUI creates a Scenario file under the Feature’s `scenarios/` directory with `feature` prefilled.
4. User fills `given`, `when`, and `then`.
5. TUI may update Feature’s `specified_by` list if convenience mirrors are enabled for the repository, but this is optional in v1.
6. Consistency validation confirms canonical linkage through `Scenario.feature`.

## 14.3 Rename a concept ID

1. User or agent selects Concept.
2. `intent rename-id` or the equivalent rename action is invoked.
3. Tool shows all affected references.
4. User or agent confirms.
5. Tool updates ID, references, and optional filename.
6. Repository revalidates.

## 14.4 Mark a feature as superseded

1. User opens old Feature.
2. User selects “supersede with new Feature”.
3. Tool creates or selects replacement Feature.
4. Old Feature status becomes `superseded`.
5. New Feature gets `supersedes` reference to old Feature.
6. Validation checks for cycles or inconsistencies.

---

# 15. Future Evolution

This document intentionally defines a modest v1. Possible future additions include:

* broader artifact taxonomy
* stronger graph queries
* code linkage to artifacts
* CI enforcement for code-to-intent correspondence
* richer markdown reference syntax
* export of repository graph as JSON
* optional standalone editor integrations
* optional language server for non-TUI environments

These are explicitly future concerns. They should not complicate the first implementation.

---

# 16. Recommended v1 Implementation Priorities

The TUI team should prioritize:

## 16.1 Essential

* parse front matter + Markdown body
* load repository into index
* validate schema
* validate references
* expose a non-interactive command surface for create, update, query, and validate operations
* support `intent validate` with machine-readable output
* define and document stable exit codes and JSON output envelopes
* provide atomic or explicitly documented write semantics for mutations
* list/search artifacts
* create/edit artifacts from templates
* navigate references and backlinks
* show validation findings

## 16.2 Strongly recommended

* safe rename
* status transitions
* supersede workflow
* lint warnings
* impact view

## 16.3 Deferrable

* advanced graph queries
* plugin system
* code integration
* external editor integrations
* formal visualization

---

# 17. Summary

This design uses a small, pragmatic set of artifact types to encode the intent most relevant to everyday feature work:

* Feature
* Concept
* Scenario
* Note
* optional Invariant

Artifacts are stored as Markdown files with YAML front matter. The metadata provides the structured model. The Markdown body provides concise human-readable explanation.

The repository uses a hybrid layout: Feature-local Scenarios and Notes are grouped under their Feature for authoring convenience, while shared Concepts and usually Invariants remain global. This gives the filesystem a useful working hierarchy without making it the semantic source of truth.

For feature-local relationships, child-to-parent links are canonical in v1: `Scenario.feature` and `Note.feature` are authoritative, while `Feature.specified_by` and `Feature.notes` are optional convenience mirrors only. This reduces duplication while preserving navigability.

The TUI should treat these files as the source of truth, build a repository index, validate structure and references, and provide safe workflows for creating, editing, navigating, and evolving intent artifacts.

Because agents are an explicit use case, the tool should also expose a stable non-interactive command surface for semantic mutations and validation. In particular, `intent validate` or an equivalent command should make it easy to verify repository correctness before and after automated changes, and the command contract should define exit codes, JSON output envelopes, validation scope semantics, and mutation atomicity guarantees.

The system should remain simple enough to use routinely, but strong enough to prevent the most common forms of intent drift.
