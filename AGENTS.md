This project uses a CLI ticket system for task management. Run `tk help` when you need to use it.

## Testing

Always run `go test ./...` after any code changes. The test suite covers form building, field categorization, column layout, and apply/result logic.

## TUI

The TUI uses `bubbletea` v1 with `bubblezone` v1.0.0 for mouse support. Any new panel or interactive element should:
- Call `zone.NewPrefix()` for unique zone IDs
- Wrap clickable lines in `zone.Mark(zoneID, content)` in `View()`
- Handle `tea.MouseMsg` in `Update()` using `zone.Get(id).InBounds(msg)`
- Tests that use `zone.NewPrefix()` need `zone.NewGlobal()` in `TestMain`
