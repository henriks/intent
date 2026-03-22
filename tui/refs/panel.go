package refs

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
	tuistyles "github.com/hsaksela/intent/tui/styles"
	zone "github.com/lrstanley/bubblezone"
)

// NavigateMsg is sent when the user selects a reference to navigate to.
type NavigateMsg struct{ ID string }

// CloseMsg is sent when the panel is dismissed.
type CloseMsg struct{}

type refEntry struct {
	ID       string
	Title    string
	Type     model.ArtifactType
	Field    string
	IsHeader bool // section header, not selectable
}

// Model is the refs panel showing forward refs and backlinks.
type Model struct {
	artifactID string
	entries    []refEntry
	cursor     int
	offset     int
	width      int
	height     int
	prefix     string // zone ID prefix
}

// New creates a refs panel for the given artifact.
func New(r *repo.Repository, artifactID string, width, height int) Model {
	m := Model{
		artifactID: artifactID,
		width:      width,
		height:     height,
		prefix:     zone.NewPrefix(),
	}
	m.buildEntries(r)
	return m
}

func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *Model) SetArtifact(r *repo.Repository, id string) {
	m.artifactID = id
	m.cursor = 0
	m.offset = 0
	m.buildEntries(r)
}

func (m *Model) buildEntries(r *repo.Repository) {
	m.entries = nil

	if m.artifactID == "" {
		return
	}

	// Forward refs section.
	fwd := r.RefsFrom(m.artifactID)
	if len(fwd) > 0 {
		m.entries = append(m.entries, refEntry{IsHeader: true, Field: "Forward References"})
		for _, ref := range fwd {
			entry := refEntry{
				ID:    ref.TargetID,
				Field: ref.Field,
			}
			if target := r.GetByID(ref.TargetID); target != nil {
				entry.Title = target.Title
				entry.Type = target.Type
			}
			m.entries = append(m.entries, entry)
		}
	}

	// Backlinks section.
	back := r.BacklinksTo(m.artifactID)
	if len(back) > 0 {
		m.entries = append(m.entries, refEntry{IsHeader: true, Field: "Backlinks"})
		for _, ref := range back {
			entry := refEntry{
				ID:    ref.SourceID,
				Field: ref.Field,
			}
			if source := r.GetByID(ref.SourceID); source != nil {
				entry.Title = source.Title
				entry.Type = source.Type
			}
			m.entries = append(m.entries, entry)
		}
	}

	// Skip cursor past initial headers.
	m.skipToSelectable(1)
}

func (m *Model) skipToSelectable(direction int) {
	for m.cursor >= 0 && m.cursor < len(m.entries) && m.entries[m.cursor].IsHeader {
		m.cursor += direction
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.entries) {
		m.cursor = max(0, len(m.entries)-1)
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		if msg.Type == tea.MouseLeft {
			visibleLines := m.height - 2
			if visibleLines < 1 {
				visibleLines = 1
			}
			end := m.offset + visibleLines
			if end > len(m.entries) {
				end = len(m.entries)
			}
			for i := m.offset; i < end; i++ {
				zoneID := fmt.Sprintf("%sref-%d", m.prefix, i)
				if zone.Get(zoneID).InBounds(msg) {
					if !m.entries[i].IsHeader {
						m.cursor = i
						m.ensureVisible()
						id := m.entries[i].ID
						return m, func() tea.Msg { return NavigateMsg{ID: id} }
					}
					return m, nil
				}
			}
		}
		return m, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("esc"))):
			return m, func() tea.Msg { return CloseMsg{} }
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k", "ctrl+p"))):
			if m.cursor > 0 {
				m.cursor--
				// #12: Skip header; if still on header (no item before it), revert.
				if m.entries[m.cursor].IsHeader {
					if m.cursor > 0 {
						m.cursor--
					} else {
						m.cursor++
					}
				}
				m.ensureVisible()
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j", "ctrl+n"))):
			if m.cursor < len(m.entries)-1 {
				m.cursor++
				// #12: Skip header; if still on header (no item after it), revert.
				if m.entries[m.cursor].IsHeader {
					if m.cursor < len(m.entries)-1 {
						m.cursor++
					} else {
						m.cursor--
					}
				}
				m.ensureVisible()
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if m.cursor < len(m.entries) && !m.entries[m.cursor].IsHeader {
				id := m.entries[m.cursor].ID
				return m, func() tea.Msg { return NavigateMsg{ID: id} }
			}
		}
	}
	return m, nil
}

func (m *Model) ensureVisible() {
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+m.height-2 {
		m.offset = m.cursor - m.height + 3
	}
}

func (m Model) View() string {
	var b strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(tuistyles.ColorFeature)
	b.WriteString(headerStyle.Render("References: " + m.artifactID))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).
		Render(strings.Repeat("─", m.width-2)))
	b.WriteString("\n")

	if len(m.entries) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).
			Render("  No references"))
		return b.String()
	}

	visibleLines := m.height - 2
	if visibleLines < 1 {
		visibleLines = 1
	}

	end := m.offset + visibleLines
	if end > len(m.entries) {
		end = len(m.entries)
	}

	for i := m.offset; i < end; i++ {
		entry := m.entries[i]
		line := m.renderEntry(entry, i == m.cursor)
		zoneID := fmt.Sprintf("%sref-%d", m.prefix, i)
		b.WriteString(zone.Mark(zoneID, line))
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func (m Model) renderEntry(e refEntry, selected bool) string {
	if e.IsHeader {
		return lipgloss.NewStyle().Bold(true).
			Foreground(tuistyles.ColorBright).
			Render("\n  " + e.Field)
	}

	typeColor := tuistyles.TypeColor(e.Type)
	badge := lipgloss.NewStyle().Foreground(typeColor).Render("[" + tuistyles.TypeBadge(e.Type) + "]")
	idStr := lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(e.ID)
	fieldStr := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(" via " + e.Field)
	titleStr := ""
	if e.Title != "" {
		titleStr = lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(" — " + e.Title)
	}

	line := "    " + badge + " " + idStr + fieldStr + titleStr

	if selected {
		return lipgloss.NewStyle().
			Background(tuistyles.ColorSelection).
			Render(line)
	}
	return line
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
