package styles

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/hsaksela/intent/model"
)

// Colors — using dark-theme palette. For light/dark adaptive colors,
// plumb tea.BackgroundColorMsg + lipgloss.LightDark in the future.
var (
	ColorFeature   = lipgloss.Color("#5B9BD5")
	ColorConcept   = lipgloss.Color("#70AD47")
	ColorScenario  = lipgloss.Color("#FFC000")
	ColorNote      = lipgloss.Color("#C678DD")
	ColorInvariant = lipgloss.Color("#E06C75")
	ColorMuted     = lipgloss.Color("#6C6C6C")
	ColorBright    = lipgloss.Color("#DCDCDC")
	ColorSelection = lipgloss.Color("#3A3A5C")
)

func TypeColor(t model.ArtifactType) color.Color {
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
	ActiveBorderStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorFeature)
	InactiveBorderStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorMuted)
)
