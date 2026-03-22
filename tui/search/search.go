package search

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
	tuistyles "github.com/hsaksela/intent/tui/styles"
)

// NavigateMsg is sent when the user selects a search result.
type NavigateMsg struct{ ID string }

// CloseMsg is sent when the search overlay is dismissed.
type CloseMsg struct{}

// Model is the search overlay.
type Model struct {
	input   textinput.Model
	repo    *repo.Repository
	results []*model.Artifact
	cursor  int
	width   int
	height  int
}

// New creates a search overlay.
func New(r *repo.Repository, width, height int) Model {
	ti := textinput.New()
	ti.Placeholder = "Search by ID or title..."
	ti.Focus()
	ti.Width = width - 4

	return Model{
		input:  ti,
		repo:   r,
		width:  width,
		height: height,
	}
}

func (m *Model) SetRepo(r *repo.Repository) {
	m.repo = r
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("esc"))):
			return m, func() tea.Msg { return CloseMsg{} }
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if m.cursor < len(m.results) {
				id := m.results[m.cursor].ID
				return m, func() tea.Msg { return NavigateMsg{ID: id} }
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "ctrl+p"))):
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "ctrl+n"))):
			if m.cursor < len(m.results)-1 {
				m.cursor++
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)

	// Update results based on query.
	query := strings.TrimSpace(m.input.Value())
	if query == "" {
		m.results = nil
	} else {
		m.results = m.repo.Search(query)
	}
	if m.cursor >= len(m.results) {
		m.cursor = max(0, len(m.results)-1)
	}

	return m, cmd
}

func (m Model) View() string {
	var b strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(tuistyles.ColorFeature)
	b.WriteString(headerStyle.Render("Search"))
	b.WriteString("\n")
	b.WriteString(m.input.View())
	b.WriteString("\n\n")

	if len(m.results) == 0 && m.input.Value() != "" {
		b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render("No results"))
	}

	maxVisible := m.height - 4
	if maxVisible < 1 {
		maxVisible = 1
	}

	for i, art := range m.results {
		if i >= maxVisible {
			remaining := len(m.results) - maxVisible
			b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).
				Render(strings.Repeat(" ", 2) + "..." + string(rune('0'+remaining%10)) + " more"))
			break
		}

		typeColor := tuistyles.TypeColor(art.Type)
		badge := lipgloss.NewStyle().Foreground(typeColor).Render("[" + tuistyles.TypeBadge(art.Type) + "]")
		idText := lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(art.ID)
		titleText := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(" — " + art.Title)

		line := "  " + badge + " " + idText + titleText

		if i == m.cursor {
			line = lipgloss.NewStyle().
				Background(lipgloss.Color("#3A3A5C")).
				Render(line)
		}

		b.WriteString(line)
		if i < len(m.results)-1 && i < maxVisible-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
