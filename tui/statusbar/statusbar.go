package statusbar

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	tuistyles "github.com/hsaksela/intent/tui/styles"
)

// Model is the bottom status bar.
type Model struct {
	Width      int
	Mode       string
	ArtifactID string
	Message    string
	Hints      string // #8: dynamic hint text based on mode
}

func New(width int) Model {
	return Model{
		Width: width,
		Mode:  "BROWSE",
		Hints: "tab:pane  /:search  e:edit  ?:help  q:quit",
	}
}

func (m Model) View() string {
	style := lipgloss.NewStyle().
		Background(tuistyles.ColorMuted).
		Foreground(tuistyles.ColorBright).
		Width(m.Width)

	modeStyle := lipgloss.NewStyle().
		Background(tuistyles.ColorFeature).
		Foreground(lipgloss.Color("#000000")).
		Padding(0, 1).
		Bold(true)

	barBg := tuistyles.ColorMuted

	left := modeStyle.Render(m.Mode)
	if m.ArtifactID != "" {
		left += " " + lipgloss.NewStyle().
			Background(barBg).
			Foreground(tuistyles.ColorBright).
			Render(m.ArtifactID)
	}

	hints := m.Hints
	if hints == "" {
		hints = "tab:pane  /:search  e:edit  ?:help  q:quit"
	}
	right := lipgloss.NewStyle().
		Background(barBg).
		Foreground(tuistyles.ColorBright).
		Render(hints)

	gap := m.Width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}
	mid := lipgloss.NewStyle().
		Background(barBg).
		Render(fmt.Sprintf("%*s", gap, ""))

	if m.Message != "" {
		mid = lipgloss.NewStyle().
			Background(barBg).
			Foreground(tuistyles.ColorScenario).
			Render("  " + m.Message)
		gap2 := m.Width - lipgloss.Width(left) - lipgloss.Width(mid) - lipgloss.Width(right)
		if gap2 > 0 {
			mid += lipgloss.NewStyle().
				Background(barBg).
				Render(fmt.Sprintf("%*s", gap2, ""))
		}
	}

	return style.Render(left + mid + right)
}
