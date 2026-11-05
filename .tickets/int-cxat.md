---
id: int-cxat
status: closed
deps: []
links: []
created: 2026-11-05T07:16:44Z
type: feature
priority: 2
assignee: Henrik Saksela
---
# Replace terminal browser with a local web reader

Remove the TUI and expose a read-only localhost webserver. Preserve typed hierarchy roots and graph navigation; render Markdown and Pele Mermaid diagrams, highlight schema files, support local links, search and diagnostics, and bundle static assets.

## Acceptance Criteria

TUI and terminal dependencies removed; web reader handles graph roots, Markdown/Mermaid/schema rendering and links; no spec mutations; integration and browser tests plus required Rust checks pass.

