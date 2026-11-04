# Using the Intent v2 CLI where it helps

## Select a compatible executable

Prefer an existing `intent` on PATH, or a known local v2 executable. Run
`intent ontology` to verify the v2 JSON envelope and the capability, requirement,
and assumption types. `intent --help` describes the installed command syntax.
An old v1 executable may exist on PATH; do not use its mutation workflow.

If no compatible executable is available, read and edit files directly using the
authoring guide. Report that CLI validation was not performed. Tool installation
is not a prerequisite for a specification conversation, and is not implicitly
required by this skill.

## Choose a query for a question

Examples below use `intent` to stand for the compatible executable. `--root`
names the specification directory itself. It can be omitted when discovery finds
the correct `.intent` directory; an explicit root is useful in monorepos or when
the working directory differs from the application being specified.

```sh
# Discover the actual ontology. No specification directory is needed.
intent ontology

# Find relevant entities. Every text term must match ID, title, or body.
intent --root .intent query --type capability
intent --root .intent query --text "invitation recipient"
intent --root .intent get CAP-invitations

# Which obligations govern a capability? Which assumptions does one rely on?
intent --root .intent backlinks CAP-invitations --relation specifies
intent --root .intent refs REQ-admission --relation assumes

# Prose references and typed edges together, including incoming mentions.
intent --root .intent refs CAP-invitations
intent --root .intent backlinks CAP-invitations

# Context, with visible traversal boundaries. Expand only as needed.
intent --root .intent traverse CAP-invitations --direction both --depth 2
intent --root .intent traverse REQ-admission --direction in --relation refines --depth 1

# Graph and supported contract checks after a coherent edit batch.
intent --root .intent validate
```

Relationship filters can be repeated or comma-separated. Names are `part_of`,
`specifies`, `refines`, `assumes`, and `reference`. With no filter, edge queries
include all kinds. IDs must match exactly. Do not resolve an ambiguous ID by
guessing which file was intended.

Use a direct read for a file already known to be relevant. Use the utility for
discovering relevant entities, references, hierarchy context, and checking a batch
of edits. There is no need to run every command for every edit.

Metadata queries and typed-only edge queries avoid loading all bodies. Add
`--body` to `query` when full text is needed in the result. `get` includes the
original body. Traversal includes bodies for reached entities. The CLI does not
render Markdown or edit any files.

`validate` also checks recognized JSON Schema contracts: `*.schema.json`,
`*.schema.yaml`, and `*.schema.yml` under the root or linked by entities, and closed
`json-schema` or `yaml-schema` fences in entity bodies. Other commands do not run
these checks. Prefer explicit `$schema` dialects; an omission defaults to Draft
2020-12 and is reported. Inspect `data.schemas` for source and dialect information.
There is no standalone JSON Schema validation command.

Inspect `coverage.json_schemas_checked` before claiming contract validation. The
bundled checks cover meta-schema validity, not payload examples, application
reference resolution, or whole OpenAPI documents; coverage reports those limits.
Ordinary JSON examples are not schemas. Use format-specific tooling for additional
checks where it is available and relevant.

## Interpret the response

JSON is the default; there is no required `--json` flag. `--pretty` is available
for human inspection.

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
invalid. Usage errors are on stderr. Inspect the JSON, not just the exit code.

Resolve failures introduced by the current edit. Report unrelated existing
failures without expanding the assignment. Never call a failed or unavailable
validation a pass. A successful structural check does not validate prose
consistency, completeness, environmental truth, or implementation behavior.
