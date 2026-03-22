package search

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
	tuistyles "github.com/hsaksela/intent/tui/styles"
	zone "github.com/lrstanley/bubblezone"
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
	offset  int // #2: scroll offset for viewport scrolling
	width   int
	height  int
	prefix  string // zone ID prefix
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
		prefix: zone.NewPrefix(),
	}
}

func (m *Model) SetRepo(r *repo.Repository) {
	m.repo = r
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) maxVisible() int {
	v := m.height - 5 // header + input + blank + footer
	if v < 1 {
		v = 1
	}
	return v
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		if msg.Type == tea.MouseLeft {
			for i := m.offset; i < len(m.results); i++ {
				zoneID := fmt.Sprintf("%ssearch-%d", m.prefix, i)
				if zone.Get(zoneID).InBounds(msg) {
					id := m.results[i].ID
					return m, func() tea.Msg { return NavigateMsg{ID: id} }
				}
			}
		}
		return m, nil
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
				m.ensureResultVisible()
			}
			return m, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "ctrl+n"))):
			if m.cursor < len(m.results)-1 {
				m.cursor++
				m.ensureResultVisible()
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
	// Reset viewport when results change.
	m.offset = 0
	m.ensureResultVisible()

	return m, cmd
}

// #2: Ensure the cursor is within the visible viewport.
func (m *Model) ensureResultVisible() {
	vis := m.maxVisible()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+vis {
		m.offset = m.cursor - vis + 1
	}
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

	vis := m.maxVisible()
	end := m.offset + vis
	if end > len(m.results) {
		end = len(m.results)
	}

	for i := m.offset; i < end; i++ {
		art := m.results[i]
		typeColor := tuistyles.TypeColor(art.Type)
		badge := lipgloss.NewStyle().Foreground(typeColor).Render("[" + tuistyles.TypeBadge(art.Type) + "]")
		idText := lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(art.ID)
		titleText := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(" — " + art.Title)

		line := "  " + badge + " " + idText + titleText

		if i == m.cursor {
			line = lipgloss.NewStyle().
				Background(tuistyles.ColorSelection).
				Render(line)
		}

		zoneID := fmt.Sprintf("%ssearch-%d", m.prefix, i)
		b.WriteString(zone.Mark(zoneID, line))
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	// #3: Show remaining count using fmt.Sprintf for correct multi-digit rendering.
	if end < len(m.results) {
		remaining := len(m.results) - end
		b.WriteString("\n")
		b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).
			Render(fmt.Sprintf("  ...%d more", remaining)))
	}

	return b.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
