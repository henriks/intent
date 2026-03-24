package tui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/hsaksela/intent/repo"
	"github.com/hsaksela/intent/tui/detail"
	"github.com/hsaksela/intent/tui/dialog"
	"github.com/hsaksela/intent/tui/impact"
	"github.com/hsaksela/intent/tui/refs"
	"github.com/hsaksela/intent/tui/search"
	"github.com/hsaksela/intent/tui/statusbar"
	"github.com/hsaksela/intent/tui/styles"
	"github.com/hsaksela/intent/tui/tree"
	"github.com/hsaksela/intent/tui/validation"
	zone "github.com/lrstanley/bubblezone/v2"
)

// Focus identifies which panel has input focus.
type Focus int

const (
	FocusTree Focus = iota
	FocusDetail
	FocusBottom
	FocusSearch
)

// BottomPanel identifies which bottom panel is visible.
type BottomPanel int

const (
	BottomNone BottomPanel = iota
	BottomValidation
	BottomRefs
	BottomImpact
)

// clearMessageMsg is a tick-based message to auto-clear the status bar.
type clearMessageMsg struct{}

const minTerminalWidth = 40
const minTerminalHeight = 12

// App is the root TUI model.
type App struct {
	repo      *repo.Repository
	tree      tree.Model
	detail    detail.Model
	statusBar statusbar.Model

	// Overlay
	search        search.Model
	searchOpen    bool
	helpOpen      bool
	newDialog     dialog.NewArtifactModel
	newDialogOpen bool

	// Bottom panels
	validation  validation.Model
	refsPanel   refs.Model
	impactPanel impact.Model
	bottomPanel BottomPanel

	focus     Focus
	prevFocus Focus // remembered focus for overlay restore (#10)
	width     int
	height    int
	ready     bool
}

// NewApp creates the root TUI application model.
func NewApp(r *repo.Repository) App {
	return App{
		repo:  r,
		focus: FocusTree,
	}
}

func (a App) Init() tea.Cmd {
	return nil
}

// setTransientMessage sets the status bar message and returns a Cmd that will
// clear it after 4 seconds (#9).
func (a *App) setTransientMessage(msg string) tea.Cmd {
	a.statusBar.Message = msg
	return tea.Tick(4*time.Second, func(time.Time) tea.Msg { return clearMessageMsg{} })
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Handle search overlay messages first.
	switch msg := msg.(type) {
	case clearMessageMsg:
		a.statusBar.Message = ""
		a.updateStatusBarMode()
		return a, nil

	case search.NavigateMsg:
		a.searchOpen = false
		art := a.repo.GetByID(msg.ID)
		if art != nil {
			a.detail.SetArtifact(art)
			a.statusBar.ArtifactID = art.ID
			a.statusBar.Message = ""
			a.focus = FocusDetail
			a.updateBottomPanelArtifact(art.ID)
		}
		a.updateStatusBarMode()
		return a, nil
	case search.CloseMsg:
		a.searchOpen = false
		a.focus = a.prevFocus // #10: restore previous focus
		a.updateStatusBarMode()
		return a, nil

	case validation.NavigateMsg:
		art := a.repo.GetByID(msg.ID)
		if art != nil {
			a.detail.SetArtifact(art)
			a.statusBar.ArtifactID = art.ID
			a.statusBar.Message = ""
			a.updateBottomPanelArtifact(art.ID)
		}
		return a, nil
	case validation.CloseMsg:
		a.bottomPanel = BottomNone
		a.focus = a.prevFocus // #10: restore
		a.relayout()
		a.updateStatusBarMode()
		return a, nil

	case refs.NavigateMsg:
		art := a.repo.GetByID(msg.ID)
		if art != nil {
			a.detail.SetArtifact(art)
			a.statusBar.ArtifactID = art.ID
			a.statusBar.Message = ""
			a.updateBottomPanelArtifact(art.ID)
		}
		return a, nil
	case refs.CloseMsg:
		a.bottomPanel = BottomNone
		a.focus = a.prevFocus // #10: restore
		a.relayout()
		a.updateStatusBarMode()
		return a, nil

	case impact.NavigateMsg:
		art := a.repo.GetByID(msg.ID)
		if art != nil {
			a.detail.SetArtifact(art)
			a.statusBar.ArtifactID = art.ID
			a.statusBar.Message = ""
			a.updateBottomPanelArtifact(art.ID)
		}
		return a, nil
	case impact.CloseMsg:
		a.bottomPanel = BottomNone
		a.focus = a.prevFocus // #10: restore
		a.relayout()
		a.updateStatusBarMode()
		return a, nil

	case dialog.CreatedMsg:
		a.newDialogOpen = false
		a.repo.Reload()
		a.tree.Rebuild(a.repo)
		cmds = append(cmds, a.setTransientMessage("Created "+msg.ID))
		art := a.repo.GetByID(msg.ID)
		if art != nil {
			a.detail.SetArtifact(art)
			a.detail.EnterEditMode()
			a.statusBar.ArtifactID = art.ID
			a.focus = FocusDetail
		}
		a.updateStatusBarMode()
		return a, tea.Batch(cmds...)
	case dialog.CancelMsg:
		a.newDialogOpen = false
		a.focus = a.prevFocus // #10: restore
		a.updateStatusBarMode()
		return a, nil

	case detail.SaveErrorMsg:
		// #1: Show save error in status bar.
		cmds = append(cmds, a.setTransientMessage("Save failed: "+msg.Err.Error()))
		a.updateStatusBarMode()
		return a, tea.Batch(cmds...)

	case detail.NoArtifactMsg:
		// #6: Feedback when no artifact is selected.
		cmds = append(cmds, a.setTransientMessage("No artifact selected"))
		a.updateStatusBarMode()
		return a, tea.Batch(cmds...)
	}

	// If search overlay is open, it gets all input.
	if a.searchOpen {
		var cmd tea.Cmd
		a.search, cmd = a.search.Update(msg)
		return a, cmd
	}

	// If new-artifact dialog is open, it gets all input.
	if a.newDialogOpen {
		var cmd tea.Cmd
		a.newDialog, cmd = a.newDialog.Update(msg)
		return a, cmd
	}

	// If help overlay is open, any key dismisses it.
	if a.helpOpen {
		if _, ok := msg.(tea.KeyPressMsg); ok {
			a.helpOpen = false
			a.updateStatusBarMode()
			return a, nil
		}
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.relayout()
		a.ready = true
		a.updateStatusBarMode()
		return a, nil

	case tea.MouseClickMsg:
		// Panel focus switching via mouse click.
		if msg.Button == tea.MouseLeft {
			if zone.Get("panel-tree").InBounds(msg) && a.focus != FocusTree {
				a.focus = FocusTree
				a.updateStatusBarMode()
			} else if zone.Get("panel-detail").InBounds(msg) && a.focus != FocusDetail {
				a.focus = FocusDetail
				a.updateStatusBarMode()
			} else if zone.Get("panel-bottom").InBounds(msg) && a.focus != FocusBottom && a.bottomPanel != BottomNone {
				a.focus = FocusBottom
				a.updateStatusBarMode()
			}
		}
		// Forward mouse events to the focused panel.
		var cmd tea.Cmd
		switch a.focus {
		case FocusTree:
			a.tree, cmd = a.tree.Update(msg)
		case FocusDetail:
			a.detail, cmd = a.detail.Update(msg)
		case FocusBottom:
			switch a.bottomPanel {
			case BottomValidation:
				a.validation, cmd = a.validation.Update(msg)
			case BottomRefs:
				a.refsPanel, cmd = a.refsPanel.Update(msg)
			case BottomImpact:
				a.impactPanel, cmd = a.impactPanel.Update(msg)
			}
		}
		return a, cmd

	case tea.KeyPressMsg:
		// Don't intercept keys when detail is in edit mode.
		if a.focus == FocusDetail && a.detail.Mode() != detail.ModeView {
			var cmd tea.Cmd
			a.detail, cmd = a.detail.Update(msg)
			a.updateStatusBarMode()
			return a, cmd
		}

		// Global keys handled before delegation.
		switch {
		case key.Matches(msg, Keys.Quit):
			return a, tea.Quit

		case key.Matches(msg, Keys.Tab):
			a.cycleFocus(1)
			a.updateStatusBarMode()
			return a, nil

		case key.Matches(msg, Keys.ShiftTab):
			a.cycleFocus(-1)
			a.updateStatusBarMode()
			return a, nil

		case key.Matches(msg, Keys.Reload):
			a.repo.Reload()
			a.tree.Rebuild(a.repo)
			a.detail.SetRepo(a.repo)
			if a.bottomPanel == BottomValidation {
				a.validation.Refresh(a.repo)
			}
			cmds = append(cmds, a.setTransientMessage("Repository reloaded"))
			a.updateStatusBarMode()
			return a, tea.Batch(cmds...)

		case key.Matches(msg, Keys.Search):
			a.prevFocus = a.focus // #10: remember
			detailWidth := a.width - a.treeWidth()
			mainHeight := a.height - 1
			searchPanelW, searchPanelH := boxedPanelSize(detailWidth-2, mainHeight-2)
			searchContentW, searchContentH := innerBoxSize(searchPanelW, searchPanelH)
			a.search = search.New(a.repo, searchContentW, searchContentH)
			a.searchOpen = true
			a.focus = FocusSearch
			a.updateStatusBarMode()
			return a, a.search.Init()

		case key.Matches(msg, Keys.Validate):
			if a.bottomPanel == BottomValidation {
				a.bottomPanel = BottomNone
				a.focus = a.prevFocus // #10: restore
			} else {
				a.prevFocus = a.focus // #10: remember
				detailWidth := a.width - a.treeWidth()
				bottomPanelW, bottomPanelH := boxedPanelSize(detailWidth-2, a.bottomHeight()-2)
				bottomContentW, bottomContentH := innerBoxSize(bottomPanelW, bottomPanelH)
				a.validation = validation.New(a.repo, bottomContentW, bottomContentH)
				a.bottomPanel = BottomValidation
				a.focus = FocusBottom
			}
			a.relayout()
			a.updateStatusBarMode()
			return a, nil

		case key.Matches(msg, Keys.Refs):
			if a.bottomPanel == BottomRefs {
				a.bottomPanel = BottomNone
				a.focus = a.prevFocus // #10: restore
			} else {
				a.prevFocus = a.focus // #10: remember
				detailWidth := a.width - a.treeWidth()
				bottomPanelW, bottomPanelH := boxedPanelSize(detailWidth-2, a.bottomHeight()-2)
				bottomContentW, bottomContentH := innerBoxSize(bottomPanelW, bottomPanelH)
				a.refsPanel = refs.New(a.repo, a.statusBar.ArtifactID, bottomContentW, bottomContentH)
				a.bottomPanel = BottomRefs
				a.focus = FocusBottom
			}
			a.relayout()
			a.updateStatusBarMode()
			return a, nil

		case key.Matches(msg, Keys.Impact):
			if a.bottomPanel == BottomImpact {
				a.bottomPanel = BottomNone
				a.focus = a.prevFocus // #10: restore
			} else {
				a.prevFocus = a.focus // #10: remember
				detailWidth := a.width - a.treeWidth()
				bottomPanelW, bottomPanelH := boxedPanelSize(detailWidth-2, a.bottomHeight()-2)
				bottomContentW, bottomContentH := innerBoxSize(bottomPanelW, bottomPanelH)
				a.impactPanel = impact.New(a.repo, a.statusBar.ArtifactID, bottomContentW, bottomContentH)
				a.bottomPanel = BottomImpact
				a.focus = FocusBottom
			}
			a.relayout()
			a.updateStatusBarMode()
			return a, nil

		case key.Matches(msg, Keys.Help):
			if a.helpOpen {
				a.helpOpen = false
			} else {
				a.prevFocus = a.focus // #10: remember
				a.helpOpen = true
			}
			a.updateStatusBarMode()
			return a, nil

		case key.Matches(msg, Keys.New):
			a.prevFocus = a.focus // #10: remember
			detailWidth := a.width - a.treeWidth()
			mainHeight := a.height - 1
			dialogPanelW, dialogPanelH := boxedPanelSize(detailWidth-2, mainHeight-2)
			dialogContentW, dialogContentH := innerBoxSize(dialogPanelW, dialogPanelH)
			a.newDialog = dialog.NewArtifactDialog(a.repo, a.statusBar.ArtifactID, dialogContentW, dialogContentH)
			a.newDialogOpen = true
			a.updateStatusBarMode()
			return a, a.newDialog.Init()
		}

	case tree.SelectArtifactMsg:
		art := a.repo.GetByID(msg.ID)
		if art != nil {
			a.detail.SetArtifact(art)
			a.statusBar.ArtifactID = art.ID
			a.statusBar.Message = ""
			a.updateBottomPanelArtifact(art.ID)
		}
		return a, nil

	case tree.DirectorySelectedMsg:
		// #11: Clear detail panel when cursor lands on a directory.
		a.detail.ClearArtifact()
		return a, nil

	case detail.SavedMsg:
		a.tree.Rebuild(a.repo)
		cmds = append(cmds, a.setTransientMessage("Saved "+msg.ID))
		if a.bottomPanel == BottomValidation {
			a.validation.Refresh(a.repo)
		}
		a.updateBottomPanelArtifact(msg.ID)
		a.updateStatusBarMode()
		return a, tea.Batch(cmds...)
	}

	// Delegate to focused panel.
	var cmd tea.Cmd
	switch a.focus {
	case FocusTree:
		a.tree, cmd = a.tree.Update(msg)
	case FocusDetail:
		a.detail, cmd = a.detail.Update(msg)
	case FocusBottom:
		switch a.bottomPanel {
		case BottomValidation:
			a.validation, cmd = a.validation.Update(msg)
		case BottomRefs:
			a.refsPanel, cmd = a.refsPanel.Update(msg)
		case BottomImpact:
			a.impactPanel, cmd = a.impactPanel.Update(msg)
		}
	}

	return a, cmd
}

func (a App) View() tea.View {
	if !a.ready {
		v := tea.NewView("Loading...")
		v.AltScreen = true
		v.MouseMode = tea.MouseModeCellMotion
		return v
	}

	// #15: Guard narrow terminal dimensions.
	if a.width < minTerminalWidth || a.height < minTerminalHeight {
		v := tea.NewView(lipgloss.Place(a.width, a.height, lipgloss.Center, lipgloss.Center,
			lipgloss.NewStyle().Foreground(styles.ColorMuted).
				Render("Terminal too small\nMinimum: 40x12")))
		v.AltScreen = true
		v.MouseMode = tea.MouseModeCellMotion
		return v
	}

	treeWidth := a.treeWidth()
	detailWidth := a.width - treeWidth
	mainHeight := a.height - 1 // 1 for status bar
	treePanelW, treePanelH := boxedPanelSize(treeWidth-2, mainHeight-2)

	// Render tree panel (full main height).
	treeBorder := styles.InactiveBorderStyle
	if a.focus == FocusTree {
		treeBorder = styles.ActiveBorderStyle
	}
	treeView := treeBorder.
		Width(treePanelW).
		Height(treePanelH).
		Render(a.tree.View())
	treeView = zone.Mark("panel-tree", treeView)

	// Right side: detail + optional bottom panel.
	var rightView string
	if a.bottomPanel != BottomNone {
		detailH := a.detailHeight()
		bottomH := a.bottomHeight()
		detailPanelW, detailPanelH := boxedPanelSize(detailWidth-2, detailH-2)
		bottomPanelW, bottomPanelH := boxedPanelSize(detailWidth-2, bottomH-2)

		// Detail panel (upper right).
		detailBorder := styles.InactiveBorderStyle
		if a.focus == FocusDetail {
			detailBorder = styles.ActiveBorderStyle
		}
		detailView := detailBorder.
			Width(detailPanelW).
			Height(detailPanelH).
			Render(a.detail.View())
		detailView = zone.Mark("panel-detail", detailView)

		// Bottom panel (lower right).
		bottomBorder := styles.InactiveBorderStyle
		if a.focus == FocusBottom {
			bottomBorder = styles.ActiveBorderStyle
		}
		var bottomContent string
		switch a.bottomPanel {
		case BottomValidation:
			bottomContent = a.validation.View()
		case BottomRefs:
			bottomContent = a.refsPanel.View()
		case BottomImpact:
			bottomContent = a.impactPanel.View()
		}
		bottomView := bottomBorder.
			Width(bottomPanelW).
			Height(bottomPanelH).
			Render(bottomContent)
		bottomView = zone.Mark("panel-bottom", bottomView)

		rightView = lipgloss.JoinVertical(lipgloss.Left, detailView, bottomView)
	} else {
		detailPanelW, detailPanelH := boxedPanelSize(detailWidth-2, mainHeight-2)
		// Detail takes full height.
		detailBorder := styles.InactiveBorderStyle
		if a.focus == FocusDetail {
			detailBorder = styles.ActiveBorderStyle
		}
		detailView := detailBorder.
			Width(detailPanelW).
			Height(detailPanelH).
			Render(a.detail.View())
		detailView = zone.Mark("panel-detail", detailView)
		rightView = detailView
	}

	// Search overlay replaces right side.
	if a.searchOpen {
		searchPanelW, searchPanelH := boxedPanelSize(detailWidth-2, mainHeight-2)
		searchBorder := styles.ActiveBorderStyle
		rightView = searchBorder.
			Width(searchPanelW).
			Height(searchPanelH).
			Render(a.search.View())
	}

	// Help overlay replaces right side.
	if a.helpOpen {
		helpPanelW, helpPanelH := boxedPanelSize(detailWidth-2, mainHeight-2)
		helpBorder := styles.ActiveBorderStyle
		rightView = helpBorder.
			Width(helpPanelW).
			Height(helpPanelH).
			Render(a.renderHelp())
	}

	// New-artifact dialog replaces right side.
	if a.newDialogOpen {
		dialogPanelW, dialogPanelH := boxedPanelSize(detailWidth-2, mainHeight-2)
		dialogBorder := styles.ActiveBorderStyle
		rightView = dialogBorder.
			Width(dialogPanelW).
			Height(dialogPanelH).
			Render(a.newDialog.View())
	}

	top := lipgloss.JoinHorizontal(lipgloss.Top, treeView, rightView)
	statusView := a.statusBar.View()

	v := tea.NewView(zone.Scan(lipgloss.JoinVertical(lipgloss.Left, top, statusView)))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (a *App) relayout() {
	treeWidth := a.treeWidth()
	detailWidth := a.width - treeWidth
	mainHeight := a.height - 1

	// #15: Clamp dimensions.
	if detailWidth < 10 {
		detailWidth = 10
	}
	if mainHeight < 4 {
		mainHeight = 4
	}

	treePanelW, treePanelH := boxedPanelSize(treeWidth-2, mainHeight-2)
	treeContentW, treeContentH := innerBoxSize(treePanelW, treePanelH)
	a.tree.SetSize(treeContentW, treeContentH)

	if a.bottomPanel != BottomNone {
		detailPanelW, detailPanelH := boxedPanelSize(detailWidth-2, a.detailHeight()-2)
		bottomPanelW, bottomPanelH := boxedPanelSize(detailWidth-2, a.bottomHeight()-2)
		detailContentW, detailContentH := innerBoxSize(detailPanelW, detailPanelH)
		bottomContentW, bottomContentH := innerBoxSize(bottomPanelW, bottomPanelH)
		a.detail.SetSize(detailContentW, detailContentH)
		switch a.bottomPanel {
		case BottomValidation:
			a.validation.SetSize(bottomContentW, bottomContentH)
		case BottomRefs:
			a.refsPanel.SetSize(bottomContentW, bottomContentH)
		case BottomImpact:
			a.impactPanel.SetSize(bottomContentW, bottomContentH)
		}
	} else {
		detailPanelW, detailPanelH := boxedPanelSize(detailWidth-2, mainHeight-2)
		detailContentW, detailContentH := innerBoxSize(detailPanelW, detailPanelH)
		a.detail.SetSize(detailContentW, detailContentH)
	}

	a.statusBar.Width = a.width

	if !a.ready {
		detailPanelW, detailPanelH := boxedPanelSize(detailWidth-2, mainHeight-2)
		detailContentW, detailContentH := innerBoxSize(detailPanelW, detailPanelH)
		a.tree = tree.New(a.repo, treeContentW, treeContentH)
		a.detail = detail.New(a.repo, detailContentW, detailContentH)
		a.statusBar = statusbar.New(a.width)
	}
}

func boxedPanelSize(w, h int) (int, int) {
	if w < 2 {
		w = 2
	}
	if h < 2 {
		h = 2
	}
	return w, h
}

func innerBoxSize(w, h int) (int, int) {
	w -= 2
	h -= 2
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return w, h
}

func (a App) treeWidth() int {
	w := a.width * 30 / 100
	if w < 20 {
		w = 20
	}
	if w > 60 {
		w = 60
	}
	return w
}

func (a App) bottomHeight() int {
	mainHeight := a.height - 1
	h := mainHeight * 35 / 100
	if h < 8 {
		h = 8
	}
	if h > mainHeight/2 {
		h = mainHeight / 2
	}
	// #15: Clamp.
	if h > mainHeight-4 {
		h = mainHeight - 4
	}
	if h < 2 {
		h = 2
	}
	return h
}

func (a App) detailHeight() int {
	mainHeight := a.height - 1
	dh := mainHeight - a.bottomHeight()
	if dh < 4 {
		dh = 4
	}
	return dh
}

func (a *App) updateBottomPanelArtifact(id string) {
	switch a.bottomPanel {
	case BottomRefs:
		a.refsPanel.SetArtifact(a.repo, id)
	case BottomImpact:
		a.impactPanel.SetArtifact(a.repo, id)
	}
}

// updateStatusBarMode sets the mode string and hints on the status bar (#20, #8).
// Called in Update() instead of View() so it mutates the real App, not a copy.
func (a *App) updateStatusBarMode() {
	switch {
	case a.helpOpen:
		a.statusBar.Mode = "HELP"
		a.statusBar.Hints = "any key: close"
	case a.searchOpen:
		a.statusBar.Mode = "SEARCH"
		a.statusBar.Hints = "enter:select  esc:close"
	case a.newDialogOpen:
		a.statusBar.Mode = "NEW"
		a.statusBar.Hints = "enter:continue  esc:cancel"
	case a.detail.Mode() == detail.ModeEditMeta:
		a.statusBar.Mode = "EDIT"
		a.statusBar.Hints = "tab:next  esc:cancel"
	case a.detail.Mode() == detail.ModeEditBody:
		a.statusBar.Mode = "EDIT BODY"
		a.statusBar.Hints = "ctrl+s:save  esc:cancel"
	default:
		a.statusBar.Mode = "BROWSE"
		a.statusBar.Hints = "tab:pane  /:search  e:edit  ?:help  q:quit"
	}
}

func (a App) renderHelp() string {
	title := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorFeature).Render("Keybindings")
	sep := lipgloss.NewStyle().Foreground(styles.ColorMuted).Render(strings.Repeat("─", 40))

	keyStyle := lipgloss.NewStyle().Foreground(styles.ColorBright).Width(16)
	descStyle := lipgloss.NewStyle().Foreground(styles.ColorMuted)

	line := func(k, d string) string {
		return "  " + keyStyle.Render(k) + descStyle.Render(d)
	}

	return strings.Join([]string{
		title,
		sep,
		"",
		lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBright).Render("  Navigation"),
		line("Tab / S-Tab", "Cycle focus between panels"),
		line("j/k or arrows", "Move cursor up/down"),
		line("Enter", "Select / expand / collapse"),
		line("h/l", "Collapse / expand tree node"),
		line("PgUp / PgDn", "Page up/down"),
		"",
		lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBright).Render("  Actions"),
		line("/", "Search artifacts"),
		line("n", "New artifact"),
		line("e", "Edit metadata (in detail view)"),
		line("b", "Edit body (in detail view)"),
		line("Ctrl+S", "Save (in edit mode)"),
		line("Esc", "Cancel / close overlay"),
		"",
		lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBright).Render("  Panels"),
		line("v", "Toggle validation panel"),
		line("r", "Toggle references panel"),
		line("i", "Toggle impact panel"),
		"",
		lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBright).Render("  Other"),
		line("Ctrl+R", "Reload repository"),
		line("?", "Toggle this help"),
		line("q / Ctrl+C", "Quit"),
		"",
		lipgloss.NewStyle().Foreground(styles.ColorMuted).Render("  Press any key to close"),
	}, "\n")
}

func (a *App) cycleFocus(direction int) {
	var panels []Focus
	panels = append(panels, FocusTree, FocusDetail)
	if a.bottomPanel != BottomNone {
		panels = append(panels, FocusBottom)
	}

	current := 0
	for i, f := range panels {
		if f == a.focus {
			current = i
			break
		}
	}
	next := (current + direction + len(panels)) % len(panels)
	a.focus = panels[next]
}
