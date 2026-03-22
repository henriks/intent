package validation

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
	tuistyles "github.com/hsaksela/intent/tui/styles"
	"github.com/hsaksela/intent/validate"
	zone "github.com/lrstanley/bubblezone"
)

// NavigateMsg is sent when the user selects a finding to navigate to.
type NavigateMsg struct{ ID string }

// CloseMsg is sent when the panel is dismissed.
type CloseMsg struct{}

// Model is the validation findings panel.
type Model struct {
	findings []model.Finding
	cursor   int
	offset   int
	width    int
	height   int
	prefix   string // zone ID prefix
}

// New creates a validation panel by running validation on the repository.
func New(r *repo.Repository, width, height int) Model {
	findings := validate.Validate(r, validate.FullRepo())
	return Model{
		findings: findings,
		width:    width,
		height:   height,
		prefix:   zone.NewPrefix(),
	}
}

func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *Model) Refresh(r *repo.Repository) {
	m.findings = validate.Validate(r, validate.FullRepo())
	if m.cursor >= len(m.findings) {
		m.cursor = max(0, len(m.findings)-1)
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
			if end > len(m.findings) {
				end = len(m.findings)
			}
			for i := m.offset; i < end; i++ {
				zoneID := fmt.Sprintf("%sval-%d", m.prefix, i)
				if zone.Get(zoneID).InBounds(msg) {
					m.cursor = i
					m.ensureVisible()
					if m.findings[i].ArtifactID != "" {
						id := m.findings[i].ArtifactID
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
				m.ensureVisible()
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j", "ctrl+n"))):
			if m.cursor < len(m.findings)-1 {
				m.cursor++
				m.ensureVisible()
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if m.cursor < len(m.findings) {
				f := m.findings[m.cursor]
				if f.ArtifactID != "" {
					id := f.ArtifactID
					return m, func() tea.Msg { return NavigateMsg{ID: id} }
				}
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

	// Count by severity.
	errors, warnings, infos := 0, 0, 0
	for _, f := range m.findings {
		switch f.Severity {
		case model.SeverityError:
			errors++
		case model.SeverityWarning:
			warnings++
		case model.SeverityInfo:
			infos++
		}
	}

	summary := fmt.Sprintf("Validation  %d errors  %d warnings  %d info", errors, warnings, infos)
	b.WriteString(headerStyle.Render(summary))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).
		Render(strings.Repeat("─", m.width-2)))
	b.WriteString("\n")

	if len(m.findings) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorConcept).
			Render("  No issues found"))
		return b.String()
	}

	visibleLines := m.height - 2
	if visibleLines < 1 {
		visibleLines = 1
	}

	end := m.offset + visibleLines
	if end > len(m.findings) {
		end = len(m.findings)
	}

	for i := m.offset; i < end; i++ {
		f := m.findings[i]
		line := m.renderFinding(f, i == m.cursor)
		zoneID := fmt.Sprintf("%sval-%d", m.prefix, i)
		b.WriteString(zone.Mark(zoneID, line))
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func (m Model) renderFinding(f model.Finding, selected bool) string {
	var icon string
	var iconColor lipgloss.TerminalColor
	switch f.Severity {
	case model.SeverityError:
		icon = "E"
		iconColor = tuistyles.ColorInvariant
	case model.SeverityWarning:
		icon = "W"
		iconColor = tuistyles.ColorScenario
	case model.SeverityInfo:
		icon = "I"
		iconColor = tuistyles.ColorFeature
	}

	iconStr := lipgloss.NewStyle().Bold(true).Foreground(iconColor).Render(icon)
	idStr := lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(f.ArtifactID)

	fieldStr := ""
	if f.Field != "" {
		fieldStr = lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render("." + f.Field)
	}

	msgStr := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(" " + f.Message)

	line := "  " + iconStr + " " + idStr + fieldStr + msgStr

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
