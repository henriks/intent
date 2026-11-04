---
id: int-iij7
status: closed
deps: []
links: []
created: 2026-11-04T20:46:26Z
type: feature
priority: 2
assignee: Henrik Saksela
---
# Replace query command with list and add file backlinks

Remove the query command name and alias in favor of list. Extend backlinks with an exclusive --file PATH target, resolving native paths and returning Markdown reference edges from specification entities. Update intent, docs, installed skills, and integration coverage.

## Acceptance Criteria

list retains filtering/body behavior; query is rejected; file backlinks handle canonical paths, external files, ambiguity, and partial repositories; both output formats and required checks pass.


## Notes

**2026-11-04T20:52:19Z**

Implemented list as the sole entity listing/search command; query is rejected. Added backlinks --file PATH with canonical native-path indexing, cwd-relative or absolute targets, source-root scoping, JSON/text file scope, and explicit missing/directory/conflicting-selector failures. Preserves references through duplicate IDs, invalid metadata, bad heading fragments (including invalid UTF-8 fragment encoding), symlink aliases, and non-UTF-8 filesystem names. Kept native contract checking confined to validate. Updated intent, README/v2, both skills and installed guidance. Five new integration tests plus updated existing coverage: 43 tests pass. cargo fmt --check, strict clippy, release build, skill validation and own-spec validation pass. Manual release-file backlinks returned the expected edge.
