This project uses a CLI ticket system for task management. Run `tk help` when you need to use it.

## V2 scope

This branch is the Rust v2 CLI. Read `v2.md` for the model and authoring guidelines
and `README.md` for the implemented contract. The Go application and TUI are in
Git history. V2 includes a read-only local web reader with rendered Markdown,
Mermaid diagrams, and highlighted contracts. There is no terminal UI.

Agents edit specification files directly. Keep the CLI read-only unless the user
explicitly expands its scope. Preserve usable queries on incomplete repositories;
report diagnostics, ambiguity, coverage, and traversal boundaries explicitly.

## Testing

After code changes, run `cargo test --locked`. Before finishing, also run
`cargo fmt --check` and `cargo clippy --locked --all-targets -- -D warnings`.
Keep CLI examples and format documentation current. Use meaningful integration
tests for new observable behavior and graph invariants.
For web-reader changes, build assets with `npm --prefix web run build` and run
`npm --prefix web test`. The checked-in assets are embedded in the Rust binary.

When working on historical v1 Go code, run `go test ./...` as required by its
original instructions.
