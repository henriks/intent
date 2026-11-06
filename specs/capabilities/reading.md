---
id: CAP-reading
type: capability
title: Read specifications through a local website
part_of: [CAP-inspection]
---

## Purpose

Let a person explore specification behavior without knowing the physical file
layout. A local website combines hierarchy navigation, graph relationships,
rendered Markdown, diagrams, and readable contracts. Reading does not author or
reorganize files.

The introduction teaches the [specification](../concepts/specification.md) and
connects its Concepts and capabilities. A reader follows those explanations into
individual [entities](../concepts/entity.md), or uses the [graph](../concepts/graph.md)
as another route to related material. The tool presents these descriptions;
authors and reviewers remain responsible for their explanatory quality.

## State

The loaded graph, root sections by entity type, expanded hierarchy occurrences,
selected document, search terms, navigation history, and structural findings.

## Actions

### Open

`intent serve` starts a read-only HTTP server using normal root selection rules.
Bind to localhost and print its URL. Use port 7331 by default; `--port` selects
another port and zero selects an available port. Ctrl-C stops the server. The
reader works with bundled assets, without an external rendering service or CDN.

Open the root `README.md` introduction first. It narrates the application and links
into its capabilities, without becoming an entity. Keep Introduction and Graph
overview navigation available. If the entry page is missing, show the graph and
the missing-file finding; if it is unreadable, show the read error and keep graph
navigation available.

Root sections are Concepts, Capabilities, Requirements, Assumptions, and Decisions, in that order.
Capabilities without a resolved `part_of` parent and Requirements without a
resolved `refines` parent are hierarchy roots. Concepts, Assumptions, and Decisions are roots
because they have no hierarchy relation. `addresses` connects a Decision to its
Requirements without making it their child. Sort by title, then ID and source path.
Start with root entities visible and collapsed. An empty section is explicit.

Invalid parents, duplicate IDs, and cyclic hierarchies must not hide loaded
entities. Show findings and promote entities unreachable from hierarchy roots
into their type's root section. Preserve separate instances for duplicate IDs.

### Explore

Expand sidebar entries to follow composition children and refinements. Shared
entities may occur under several parents; returning within a branch is a
backreference. Other incoming and outgoing relationships appear on the selected
page, labeled by relation and direction. This does not make ordinary reference
cycles invalid or infer containment from non-hierarchy relationships. Missing,
ambiguous, and invalid targets remain explicit.

Search entity IDs, titles, paths, and bodies using all supplied terms. Follow
relationships and local Markdown links to other entities, section fragments,
and supporting files. List supporting files independently of their references;
native contracts show backlinks. Only files under the specification root or
explicitly referenced native files are available, not arbitrary filesystem paths.

### Read

Selecting an entity shows its identity, type, title, path, typed relationships,
and rendered Markdown body, with a table of contents. Support headings, lists,
code, links, and tables. Highlight schema fences and native JSON/YAML contracts.
Preserve heading targets and duplicate-heading numbering when an opening title
is displayed in the page header instead of the body.
Render Mermaid diagrams and preserve their source. Diagram failures show an error
and source without making the surrounding page unreadable. Rendering does not
validate diagram semantics. `intent validate` checks parser acceptance separately,
without establishing behavioral meaning or agreement with prose.

Sanitize displayed HTML without modifying source files. Keep original Markdown
available. Distinguish unavailable bodies from empty bodies and expose structural
findings. Adapt navigation and document layout to narrow browser windows.

Supporting text files have a 4 MiB reader limit and images an 8 MiB limit.
Entity bodies and the introduction are loaded into the graph snapshot without
a size limit; these supporting-file limits do not bound snapshot memory or
browser rendering.

### Navigate and refresh

Browser back and forward preserve navigation. A link to a unique entity ID keeps
working after its file moves and the graph is refreshed; duplicate IDs preserve
separate file identities. Refresh rereads files while retaining the selected
document when possible. Report failures while preserving the previous usable
snapshot. Use [manual refresh](../decisions/manual-refresh.md) to pick up external
edits. Loading the reader checks graph structure and local links; full schema
meta-validation remains the responsibility of `intent validate`.
