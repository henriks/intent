package statusbar

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// Model is the bottom status bar.
type Model struct {
	Width      int
	Mode       string
	ArtifactID string
	Message    string
}

func New(width int) Model {
	return Model{
		Width: width,
		Mode:  "BROWSE",
	}
}

func (m Model) View() string {
	style := lipgloss.NewStyle().
		Background(lipgloss.Color("#333333")).
		Foreground(lipgloss.Color("#DCDCDC")).
		Width(m.Width)

	modeStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#5B9BD5")).
		Foreground(lipgloss.Color("#000000")).
		Padding(0, 1).
		Bold(true)

	left := modeStyle.Render(m.Mode)
	if m.ArtifactID != "" {
		left += " " + lipgloss.NewStyle().
			Background(lipgloss.Color("#333333")).
			Foreground(lipgloss.Color("#DCDCDC")).
			Render(m.ArtifactID)
	}

	right := lipgloss.NewStyle().
		Background(lipgloss.Color("#333333")).
		Foreground(lipgloss.Color("#6C6C6C")).
		Render("tab:pane  /:search  e:edit  ?:help  q:quit")

	gap := m.Width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}
	mid := lipgloss.NewStyle().
		Background(lipgloss.Color("#333333")).
		Render(fmt.Sprintf("%*s", gap, ""))

	if m.Message != "" {
		mid = lipgloss.NewStyle().
			Background(lipgloss.Color("#333333")).
			Foreground(lipgloss.Color("#FFC000")).
			Render("  " + m.Message)
		gap2 := m.Width - lipgloss.Width(left) - lipgloss.Width(mid) - lipgloss.Width(right)
		if gap2 > 0 {
			mid += lipgloss.NewStyle().
				Background(lipgloss.Color("#333333")).
				Render(fmt.Sprintf("%*s", gap2, ""))
		}
	}

	return style.Render(left + mid + right)
}
