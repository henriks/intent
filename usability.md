# Usability Review

Review of the `intent` TUI for efficient, intuitive use by a developer.
Scope: achieving the application's current goals, not new features.

---

## Critical

### 1. Save errors are silently swallowed

`detail.go` emits `SavedMsg` and the status bar shows "Saved {ID}" even when `WriteArtifact` fails. The user believes their edit was persisted when it was not. The in-memory state may now disagree with the on-disk state.

**Fix:** Check the error from `WriteArtifact`. On failure, show an error message in the status bar and do not emit `SavedMsg`.

### 2. Search results are invisible past the render limit

`search.go` caps rendered results at `maxVisible` but allows the cursor to move beyond that. The user can arrow-down into items that are never drawn, then press Enter on an invisible selection.

**Fix:** Either cap cursor movement at `maxVisible`, or implement viewport scrolling for results (offset the rendered window to follow the cursor).

### 3. "More results" counter is wrong for counts >= 10

`search.go` line 117 uses `string(rune('0'+remaining%10))`, which converts only the ones digit. 15 extra results render as "…5 more". 10 extra results render as "…0 more".

**Fix:** Replace with `fmt.Sprintf("%d", remaining)`.

### 4. Tree collapse can silently shift the cursor to a different node

Pressing `h`/Left to collapse a directory re-flattens the tree but does not adjust the cursor index. If the cursor was on a child of the collapsed directory, it now points at a completely different node. No `SelectArtifactMsg` is emitted afterward, so the detail panel shows a stale artifact.

**Fix:** After collapse/expand, clamp the cursor (as `Rebuild` does), call `ensureVisible`, and emit a selection update.

---

## High

### 5. No "back" step in the new-artifact wizard

The multi-step dialog (Type → Title → ID → Feature → Confirm) has no way to go back to a previous step. A mistake on step 1 forces the user to Esc and restart from scratch.

**Fix:** Add a Backspace or Shift+Tab binding to go to the previous step.

### 6. No error feedback when pressing action keys with no artifact selected

Pressing `e` (edit metadata) or `b` (edit body) in the detail panel when no artifact is loaded does nothing — no message, no hint. The user does not know whether the key is wrong, the panel is wrong, or the feature is broken.

**Fix:** Show a transient message like "No artifact selected" in the status bar.

### 7. ID reference fields have no autocomplete or validation

IDRef and IDRefList fields (e.g. `touches`, `feature`, `specified_by`) are edited as plain text inputs. The user must know and type exact artifact IDs. Typos silently create broken references that only surface during validation.

The schema already carries `AllowedTargetTypes` for each ref field — this data is available but unused by the form.

**Fix:** At minimum, show available IDs as hint text or a selectable list (similar to the parent-feature selector in the new-artifact dialog).

### 8. Status bar hints are static and misleading in edit mode

The right side always shows `tab:pane  /:search  e:edit  ?:help  q:quit`. In edit mode, `q` types the letter 'q', not quit. The hints are actively wrong.

**Fix:** Swap the hint text based on the current mode. In edit mode show `Ctrl+S:save  Esc:cancel`. In view mode show the current text.

---

## Medium

### 9. Transient status messages never auto-clear

"Saved FEAT-foo", "Repository reloaded", etc. persist in the status bar indefinitely until the next artifact selection. If the user saves and then continues reading, the stale message remains.

**Fix:** Clear the message after a few seconds using a `tea.Tick`, or clear it on the next key press.

### 10. Focus routing on overlay/panel close is inconsistent

| Action | Focus returns to |
|---|---|
| Search → select result | Detail |
| Search → Esc | Tree |
| New artifact → Esc | Tree |
| Bottom panel → Esc | Detail |

If the user was focused on the detail panel when they opened a dialog, canceling sends them to the tree. This is disorienting.

**Fix:** Remember the previous focus and restore it on cancel/close.

### 11. Tree cursor on a directory leaves detail panel stale

Moving the cursor from an artifact to a directory node does not clear or update the detail panel. The tree cursor is on a folder, but the detail panel still shows the previous artifact. There is no visual cue that they are now out of sync.

**Fix:** Either clear the detail panel when the cursor leaves an artifact node, or show a subtle "(parent directory)" indicator.

### 12. Header-skipping in refs/impact panels can strand the cursor on a header

If the last entry in the list is a section header (e.g. only one type group with items, followed by an empty-group header), pressing Down lands the cursor on the unselectable header with no way to advance. The cursor is visually highlighted but Enter does nothing.

**Fix:** Prevent the cursor from moving to a header if there is no selectable item after it.

### 13. Impact panel hardcodes depth=1 without telling the user

The panel shows only immediate neighbors but the header just says "Impact: {ID}", implying full impact analysis. A user may believe they are seeing transitive dependencies.

**Fix:** Label it "Neighbors (depth 1)" or make the depth configurable with a key binding.

---

## Low

### 14. Search lacks j/k; list panels lack Ctrl+P/Ctrl+N

Search uses `up/down` + `ctrl+p/ctrl+n` for navigation. Validation, refs, and impact use `up/down` + `j/k`. The inconsistency is jarring when switching between panels. (Search can't use `j/k` since those are text input — that's fine, but the list panels should also support `ctrl+p/ctrl+n`.)

### 15. Narrow terminals can produce negative panel dimensions

`treeWidth()` has a minimum of 20. On a terminal narrower than ~25 columns, `detailWidth` goes to zero or negative. `bottomHeight()` has a minimum of 8, which can exceed `mainHeight` on short terminals. No guards exist.

**Fix:** Clamp `detailWidth` and `detailHeight` to a minimum (e.g. 10), and show a "terminal too small" message when the threshold is not met.

### 16. Orphaned `.md` files in the tree look like normal nodes

A `.md` file in the intent directory that fails to parse (or is not a valid artifact) appears in the tree but is not selectable — Enter does nothing. There is no visual distinction from real artifact nodes.

**Fix:** Render orphaned files with muted/dimmed styling, or omit them from the tree.

### 17. Selection highlight color is duplicated across 5 files

The `#3A3A5C` selection background is hardcoded in `tree.go`, `search.go`, `validation/panel.go`, `refs/panel.go`, and `impact/panel.go`. Changing it requires editing all five.

**Fix:** Add `ColorSelection` to `styles/styles.go` and reference it everywhere.

### 18. Keys.Edit, Keys.EditBody, Keys.Save, Keys.Cancel are defined in keys.go but never matched

The detail panel and dialog create their own inline `key.NewBinding()` calls instead of using the centralized `Keys` struct. The bindings in `keys.go` are dead code that will drift from the actual behavior.

**Fix:** Use `Keys.Edit`, `Keys.EditBody`, `Keys.Save`, `Keys.Cancel` in the detail and dialog panels.

### 19. Dark-background assumption with no light-mode support

All colors are hardcoded hex values optimized for dark terminals. `ColorMuted (#6C6C6C)` on a light background is nearly invisible. `ColorBright (#DCDCDC)` on a white background is unreadable.

### 20. `updateStatusBarMode()` mutates a copy in `View()`

`View()` has a value receiver, so `a.updateStatusBarMode()` mutates a local copy. It works because it is called every render, but it is misleading — it looks like persistent state mutation. It should be moved to `Update()`.
