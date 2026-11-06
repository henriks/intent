---
id: REQ-output
type: requirement
title: Return concise text for agents and optional structured JSON
specifies: [CAP-inspection]
refines: [REQ-inspection]
---

## Statement

Commands return concise, command-specific plain text by default. Entity listings
use rows containing ID, type, title, and path. Entity reads include metadata and
the unescaped original Markdown body. Relationship queries show one edge per
line, with its resolution and source location. Traversals include reached
entities, edges, frontier IDs, and boundary edges. Validation reports counts,
schema check outcomes, and located diagnostics.

Every response identifies its root, scope, completion state, and checks attempted
or omitted. Partial results, ambiguous IDs, unavailable bodies, and traversal
limits remain explicit. Text outside original bodies escapes control characters
so values cannot introduce additional output rows. Empty results remain visible.

`--json` selects the structured v2 response envelope. `--pretty` indents JSON and
requires `--json`. Both formats describe the same operation and retain its exit
status. Failures use the selected format; argument syntax errors remain on stderr.
JSON is the interface for scripts requiring exact structured fields. Text output
does not render Markdown or change specification files. The separate `serve`
command provides a local web reader and does not accept the JSON output flags.

## JSON envelope

The [common response schema](../contracts/response.schema.json) is the validation
entrypoint for envelope shape, coverage, and findings. It intentionally leaves
command-specific `scope` and `data` interiors to the descriptions below. It does
not validate every nested entity, edge, schema-check, or diagram-check projection.
The [CLI contract](cli-contract.md) defines command grammar, defaults, and exit codes.

| Field | Meaning |
| --- | --- |
| `version` | Integer 2 |
| `command` | Executed inspection command name |
| `root` | Selected absolute root, or supplied root/null when discovery fails |
| `scope` | Operation and filters; details below |
| `ok` | Operation executed; for validation, all structural checks passed |
| `complete` | `ok`, no errors in checked data, and no omitted traversal reachability |
| `coverage` | Counts and attempted checks, or null when discovery fails |
| `data` | Command result, or null on operation failure |
| `findings` | Located errors; codes are stable, messages are explanatory |

`coverage` names file/entity counts, metadata, typed links, Markdown/entry-page
checks, schema sources and checked counts, and Mermaid scan/check counts. A true
flag concerns that operation's input scope. Application schema reference resolution,
payload examples, and OpenAPI validation are explicitly unchecked. Partial results
and check coverage must be interpreted together.

## Command payloads

| Command | `scope` | `data` |
| --- | --- | --- |
| `list` | `mode: repository`, requested `type`/`text` or null | `entities` array |
| `get` | `mode: entity`, `root_id` | `entity` object |
| `refs` / entity `backlinks` | `mode: edges`, `root_id`, `direction`, `relations` | Starting `entity` ID and `edges` array |
| file `backlinks` | `mode: edges`, `file`, `direction: in`, `relations: [reference]` | Resolved `file` path and `edges` array |
| `traverse` | `mode: neighborhood`, `root_id`, `direction`, `relations`, `depth`, `truncated` | Starting `root` ID, `entities`, `edges`, `boundary_edges`, `frontier`, `truncated` |
| `validate` | `mode: repository`, `semantic_review: false` | `valid`, `errors`, entity/edge counts, `schemas` and `diagrams` arrays |

An empty relation filter array means all kinds. A lookup failure uses
`scope.mode: lookup`; discovery failure uses `scope.mode: repository`.

An entity projection has `id`, `type`, `title`, root-relative `path`, and nonempty
typed relationship arrays. Empty relationship fields are omitted. `body` is omitted
when not requested, a string when available, and null on a failed read. `get` fails
if its selected body is unavailable; traversal may expose unavailable bodies.

An edge has `source` ID, nullable `target` ID, `relation`, `resolution`, and
`location`. Resolution is `resolved`, `missing`, `ambiguous`, `invalid`, or `file`.
Reference edges may include `destination`, `target_path`, and `fragment`. Locations
contain `path`, one-based `line` and UTF-8 byte `column`, and an optional metadata
`field`. Findings add `severity`, `code`, `message`, and optional `entity` and
`related` arrays of identifying strings. Paths outside the root are absolute.

Schema and diagram check records retain their source, dialect/parser information,
and checked/valid state as described by [validation](../capabilities/validation.md).
The current schema validates the common envelope only; these per-command records
remain described in prose rather than exhaustive machine-readable operation schemas.
