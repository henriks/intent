---
id: REQ-cli-contract
type: requirement
title: Preserve the public inspection command contract
specifies: [CAP-inspection, CAP-querying, CAP-loading, CAP-validation]
refines: [REQ-inspection]
---

## Commands and defaults

The public executable is `intent`. Global options are `--root DIRECTORY`, `--json`,
and `--pretty` (requires `--json`); they may appear before or after a command.
`--help` and `--version` report usage or version and exit successfully.
Root selection follows [loading](../capabilities/loading.md#discover).

| Command | Arguments and options | Defaults |
| --- | --- | --- |
| `list` | `--type TYPE`, `--text TEXT`, `--body` | All types, no text filter, omit bodies |
| `get ID` | Exact entity ID | Include original body |
| `refs ID` | `--relation RELATIONS` | Outgoing, all edge kinds |
| `backlinks ID` | `--relation RELATIONS` | Incoming, all edge kinds |
| `backlinks --file PATH` | Existing regular file; excludes ID and relation filters | Path relative to working directory |
| `traverse ID` | `--direction DIRECTION`, `--relation RELATIONS`, `--depth N` | `both`, all edge kinds, depth 2 |
| `validate` | No command options | Full structural, declared-schema, and Mermaid checks |
| `serve` | `--port N`; excludes JSON output flags | Localhost port 7331; 0 chooses a port |

Types are `concept`, `capability`, `requirement`, `assumption`, and `decision`.
Relations are `part_of`, `specifies`, `refines`, `assumes`, `addresses`, and `reference`.
Relations can be repeated or comma-separated; directions are `in`, `out`, and `both`.
Depth is a nonnegative integer; zero returns the starting entity and boundary edges.
There is no `query` or mutation command. The [querying capability](../capabilities/querying.md)
defines selection, ordering, resolution, and traversal behavior; the
[reader](../capabilities/reading.md) defines serving and navigation.

## Output and exit status

[Output](output.md) defines concise text and the optional structured response.
For inspection commands, stdout contains one selected-format response. Argument
syntax failures use stderr and exit 2 without a response envelope. Server startup
prints its local URL; startup errors use stderr and exit 2.

| Exit | Meaning |
| --- | --- |
| 0 | Inspection executed, even with explicit partial results; or validation passed |
| 1 | Validation found errors |
| 2 | Root or entity/file lookup failed, arguments were invalid, or the operation could not execute |

Error prose and help formatting are not exact byte contracts. Public names,
defaults, response fields, exit distinctions, and original body bytes are.
