---
id: CAP-reading
type: capability
title: Read specifications through a graph tree
part_of: [CAP-inspection]
---

## Purpose

Let a person explore specification behavior without knowing the physical file
layout. The tree is a navigable view of the graph, with a rendered Markdown
preview of the selected entity. Reading does not author or reorganize files.

## State

The loaded graph, root sections by entity type, expanded graph occurrences,
selection, pane focus, preview scroll position, and structural findings.

## Actions

### Open

`intent browse` opens a terminal reader using the normal root selection rules.
Root sections are Capabilities, Requirements, and Assumptions, in that order.
Capabilities without a resolved `part_of` parent and Requirements without a
resolved `refines` parent are hierarchy roots. Assumptions are roots because they
have no hierarchy relation. Sort each section by title, then ID and source path.
Start with root entities visible and collapsed. An empty section is explicit.

Invalid parents, duplicate IDs, and cyclic hierarchies must not hide loaded
entities. Show findings and promote entities unreachable from hierarchy roots
into their type's root section. Preserve separate instances for duplicate IDs.

### Explore

Expand an entity to inspect its incoming and outgoing graph relationships,
labeling the relation and direction. Composition children and refinements appear
before other relationships. Shared entities may occur under several branches;
returning to an entity already in the current branch is a terminal backreference.
This does not make ordinary reference cycles invalid or infer containment from
non-hierarchy relationships. Missing, ambiguous, invalid, and file edges remain
visible as terminal entries rather than being followed.

### Read

Selecting an entity shows its identity, type, title, path, typed relationships,
and rendered Markdown body. Support headings, lists, code, links, and tables.
Render Mermaid source as a code block, without diagram rendering or validation.
Sanitize terminal controls in displayed content without modifying source files.
Distinguish unavailable bodies from empty bodies. Reflow and bound scrolling
against the actual preview width and height after a resize.

### Navigate and refresh

Use arrows or j/k to move, h/l to fold and expand, Tab to switch tree/preview
focus, PageUp/PageDown or u/d to scroll, r to reload files, and q or Ctrl-C to
quit. A reload updates the graph and invalidates preview caches. Report failed
reloads while preserving the previous usable view. Opening requires an interactive
terminal, and terminal settings are restored on exit or errors.
