package tui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/hsaksela/intent/model"
)

// Per-type colors.
var (
	ColorFeature   = lipgloss.Color("#5B9BD5")
	ColorConcept   = lipgloss.Color("#70AD47")
	ColorScenario  = lipgloss.Color("#FFC000")
	ColorNote      = lipgloss.Color("#C678DD")
	ColorInvariant = lipgloss.Color("#E06C75")
	ColorMuted     = lipgloss.Color("#6C6C6C")
	ColorBright    = lipgloss.Color("#DCDCDC")
)

func TypeColor(t model.ArtifactType) lipgloss.Color {
	switch t {
	case model.TypeFeature:
		return ColorFeature
	case model.TypeConcept:
		return ColorConcept
	case model.TypeScenario:
		return ColorScenario
	case model.TypeNote:
		return ColorNote
	case model.TypeInvariant:
		return ColorInvariant
	default:
		return ColorMuted
	}
}

func TypeBadge(t model.ArtifactType) string {
	switch t {
	case model.TypeFeature:
		return "feat"
	case model.TypeConcept:
		return "con"
	case model.TypeScenario:
		return "scn"
	case model.TypeNote:
		return "note"
	case model.TypeInvariant:
		return "inv"
	default:
		return "?"
	}
}

var (
	ActiveBorderStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorFeature)
	InactiveBorderStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorMuted)
	StatusBarStyle     = lipgloss.NewStyle().Background(lipgloss.Color("#333333")).Foreground(ColorBright).Padding(0, 1)
)
