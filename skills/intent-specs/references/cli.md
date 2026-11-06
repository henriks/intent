# Using the Intent v2 CLI where it helps

## Select a compatible executable

Prefer an existing `intent` on PATH, or a known local v2 executable. Check
`intent --version` and `intent --help` against the documented v2 read-only inspection
and validation commands. Help describes the installed command syntax.
An old v1 executable may exist on PATH; do not use its mutation workflow.
For Concept support, check that `intent list --help` includes `concept` among the
type values. An older v2 build may lack it; use a compatible build or report the
unavailable check rather than reclassifying Concepts as another entity type.

If no compatible executable is available, read and edit files directly using the
authoring guide. Report that CLI validation was not performed. Tool installation
is not a prerequisite for a specification conversation, and is not implicitly
required by this skill.

## Choose an operation for a question

Examples below use `intent` to stand for the compatible executable. `--root`
names the specification directory itself. Without `--root` or `INTENT_ROOT`, the
CLI searches the current directory and its ancestors for the nearest `specs/`.
Use `--root specs` explicitly when useful, or select another directory with
`--root` or `INTENT_ROOT`. An established root can use any directory name.

```sh
# A person can read the graph, Markdown, diagrams, and contracts in a browser.
intent --root specs serve

# Find relevant entities. Every text term must match ID, title, or body.
intent --root specs list --type capability
intent --root specs list --text "invitation recipient"
intent --root specs get CAP-invitations

# Find canonical domain definitions and where they are mentioned.
intent --root specs list --type concept
intent --root specs get CON-invitation
intent --root specs backlinks CON-invitation --relation reference

# Which obligations govern a capability? Which assumptions does one rely on?
intent --root specs backlinks CAP-invitations --relation specifies
intent --root specs refs REQ-admission --relation assumes

# Which chosen approaches address a requirement?
intent --root specs list --type decision
intent --root specs backlinks REQ-replay-prevention --relation addresses
intent --root specs refs DEC-replay-log-limit --relation addresses

# Prose references and typed edges together, including incoming mentions.
intent --root specs refs CAP-invitations
intent --root specs backlinks CAP-invitations

# Which specification files refer to a native contract?
intent --root specs backlinks --file specs/contracts/invitation.schema.json

# Context, with visible traversal boundaries. Expand only as needed.
intent --root specs traverse CAP-invitations --direction both --depth 2
intent --root specs traverse REQ-admission --direction in --relation refines --depth 1

# Graph and supported contract checks after a coherent edit batch.
intent --root specs validate
```

Relationship filters can be repeated or comma-separated. Names are `part_of`,
`specifies`, `refines`, `assumes`, `addresses`, and `reference`. With no filter, edge queries
include all kinds. IDs must match exactly. Do not resolve an ambiguous ID by
guessing which file was intended.

`list` handles entity listing/search; there is no `query` command or alias.
`backlinks --file PATH` selects an existing file instead of an entity ID. The
argument is a filesystem path relative to the working directory, independently
of `--root`, or an absolute path. Equivalent links and symbolic aliases resolve to
the same target. File mode returns Markdown references only and does not accept
`--relation`. References originate only from the selected specification root.
Ambiguous IDs or invalid heading fragments remain visible. An existing unreferenced
file returns no edges; a missing file or directory fails lookup. This operation
does not search inside schemas or Mermaid blocks.

Use a direct read for a file already known to be relevant. Use the utility for
discovering relevant entities, references, hierarchy context, and checking a batch
of edits. There is no need to run every command for every edit.

Metadata queries and typed-only edge queries avoid loading all bodies. Add
`--body` to `list` when full text is needed in the result. `get` includes the
original body. Traversal includes bodies for reached entities. These inspection
commands return original Markdown and do not edit files. `serve` separately
starts a read-only web reader on localhost (default port 7331; use `--port` to
change it). Open its printed URL. Hierarchy roots are grouped by type; document
pages expose other relationships, local links, contracts, and findings. Search
includes entity bodies. Use Refresh after external edits and Ctrl-C to stop the
server. It does not accept `--json` or `--pretty`.
This is a reading option for a person, not an authoring check. Review narrative
flow directly in the Markdown; authoring does not include browser appearance QA.

Every specification requires a plain Markdown `README.md` at its root. The reader
opens it first; Introduction and Graph overview provide both reading paths.
`validate` reports its absence and checks its local links. Metadata-only commands
check presence without reading the body; `coverage.entry_point_checked` identifies
full checks. It is not an entity or a target ID for queries, and CLI edge queries
remain entity-scoped. Missing introductions leave available entities queryable
with partial status. Create a useful narrative entry page when authoring specs.

Inspection commands return Mermaid blocks as original body text. The web reader
renders them locally with Pele and keeps source available, including on rendering
failure. Their contents do not create graph edges. `validate` parses Mermaid
fences in entity bodies and the root `README.md` with the same bundled Pele parser,
without rendering, browser automation, or a Node runtime. Inspect `Diagram` rows
or `data.diagrams` for parser/type, source, and checked/valid status. Syntax/model
errors and unclosed fences fail validation. Unsupported types, resource limits,
and engine failures are unchecked errors, not passes. `coverage.mermaid_checked`
requires a complete scan and every block checked; see diagram counts and
`mermaid_scan_complete` for coverage. Parser acceptance does not establish intent
semantics or consistency with prose.

Decisions are readable/searchable entities with outgoing `addresses` links to
Requirements. Each needs at least one target. The reader lists them as roots in
its Decisions section; `addresses` is not containment or proof of satisfaction.
Validation checks endpoints, not the trade-off's merit.

Concepts are readable/searchable entities with stable IDs and ordinary Markdown
references. The reader puts them first, in its Concepts root section. Use
`refs`/`backlinks --relation reference` to find connected definitions and mentions.
Validation checks targets and fragments, not missing introductions or conflicting
meanings in prose. Concepts have no additional typed relationship or hierarchy.

`validate` also checks recognized JSON Schema contracts: `*.schema.json`,
`*.schema.yaml`, and `*.schema.yml` under the root or linked by entities or the
entry page, and closed
`json-schema` or `yaml-schema` fences in entity bodies. Other commands do not run
these checks. Prefer explicit `$schema` dialects; an omission defaults to Draft
2020-12 and is reported. Inspect the `Schema` and embedded `resource` lines for
source and dialect information; `data.schemas` is available with `--json`.
There is no standalone JSON Schema validation command.

Inspect the `Checked` line, or `coverage.json_schemas_checked` with `--json`, before
claiming contract validation. The bundled checks cover meta-schema validity,
not payload examples, application reference resolution, or whole OpenAPI documents;
coverage reports those limits.
Ordinary JSON examples are not schemas. Use format-specific tooling for additional
checks where it is available and relevant.

## Interpret the response

Concise text is the default. Each response identifies `Root`, `Scope`, its status,
file load counts, and `Checked`/`Unchecked` coverage. Listings use rows; entity
reads include metadata and original, unescaped Markdown bodies. Edge lines expose
resolution and source locations. Validation adds located findings and schema
outcomes. No Markdown rendering is performed.

`Complete` applies to the reported operation and checks. `Partial` means the
returned data has errors or omitted traversal reachability; inspect findings and
depth-limit frontier and boundary-edge lines. `Valid`/`Invalid` describe structural
validation, and `Failed` means the operation could not execute. An empty result is
reported explicitly. `Body: unavailable` is a failed read, not an empty body.
Metadata and diagnostics escape controls and backslashes; bodies are verbatim,
following a byte-counted header, with a separator newline added when necessary.

Use `--json` for exact structured fields, or `--json --pretty` for indented JSON.
Both formats describe the same operation and preserve its exit status. The JSON
envelope exposes:

- `ok` reports whether the operation ran. A query can succeed over an invalid
  repository. For `validate`, `ok` means the structural checks passed.
- `complete` is false for errors or a traversal that omitted reachable entities
  at the requested depth. True applies only to the reported operation and scope.
- `coverage` identifies files discovered, entities loaded, and whether metadata,
  typed relationships, and body references were checked.
- `scope` describes filters, directions, and bounds. Traversal also returns
  `frontier` and `boundary_edges`. Increase depth or read particular entities when
  the question requires more context; do not automatically load the whole graph.
- `findings` identify structural failures and their locations. Invalid files and
  unresolved edges remain visible. Missing, invalid, and ambiguous edges are not
  traversed, so they can explain apparent gaps in a neighborhood.

Exit `0` can accompany incomplete query results. Exit `1` means validation found
errors; exit `2` means the operation could not execute or its arguments were
invalid. Usage errors are on stderr. Inspect the response, not just the exit code.

Resolve failures introduced by the current edit. Report unrelated existing
failures without expanding the assignment. Never call a failed or unavailable
validation a pass. A successful structural check does not validate prose
consistency, completeness, environmental truth, or implementation behavior.
