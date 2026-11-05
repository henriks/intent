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
does not render Markdown or change specification files. The separate `browse`
command provides an interactive Markdown reader; it requires a terminal and does
not accept the JSON output flags.
