package styles

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/hsaksela/intent/model"
)

// Colors use AdaptiveColor for legibility on both dark and light terminals.
// Format: {Light, Dark}.
var (
	ColorFeature   = lipgloss.AdaptiveColor{Light: "#2563EB", Dark: "#5B9BD5"}
	ColorConcept   = lipgloss.AdaptiveColor{Light: "#16A34A", Dark: "#70AD47"}
	ColorScenario  = lipgloss.AdaptiveColor{Light: "#CA8A04", Dark: "#FFC000"}
	ColorNote      = lipgloss.AdaptiveColor{Light: "#9333EA", Dark: "#C678DD"}
	ColorInvariant = lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#E06C75"}
	ColorMuted     = lipgloss.AdaptiveColor{Light: "#737373", Dark: "#6C6C6C"}
	ColorBright    = lipgloss.AdaptiveColor{Light: "#1C1917", Dark: "#DCDCDC"}
	ColorSelection = lipgloss.AdaptiveColor{Light: "#BFDBFE", Dark: "#3A3A5C"}
)

func TypeColor(t model.ArtifactType) lipgloss.TerminalColor {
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
