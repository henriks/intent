# Intent v2

Intent specifies the software. An agent and a person develop that intent together;
the agent edits Markdown files, then uses this read-only Rust CLI to query the
specification graph and check structural invariants. Implementation follows the
reconciled intent.

This branch starts v2 from a clean slate. The previous Go application and TUI
remain in Git history. Model rationale and research are in [v2.md](v2.md), which
links the maintained authoring guidance. The repository's own specification is in
[specs](specs).

## Build and run

Rust 1.89 or newer and a C compiler are required. Cargo builds the bundled
QuickJS runtime used for Mermaid parsing; Node.js is not needed to build or run
the executable from the checked-in assets.

```sh
cargo build --release --locked
./target/release/intent --help
./target/release/intent list
./target/release/intent validate
./target/release/intent serve
```

Use `cargo install --path . --locked` to install the `intent` executable.

## Specification format

This README defines the implemented format and CLI contract. [v2.md](v2.md)
records model rationale; the [shared authoring guide](skills/intent-specs/references/authoring.md)
owns agent writing conventions and links a [complete worked specification](skills/intent-specs/references/example/specs/README.md).

Use `specs/` for new specifications, with one entity per Markdown file in a shallow
folder for its type. Use descriptive lowercase filenames with hyphens as needed:

```text
specs/
  README.md
  concepts/
    invitation.md
    membership.md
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

This is the default authoring layout. Add subject subfolders when useful, such as
`requirements/billing/`. Front matter remains authoritative; folder names do not
determine entity types or graph relationships and are not enforced by validation.
Existing projects can keep an explicitly agreed root and useful layout. The
CLI discovers `specs/` automatically; use `--root` or `INTENT_ROOT` to select a
different directory. See [root discovery](#root-discovery).

Each entity file begins with YAML front matter containing a stable `id`, `type`,
and `title`:

```markdown
---
id: REQ-invitation-admission
type: requirement
title: Accepted invitations grant membership
specifies:
  - CAP-invitations
  - CAP-membership
refines:
  - REQ-membership-consent
---

## Statement

Accepting an invitation grants membership in its target project through
[Membership's Grant action](../capabilities/membership.md#grant).
```

The example is schematic: all referenced entities must also exist. There are five
entity types:

| Type | Describes |
| --- | --- |
| `concept` | The canonical meaning, role, relationships, and important distinctions of a domain thing |
| `capability` | A coherent activity through its purpose, abstract state, and actions |
| `requirement` | An intended outcome, constraint, or invariant |
| `assumption` | A condition relied upon about the environment |
| `decision` | A chosen approach to addressing one or more Requirements |

Five relationship fields accept lists of IDs:

| Field | Source type | Target type |
| --- | --- | --- |
| `part_of` | capability | capability |
| `specifies` | requirement | capability |
| `refines` | requirement | requirement |
| `assumes` | requirement | assumption |
| `addresses` | decision | requirement |

Each Decision must have at least one `addresses` target. Other relationship lists
can be omitted. `addresses` records the connection, not proof of fulfillment.

IDs and titles must be nonempty strings. Quote numeric or boolean-looking strings;
the tool does not coerce them. IDs cannot contain whitespace. Unknown fields,
duplicate YAML keys, invalid types, and scalar relationship values are errors.
An omitted relationship list is empty; `[]` is an explicit empty list. Null is not
an empty list. The body remains ordinary Markdown; headings are authoring
conventions rather than a second structured specification language.

IDs are authoritative. Files can be renamed independently of their IDs, provided
Markdown links to them are updated. Folders do not imply semantic relationships.

### Concepts and domain explanation

Concepts give important domain terms a canonical home, normally under
`specs/concepts/`, with IDs such as `CON-invitation`. Describe what the thing is,
its role, relationships, ownership boundaries, and important distinctions. Keep
behavioral obligations in the capabilities and Requirements that own them.
Connect Concepts and their uses through ordinary Markdown links; there is no new
typed relationship or Concept hierarchy.

The entry page connects these definitions into an explanation of the application.
Capabilities briefly introduce and link unfamiliar terms before relying on them,
then explain an ordinary flow before protocol details and exceptional cases.
Validation checks identities and link targets, not whether a term was explained
clearly or whether definitions contradict each other.

### Decisions

A Decision records a chosen approach, rationale, and relevant limits in Markdown.
It may address several Requirements and need not generate further Requirements.
Accepted trade-offs belong in its body, without additional decision categories or
satisfaction relationships. For example (the target Requirement must exist):

```markdown
---
id: DEC-replay-log-limit
type: decision
title: Retain at most 512 replay records
addresses: [REQ-replay-prevention]
---

## Choice

Retain at most 512 records in the message replay prevention log.

## Rationale and limits

Bounded storage is an accepted trade-off; protection is limited by retained history.
```

List them with `intent list --type decision`, read one with `intent get ID`, or
find a Requirement's Decisions with `intent backlinks ID --relation addresses`.
Queries and validation do not judge whether the selected trade-off is good enough.

### Specification entry point

Every specification requires a `README.md` at its selected root (`specs/README.md`
by default). It is a special plain Markdown file with no entity metadata or ID.
Introduce the application, its actors and domain Concepts, explaining their roles
and relationships before linking capabilities in a useful reading order. Explain
the main flow. Prefer compact text and an overview diagram where
helpful. Link to detailed rules in their owning entities.

The web reader opens this introduction first. It is excluded from entity counts,
typed relationships, entity searches, and CLI entity traversals. The reader shows
its references and backlinks alongside entity relationships. Full reads check its
local links using the same scanner as entity bodies; metadata-only reads check
its presence without decoding the body. CLI edge commands remain entity-scoped.
Missing `README.md` produces an `entry_point` finding and fails `validate`, while
inspection still returns available entities with explicit partial status.
An empty entry page is structurally allowed; the skills review its usefulness.
Only the root `README.md` is special; other Markdown files require entity front
matter. Inline contract declarations belong in entities, not this introduction.

## Commands

Inspection commands return concise plain text by default. Use the global `--json`
flag for the structured v2 response, with `--pretty` for indentation. `serve`
starts the local web reader described below.

```sh
# Read the graph as a person, independently of the file layout.
intent serve

# List metadata, or search all terms across ID, title, and body.
intent list
intent list --type concept
intent list --type requirement
intent list --text "partial results" --body

# Read the full Markdown body using an exact, stable ID.
intent get CAP-querying

# Explicit relationships and Markdown references are separate edge kinds.
intent refs REQ-partial-results
intent backlinks CAP-querying
intent backlinks CAP-querying --relation specifies
intent backlinks CON-entity --relation reference
intent refs REQ-partial-results --relation refines,assumes

# Find spec references to a native contract file (path relative to the working directory).
intent backlinks --file specs/contracts/invitation.schema.json

# Traverse selected edge kinds in either direction.
intent traverse CAP-querying --direction in --relation specifies --depth 1
intent traverse REQ-partial-results --direction both --depth 2

# Check graph invariants, references, and supported contracts.
intent validate

# Use structured responses for scripts, optionally indented for inspection.
intent list --json
intent validate --json --pretty
```

Relations can be repeated or comma-separated. The available names are `part_of`,
`specifies`, `refines`, `assumes`, `addresses`, and `reference`. With no filter, edge queries and
traversals include every kind. Traversal defaults to both directions and depth 2;
depth 0 returns the root and its boundary edges. `get` and entity-rooted queries
require an exact ID; duplicate IDs are ambiguous, including when a Markdown link
names one of the duplicate files directly.

`list` is the entity listing/search command; `query` is not a command or alias.
It accepts type and text filters, rather than a graph query language. Use `refs`,
`backlinks`, and `traverse` for relationships and neighborhoods.

`backlinks` accepts either an exact entity ID or `--file PATH`. File paths are
ordinary filesystem paths relative to the current working directory, independent
of `--root`, or absolute paths. The file must exist and must not be a directory.
Resolved paths match equivalent relative links, percent-encoded destinations, and
symbolic aliases. Two files with the same basename remain distinct. File mode
returns only Markdown reference edges, so it does not accept `--relation`.

File references are collected only from entities in the selected specification
root. The result retains ambiguous IDs and invalid fragments when the physical
target is known. It does not traverse the selected file or find `$ref` usages
inside native schemas. Existing files without references return an empty result;
missing files fail lookup rather than silently reporting no references. Use
`validate` to inspect broken links.

### Root discovery

`--root DIRECTORY` names the specification directory itself, not its parent:

```sh
intent --root /path/to/project/specs validate
```

Otherwise `INTENT_ROOT` is used, if set. Without either, the CLI searches the current
directory and its ancestors for `specs/`, selecting the nearest one. The
unqualified examples above use this discovery. An explicit root can have any
directory name.
Scanning is recursive and deterministic.
Every `.md` file under the specification root except the root `README.md` is
expected to be an entity; keep other general documentation outside it.
Discovery does not follow symbolic links and
reports them as errors rather than silently omitting potential entities.

Filesystem paths are retained in their native encoding for file access. Output
path strings are display values: invalid UTF-8 is replaced with `�`, and Windows
path separators are shown as `/`. Literal Unix backslashes are preserved. Display
strings may be lossy and should not be used as filesystem identities.

### Text responses and incomplete results

Every text response begins with its root, scope, completion state, entity file
load counts, and lists of checks attempted and omitted. `Checked` means that a
check ran; findings report any failures. `Complete` applies only to the reported
operation and coverage. Validation uses `Valid` or `Invalid`; execution failures
use `Failed`. Queries with errors or omitted traversal reachability use `Partial`
and still return the usable data. Empty entity and edge results are explicit.

The command-specific content is:

| Command | Text content |
| --- | --- |
| `list` | Tab-separated ID, type, title, and path rows; `--body` returns entity blocks instead |
| `get` | Metadata, path, typed relationships, and original Markdown body |
| `refs`, `backlinks` | One edge per line, with resolution, source location, and reference destinations |
| `traverse` | Reached entities and bodies, edges, and explicit frontier IDs and boundary edges at the depth limit |
| `validate` | Entity, edge, and schema-source counts; located findings and each schema's dialect and outcome |

For example, a successful validation response can be:

```text
Root: /project/specs
Scope: validate
Valid: 18 entities, 62 edges, 1 schema source, 1 Mermaid diagram (18/18 entity files loaded)
Checked: metadata, typed relationships, local links, entry page links, JSON Schema declarations, Mermaid syntax
Unchecked: prose consistency, application $ref, payloads, OpenAPI
```

Findings include severity, a stable code, location, message, entity ID where
relevant, and related files or IDs. Schema findings retain their JSON Pointers.
Metadata and diagnostics escape control characters and backslashes so values
cannot introduce extra rows or terminal controls. Bodies follow a byte-counted
`Body` header and are emitted without escaping or rendering. A missing final
newline is added as an output separator. `Body: unavailable` distinguishes a read
failure from an empty body.

The text view is intended for agent reading; use JSON for exact structured fields
and automated processing. Its envelope is described below.

### JSON responses

With `--json`, each command returns one JSON document. `--pretty` requires
`--json`. The response envelope includes:

- `version`: API version, currently `2`.
- `command`, `root`, and `scope`: the operation, specification directory, and
  filters or traversal limits used.
- `ok`: whether the requested operation succeeded. For `validate`, this means
  structural validation passed.
- `complete`: false if errors were encountered in the checked data, the query
  failed, or traversal omitted reachable entities at its depth boundary.
- `coverage`: file and entity counts, and which kinds of data were checked.
- `data`: entities, edges, traversal results, or validation counts.
- `findings`: errors with stable codes, file locations, and relevant entity IDs.

File backlinks use `data.file` and `scope.file` to identify the resolved path,
relative to the specification root when inside it and absolute when outside it.
Their `data.edges` uses the same edge representation as entity backlinks.

Queries remain usable when unrelated files are invalid: they return the usable
data with findings and `complete: false`. A metadata query can be complete for
that operation without checking body encoding or Markdown links. Always inspect
`coverage`; `complete` is not a claim of semantic correctness or a consistent
snapshot across concurrent file edits.

When a body cannot be read, its valid metadata remains queryable and participates
in duplicate-ID and relationship checks. JSON body projections use `null` for
unavailable content and include a read finding; `get` fails if the selected body
is unavailable. Text reports the same condition explicitly.

Traversals include bodies for reached entities, `frontier` IDs, and `boundary_edges`
that would reach outside the requested depth. Missing, invalid, or ambiguous edges
are exposed but not followed. Local links to non-entity files are terminal
references, not additional specification entities. Results are confined to the
discovered root. The tool never claims that a neighborhood contains every semantic
consequence of an intent change.

Exit codes:

| Code | Meaning |
| --- | --- |
| `0` | Query returned, potentially with explicitly incomplete results; or validation passed |
| `1` | Repository validation found structural errors |
| `2` | Query could not execute, such as a missing root or unknown/ambiguous ID; or CLI usage was invalid |

Root and lookup failures use the selected output format. Both formats preserve
the same exit codes. Argument syntax errors are reported by the command parser
on stderr; use `--help` for command syntax.

## Web reader

Run `intent serve` in the project, or `intent --root PATH serve`, and open the
printed URL. The server binds to `127.0.0.1:7331`; use `--port NUMBER` to choose a
port, or `--port 0` for an available one. Stop it with Ctrl-C. Startup failures go
to stderr with exit code 2. `--json` and `--pretty` are inspection output options
and are rejected by `serve`.

The sidebar groups hierarchy roots into **Concepts**, **Capabilities**,
**Requirements**, **Assumptions**, and **Decisions**, in that order. Capability roots have no resolved
`part_of` parent; Requirement roots have no resolved `refines` parent; all
Concepts, Assumptions, and Decisions are roots. `addresses` does not imply containment.
Roots sort by title, then ID and source path. Empty sections remain
visible. Expand entries to follow composition children and refinements. Shared
children may appear under several parents; a branch return is a `↩` backreference.
Invalid hierarchies and duplicate IDs do not hide loaded entities: unreachable
members are promoted to roots, separate files remain distinct, and findings are
available from the sidebar.

The initial page renders the root `README.md`. Use **Introduction** to return to
it and **Graph overview** for the generated root listing. If it is missing, the
reader falls back to that listing with findings. An unreadable introduction shows
its read error while graph navigation remains available.

Selecting an entity opens its rendered Markdown, identity, path, table of
contents, and incoming and outgoing relationships. Relationship cards distinguish
containment, requirements, assumptions, and ordinary references. Unresolved and
ambiguous relationships remain explicit. Search matches all terms across entity
IDs, titles, paths, and bodies. `/` focuses search. Browser back/forward and
shareable fragment URLs preserve navigation; unique IDs remain stable across
file moves after refresh. The navigation drawer also works on narrow screens.

Markdown includes tables, highlighted code and schema fences, and Mermaid diagrams
rendered locally with [Pele](https://github.com/obsidianmd/pele). Diagram source is
always available; rendering errors leave the source and surrounding page readable.
Rendering a diagram does not establish consistency with the specification.
Local Markdown links open other entities or supporting files, including section
fragments. Native JSON/YAML contracts are syntax highlighted and show backlinks.
Files under the specification root and explicitly referenced native files are
available; arbitrary filesystem paths are rejected. Supporting text files have a
4 MiB reader limit, and images an 8 MiB limit. Entity bodies and the introduction
are loaded into the graph snapshot without a size limit; the supporting-file
limit does not bound snapshot memory or browser rendering. Source Markdown remains available, and
HTML is sanitized before display. All rendering assets are bundled; no CDN or
second rendering service is required.

The reader is read-only. Use **Refresh** after external edits; there is no file
watcher. A failed refresh preserves the previous usable snapshot. It checks graph
structure and local references on load, but does not run contract meta-validation
or establish prose consistency. Use `intent validate` for contract checks.

## Markdown references

The graph reference checker uses a small scanner for single-line `[label](destination)` links and
plain ATX headings (`# Heading` through `###### Heading`); it does not parse or
render general Markdown. Fenced and indented code, single-line backtick spans,
and image destinations do not create reference edges. Reference-style links and
definitions, nested labels, link titles, escaped destinations, and multiline links
are outside the supported syntax. Recognized unsupported inline forms produce
`link_syntax` findings. Percent-encode spaces and parentheses in destinations.
Other prose remains opaque. URLs with a scheme
(including `https:` and `mailto:`), and network-path URLs beginning with `//`, are
external citations and are not traversed or fetched.

Local paths are relative to the source file. Percent-encoded paths and fragments
are decoded as UTF-8; a query-string component is ignored for file lookup. Empty
paths refer to the current file. A resolved entity reference uses the target's
front matter ID, while preserving its path, destination text, and optional section.
Files outside the specification may be referenced, but do not become entities.

Fragments identify Markdown headings. The supported heading convention is:

1. Take the plain heading text, remove optional space-separated closing hashes,
   and lowercase it. Inline formatting is not interpreted.
2. Preserve Unicode alphanumeric characters, `_`, and `-`; turn each whitespace
   character into `-`; remove other characters.
3. Repeated anchors receive `-1`, `-2`, and so on, skipping names already used.

Fragment matching is case-sensitive after URL decoding. Setext headings, custom
heading attributes, raw HTML anchors, and fragments in non-Markdown files are not
supported. Ordinary local file links are
checked for regular-file targets; directories are invalid destinations. A fragment into an external Markdown file is checked by
reading its headings, without adding it to the specification graph.

## Mermaid diagrams

Author for human readers with compact text and focused diagrams. Default to a
diagram for nontrivial interactions, lifecycles, or decisions; skip it when compact
text is clearer. Use closed `mermaid` fences. Prefer sequence diagrams for
interactions between actors and capabilities; state diagrams, flowcharts, and
other views can clarify lifecycles, decisions, or domain relationships. Keep each
diagram with the behavior it describes and use the specification's terminology.
Mermaid's [sequence syntax guide](https://mermaid.js.org/syntax/sequenceDiagram.html)
describes participants, messages, alternatives, loops, and parallel activity.

State whether a diagram illustrates one scenario or expresses a general rule.
Reconcile it with the prose, keeping obligations, assumptions, error behavior, and
open questions explicit. Diagram participants should describe domain roles or
external boundaries rather than prescribe internal classes, tables, or services.

Inspection commands return Mermaid blocks as original Markdown. The web reader
renders them with Pele. `intent validate` checks fences in loaded entity bodies
and the root `README.md` using the same bundled [Pele parser](https://pele.run/api#parse),
without rendering or starting Node, Chrome, or a server. Diagram labels and arrows
do not create graph relationships.
Put ordinary file links outside the fence so the reference checker can see them.
See the skill's [diagram guide](skills/intent-specs/references/diagrams.md) for a
sequence example and authoring guidance.

Recognized blocks use standalone, unquoted backtick or tilde fences with fewer
than four leading spaces and `mermaid` as their first info word. List/blockquote
containers are outside this scanner's supported subset. It skips indented code
and examples nested inside another fence. Unclosed Mermaid fences fail validation. Parser syntax/model errors have
file locations translated from the diagram into the Markdown, including front
matter offsets. This checks parser acceptance, not behavioral correctness or
agreement with prose. It does not validate other Mermaid implementations or
guarantee that SVG layout will succeed.

`data.diagrams` reports each block's source, parser version, detected diagram type,
and `checked`/`valid` flags. Text output includes `Diagram` rows. Unsupported types,
parser limits, and engine failures are explicit unchecked errors and make validation
fail; they are not mislabeled syntax errors. Pele's default 50,000-character and
edge/nesting limits apply; the embedded engine also limits memory to 64 MiB and
execution to two seconds per parser operation.

Coverage exposes `mermaid_scan_complete`, the number of recognized
`mermaid_diagrams`, and `mermaid_diagrams_checked`. `mermaid_checked` is true only
after validation can scan the inputs completely and check every block; a diagnosed
syntax error is checked but invalid. Queries scan as their existing load mode
requires, preserve source, and do not run this parser.

## Validation

The first implementation checks schema shape, duplicate IDs, typed endpoint
existence and types, duplicate and self relationships, cycles in `part_of` and
`refines`, and broken local file or heading links. Ordinary reference cycles are
allowed. Failed file reads and ambiguous references remain visible.

`intent validate` also checks explicitly authored JSON Schema contracts, as
described below. Ordinary queries do not run contract validation.

Structural validation does not establish that prose is consistent, refinements
are sufficient, assumptions are true, or an implementation matches its intent.
The agent and user still review those questions together. Open questions in prose
are preserved; they are not automatically resolved or treated as accepted policy.

### JSON Schema contracts

Contracts can be native files or small schema blocks embedded in entity bodies.
Native files named `*.schema.json`, `*.schema.yaml`, or `*.schema.yml` are checked
when they are under the specification root or referenced by an entity or entry
page. A file
referred to more than once is checked once. Files may live in a directory such as
`specs/contracts/`; they do not have Intent front matter or become graph entities.
Other JSON/YAML files are not automatically treated as schemas.

Embedded schemas use closed fences explicitly labelled `json-schema` or
`yaml-schema`. This is an example of an embedded contract:

````markdown
```json-schema
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "properties": {"name": {"type": "string"}},
  "required": ["name"]
}
```
````

Ordinary `json` and `yaml` fences remain examples rather than schema declarations.
Schema blocks within a longer enclosing example fence are ignored. Tagged schema
blocks must have closing fences. Contract/reference inspection uses the small
scanner; the browser's Markdown renderer is separate from validation.

The bundled `jsonschema` library checks contract keyword shapes against embedded
meta-schemas for Drafts 4, 6, 7, 2019-09, and 2020-12. Declare the dialect through
`$schema`; if absent, Draft 2020-12 is used and reported as the default. Unknown
or malformed dialect declarations produce findings. Boolean schemas are supported
in dialects that allow them.

Embedded resources are checked separately, using their declared dialect or
inheriting the containing dialect. This supports compound schemas with mixed
dialects. Resource discovery follows schema-valued keywords for the active draft;
objects inside examples, defaults, and unknown annotations remain data. Unknown
embedded dialects fail validation rather than falling back to the outer dialect.

JSON validation's `data.schemas` contains each source location, effective dialect,
whether it was declared or defaulted, and whether the check ran and passed. Schema
checks also include `resources`, with each resource's JSON Pointer, dialect,
declaration or inheritance source, and check outcome. A source is fully `checked`
only if every discovered resource could be checked. Schema
parse errors carry source locations; meta-schema findings include a JSON Pointer
in `location.field`. Inline findings also identify the containing entity. Invalid
contracts fail the existing repository validation command with exit code 1.
Text validation reports the same source locations, dialects, and check outcomes,
including embedded resources and declared, defaulted, or inherited dialects.

Coverage reports `json_schemas_checked`, root `schema_files_discovered`, the number
of schema sources and sources checked, and explicit false values for payload,
application-reference, and OpenAPI checks. Meta-schema validation does not resolve
application `$ref` targets or validate examples, nor does it establish that a
schema describes the intended interface. No resources are fetched. Whole OpenAPI
or AsyncAPI documents require their own format-specific validation; they must not
be mislabelled as native JSON Schemas. There is no standalone schema command.
An explicit `$schema` declaration takes precedence over API-like annotation names;
otherwise API version, info, and interface sections together identify an API
description. Merely using a keyword named `openapi`, `swagger`, or `asyncapi` does
not disqualify a JSON Schema.

Linked native contracts are checked from their resolved filesystem paths even
when duplicate source IDs prevent semantic traversal of those reference edges.

## Reading strategy and implementation

The loading strategy is inspired by the sibling `../ticket` repository's buffered
metadata reads and selected-body loading:

- `list` without `--text` or `--body` stops after front matter. `get` reads headers
  to resolve stable IDs and then loads only the selected body.
- Edge queries restricted to typed relationships also read only front matter.
- Search, full edge queries, traversal, and validation read each entity body once
  and scan file references, plain section headings, and labelled schema blocks
  without rendering. Only `validate` checks collected schema contracts and
  parses Mermaid diagrams.
- IDs, paths, outgoing edges, and incoming edges are indexed in memory. Hierarchy
  checks use iterative DFS so deep chains do not depend on call-stack depth.
- Each invocation rebuilds from files. There is no persistent cache or index to
  synchronize with agent edits.
  Inspection commands exit after returning results; `serve` stays running.

The web server retains its loaded graph and entity bodies in memory. The browser
fetches selected documents, renders them, and caches those responses until
Refresh rebuilds the snapshot. Native supporting files are read on demand.
The agent-facing inspection commands retain their metadata-only and selected-body
reading paths and return original Markdown.

The implementation is split into front matter/file loading (`store`), Markdown
inspection (`markdown`), graph indexes and checks (`graph`), shared types (`model`),
the CLI operations (`main`), text/JSON output (`output`), and the local server
(`web`). Browser sources are in `web/src`, with generated assets in `web/dist`.
The Rust executable embeds those assets, so building and running the reader does
not require Node.js. To change the frontend:

```sh
npm --prefix web ci --ignore-scripts
npm --prefix web run build
npm --prefix web test
cargo test --locked
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
```

Browser tests require Playwright's Chromium (`cd web && npx playwright install chromium`).
Rebuild the assets before rebuilding Rust, and include the generated `web/dist`
files with frontend changes. Third-party rendering licenses are bundled in
[web/dist/licenses.txt](web/dist/licenses.txt) and served at `/assets/licenses.txt`.

## Agent skills

Two reusable skill bundles live in [skills](skills):

- [intent-specs](skills/intent-specs/SKILL.md) covers the v2 model, authoring and
  review guidelines, and selective use of the read-only CLI.
- [intent-from-code](skills/intent-from-code/SKILL.md) builds on that skill to
  explore an existing application and interview its user while developing specs
  sufficient to reproduce the agreed behavior and external contracts.

Keep both directories together as siblings when distributing or installing them;
the reconstruction skill explicitly loads the general skill. Its coverage review
uses an operation compatibility matrix to reconcile consequential distinctions
against the written specification, including intentional changes and exclusions.
It distinguishes accepted intent from source observations, suspected defects,
open questions, and deliberately flexible implementation choices.
Its interface guide explains how to infer missing contracts from the application
and its callers, then express them as native contracts or small inline schemas
without mistaking observed examples for complete interface definitions. Each
schema identifies its role and validation entrypoint; definition libraries do
not stand in for complete operation validators.

Example requests:

```text
Use $intent-specs to specify this behavior and reconcile affected requirements.
Use $intent-from-code to explore this application and interview me about a specification for its replacement.
```

## Development

```sh
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
```

`make all` runs those checks and produces the release binary. Integration tests
exercise the real CLI, partial repositories, graph invariants, Markdown links,
query scope, metadata-only reading, and the read-only contract.
