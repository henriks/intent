package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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

	focus  Focus
	width  int
	height int
	ready  bool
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

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle search overlay messages first.
	switch msg := msg.(type) {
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
		return a, nil
	case search.CloseMsg:
		a.searchOpen = false
		a.focus = FocusTree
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
		a.focus = FocusDetail
		a.relayout()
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
		a.focus = FocusDetail
		a.relayout()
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
		a.focus = FocusDetail
		a.relayout()
		return a, nil

	case dialog.CreatedMsg:
		a.newDialogOpen = false
		a.repo.Reload()
		a.tree.Rebuild(a.repo)
		a.statusBar.Message = "Created " + msg.ID
		art := a.repo.GetByID(msg.ID)
		if art != nil {
			a.detail.SetArtifact(art)
			a.statusBar.ArtifactID = art.ID
			a.focus = FocusDetail
		}
		return a, nil
	case dialog.CancelMsg:
		a.newDialogOpen = false
		a.focus = FocusTree
		return a, nil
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
		if _, ok := msg.(tea.KeyMsg); ok {
			a.helpOpen = false
			return a, nil
		}
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.relayout()
		a.ready = true
		return a, nil

	case tea.KeyMsg:
		// Don't intercept keys when detail is in edit mode.
		if a.focus == FocusDetail && a.detail.Mode() != detail.ModeView {
			var cmd tea.Cmd
			a.detail, cmd = a.detail.Update(msg)
			return a, cmd
		}

		// Global keys handled before delegation.
		switch {
		case key.Matches(msg, Keys.Quit):
			return a, tea.Quit

		case key.Matches(msg, Keys.Tab):
			a.cycleFocus(1)
			return a, nil

		case key.Matches(msg, Keys.ShiftTab):
			a.cycleFocus(-1)
			return a, nil

		case key.Matches(msg, Keys.Reload):
			a.repo.Reload()
			a.tree.Rebuild(a.repo)
			a.detail.SetRepo(a.repo)
			if a.bottomPanel == BottomValidation {
				a.validation.Refresh(a.repo)
			}
			a.statusBar.Message = "Repository reloaded"
			return a, nil

		case key.Matches(msg, Keys.Search):
			detailWidth := a.width - a.treeWidth()
			mainHeight := a.height - 1
			a.search = search.New(a.repo, detailWidth-2, mainHeight-2)
			a.searchOpen = true
			a.focus = FocusSearch
			return a, a.search.Init()

		case key.Matches(msg, Keys.Validate):
			if a.bottomPanel == BottomValidation {
				a.bottomPanel = BottomNone
				a.focus = FocusDetail
			} else {
				detailWidth := a.width - a.treeWidth()
				a.validation = validation.New(a.repo, detailWidth-2, a.bottomHeight()-2)
				a.bottomPanel = BottomValidation
				a.focus = FocusBottom
			}
			a.relayout()
			return a, nil

		case key.Matches(msg, Keys.Refs):
			if a.bottomPanel == BottomRefs {
				a.bottomPanel = BottomNone
				a.focus = FocusDetail
			} else {
				detailWidth := a.width - a.treeWidth()
				a.refsPanel = refs.New(a.repo, a.statusBar.ArtifactID, detailWidth-2, a.bottomHeight()-2)
				a.bottomPanel = BottomRefs
				a.focus = FocusBottom
			}
			a.relayout()
			return a, nil

		case key.Matches(msg, Keys.Impact):
			if a.bottomPanel == BottomImpact {
				a.bottomPanel = BottomNone
				a.focus = FocusDetail
			} else {
				detailWidth := a.width - a.treeWidth()
				a.impactPanel = impact.New(a.repo, a.statusBar.ArtifactID, detailWidth-2, a.bottomHeight()-2)
				a.bottomPanel = BottomImpact
				a.focus = FocusBottom
			}
			a.relayout()
			return a, nil

		case key.Matches(msg, Keys.Help):
			a.helpOpen = !a.helpOpen
			return a, nil

		case key.Matches(msg, Keys.New):
			detailWidth := a.width - a.treeWidth()
			mainHeight := a.height - 1
			a.newDialog = dialog.NewArtifactDialog(a.repo, detailWidth-2, mainHeight-2)
			a.newDialogOpen = true
			return a, a.newDialog.Init()
		}

	case tree.SelectArtifactMsg:
		art := a.repo.GetByID(msg.ID)
		if art != nil {
			a.detail.SetArtifact(art)
			a.statusBar.ArtifactID = art.ID
			a.statusBar.Message = ""
			a.focus = FocusDetail
			a.updateBottomPanelArtifact(art.ID)
		}
		return a, nil

	case detail.SavedMsg:
		a.tree.Rebuild(a.repo)
		a.statusBar.Message = "Saved " + msg.ID
		if a.bottomPanel == BottomValidation {
			a.validation.Refresh(a.repo)
		}
		a.updateBottomPanelArtifact(msg.ID)
		return a, nil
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

func (a App) View() string {
	if !a.ready {
		return "Loading..."
	}

	// Update status bar mode.
	a.updateStatusBarMode()

	treeWidth := a.treeWidth()
	detailWidth := a.width - treeWidth
	mainHeight := a.height - 1 // 1 for status bar

	// Render tree panel (full main height).
	treeBorder := styles.InactiveBorderStyle
	if a.focus == FocusTree {
		treeBorder = styles.ActiveBorderStyle
	}
	treeView := treeBorder.
		Width(treeWidth - 2).
		Height(mainHeight - 2).
		Render(a.tree.View())

	// Right side: detail + optional bottom panel.
	var rightView string
	if a.bottomPanel != BottomNone {
		detailH := a.detailHeight()
		bottomH := a.bottomHeight()

		// Detail panel (upper right).
		detailBorder := styles.InactiveBorderStyle
		if a.focus == FocusDetail {
			detailBorder = styles.ActiveBorderStyle
		}
		detailView := detailBorder.
			Width(detailWidth - 2).
			Height(detailH - 2).
			Render(a.detail.View())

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
			Width(detailWidth - 2).
			Height(bottomH - 2).
			Render(bottomContent)

		rightView = lipgloss.JoinVertical(lipgloss.Left, detailView, bottomView)
	} else {
		// Detail takes full height.
		detailBorder := styles.InactiveBorderStyle
		if a.focus == FocusDetail {
			detailBorder = styles.ActiveBorderStyle
		}
		detailView := detailBorder.
			Width(detailWidth - 2).
			Height(mainHeight - 2).
			Render(a.detail.View())
		rightView = detailView
	}

	// Search overlay replaces right side.
	if a.searchOpen {
		searchBorder := styles.ActiveBorderStyle
		rightView = searchBorder.
			Width(detailWidth - 2).
			Height(mainHeight - 2).
			Render(a.search.View())
	}

	// Help overlay replaces right side.
	if a.helpOpen {
		helpBorder := styles.ActiveBorderStyle
		rightView = helpBorder.
			Width(detailWidth - 2).
			Height(mainHeight - 2).
			Render(a.renderHelp())
	}

	// New-artifact dialog replaces right side.
	if a.newDialogOpen {
		dialogBorder := styles.ActiveBorderStyle
		rightView = dialogBorder.
			Width(detailWidth - 2).
			Height(mainHeight - 2).
			Render(a.newDialog.View())
	}

	top := lipgloss.JoinHorizontal(lipgloss.Top, treeView, rightView)
	statusView := a.statusBar.View()

	return lipgloss.JoinVertical(lipgloss.Left, top, statusView)
}

func (a *App) relayout() {
	treeWidth := a.treeWidth()
	detailWidth := a.width - treeWidth
	mainHeight := a.height - 1

	treeContentH := mainHeight - 2
	a.tree.SetSize(treeWidth-2, treeContentH)

	if a.bottomPanel != BottomNone {
		detailH := a.detailHeight() - 2
		bottomH := a.bottomHeight() - 2
		a.detail.SetSize(detailWidth-2, detailH)
		switch a.bottomPanel {
		case BottomValidation:
			a.validation.SetSize(detailWidth-2, bottomH)
		case BottomRefs:
			a.refsPanel.SetSize(detailWidth-2, bottomH)
		case BottomImpact:
			a.impactPanel.SetSize(detailWidth-2, bottomH)
		}
	} else {
		a.detail.SetSize(detailWidth-2, mainHeight-2)
	}

	a.statusBar.Width = a.width

	if !a.ready {
		a.tree = tree.New(a.repo, treeWidth-2, treeContentH)
		a.detail = detail.New(a.repo, detailWidth-2, mainHeight-2)
		a.statusBar = statusbar.New(a.width)
	}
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
	return h
}

func (a App) detailHeight() int {
	mainHeight := a.height - 1
	return mainHeight - a.bottomHeight()
}

func (a *App) updateBottomPanelArtifact(id string) {
	switch a.bottomPanel {
	case BottomRefs:
		a.refsPanel.SetArtifact(a.repo, id)
	case BottomImpact:
		a.impactPanel.SetArtifact(a.repo, id)
	}
}

func (a *App) updateStatusBarMode() {
	switch {
	case a.helpOpen:
		a.statusBar.Mode = "HELP"
	case a.searchOpen:
		a.statusBar.Mode = "SEARCH"
	case a.newDialogOpen:
		a.statusBar.Mode = "NEW"
	case a.focus == FocusDetail && a.detail.Mode() == detail.ModeEditMeta:
		a.statusBar.Mode = "EDIT"
	case a.focus == FocusDetail && a.detail.Mode() == detail.ModeEditBody:
		a.statusBar.Mode = "EDIT BODY"
	default:
		a.statusBar.Mode = "BROWSE"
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
