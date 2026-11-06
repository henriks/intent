---
id: int-ioxf
status: closed
deps: []
links: []
created: 2026-11-06T21:56:48Z
type: task
priority: 2
assignee: Henrik Saksela
---
# Resolve independent review findings and improve complete authoring example

Preserve reader heading anchors; reject directory links consistently; clarify supporting-file size limits; correct relation vocabulary; add complete worked specification and bounded Decision outcomes; reduce duplicated authoring guidance; document self-spec interface coverage and contracts; verify and independently rereview.


## Notes

**2026-11-06T22:09:37Z**

Resolved four initial findings: preserve original heading anchors while moving H1; reject directory references; document supporting-file-only size limits; include addresses filter. Added complete inbox example, paired bounded Decision outcomes, authoritative authoring links replacing duplicated v2/example guidance, and self-spec CLI grammar/defaults/exit codes plus common response schema and explicit coverage boundary. Independent review_fixes_a/b/c each read example introduction and linked definitions before source context, then derived 512/513, duplicate, restart, concurrency and failure behavior without material gaps. Example corpus SHA-256 c4f81d09e1f6289447e74cd5124516763adefc78f34f82a62cfb85685711521c (sorted relative path + NUL + contents). Review found linked moved-H1 navigation and Unicode anchor differences; corrected page-container link delegation and Unicode Alphabetic/Number/White_Space parity, with CLI and browser regressions. All three reviewers report no remaining findings in final focused rechecks. This is sample-example evidence, not reconstruction completion for Intent. Validation: 63 Rust tests, 12 browser tests, fmt, strict Clippy, both skill validators; own specs 18 entities/62 edges/1 schema/1 Mermaid and example 9 entities/34 edges/2 schemas/1 Mermaid valid. Installed skill bundles synchronized after checking independent changes.
