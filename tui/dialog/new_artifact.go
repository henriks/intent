package dialog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/parser"
	"github.com/hsaksela/intent/repo"
	"github.com/hsaksela/intent/schema"
	"github.com/hsaksela/intent/tui/detail"
	tuistyles "github.com/hsaksela/intent/tui/styles"
	"gopkg.in/yaml.v3"
)

// CreatedMsg is sent when a new artifact has been successfully created.
type CreatedMsg struct{ ID string }

// CancelMsg is sent when the dialog is cancelled.
type CancelMsg struct{}

type dialogStep int

const (
	stepType dialogStep = iota
	stepForm
)

type typeInfo struct {
	Type        model.ArtifactType
	Label       string
	Prefix      string
	Description string
	NeedFeature bool
}

var typeInfos = []typeInfo{
	{model.TypeFeature, "Feature", "FEAT", "A user-facing capability or behavior the system should provide.", false},
	{model.TypeConcept, "Concept", "CON", "A domain term or abstraction that features depend on.", false},
	{model.TypeScenario, "Scenario", "SCN", "A concrete behavioral example that tests a feature.", true},
	{model.TypeNote, "Note", "NOTE", "A design decision, trade-off, or rationale tied to a feature.", true},
	{model.TypeInvariant, "Invariant", "INV", "A system-wide rule that must always hold true.", false},
}

// NewArtifactModel is the new artifact creation dialog.
type NewArtifactModel struct {
	repo              *repo.Repository
	step              dialogStep
	typeCursor        int
	form              detail.MetadataForm
	errMsg            string
	width             int
	height            int
	currentArtifactID string
}

// NewArtifactDialog creates the new-artifact dialog.
func NewArtifactDialog(r *repo.Repository, currentArtifactID string, width, height int) NewArtifactModel {
	return NewArtifactModel{
		repo:              r,
		step:              stepType,
		width:             width,
		height:            height,
		currentArtifactID: currentArtifactID,
	}
}

func (m NewArtifactModel) Init() tea.Cmd {
	return nil
}

func (m NewArtifactModel) Update(msg tea.Msg) (NewArtifactModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("esc"))) {
			return m, func() tea.Msg { return CancelMsg{} }
		}

		switch m.step {
		case stepType:
			return m.updateTypeStep(msg)
		case stepForm:
			return m.updateFormStep(msg)
		}
	case detail.FormSubmitMsg:
		if m.step == stepForm {
			return m.updateFormStep(msg)
		}
	default:
		if m.step == stepForm {
			return m.updateFormStep(msg)
		}
	}
	return m, nil
}

func (m NewArtifactModel) updateTypeStep(msg tea.KeyMsg) (NewArtifactModel, tea.Cmd) {
	switch {
	case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
		if m.typeCursor > 0 {
			m.typeCursor--
		}
	case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
		if m.typeCursor < len(typeInfos)-1 {
			m.typeCursor++
		}
	case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
		info := typeInfos[m.typeCursor]
		m.form = detail.BuildCreationForm(info.Type, m.repo, m.width, m.height)

		// Pre-populate feature parent if applicable.
		if info.NeedFeature && m.currentArtifactID != "" {
			if defaultFeature := m.resolveDefaultFeature(); defaultFeature != "" {
				m.form.SetFieldValue("feature", defaultFeature)
			}
		}

		m.step = stepForm
		return m, m.form.Init()
	}
	return m, nil
}

func (m NewArtifactModel) updateFormStep(msg tea.Msg) (NewArtifactModel, tea.Cmd) {
	switch msg.(type) {
	case detail.FormSubmitMsg:
		id, err := m.createArtifact()
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		return m, func() tea.Msg { return CreatedMsg{ID: id} }
	}

	var cmd tea.Cmd
	m.form, cmd = m.form.Update(msg)
	return m, cmd
}

// resolveDefaultFeature determines a default feature ID from the current selection.
func (m NewArtifactModel) resolveDefaultFeature() string {
	if m.currentArtifactID == "" {
		return ""
	}
	cur := m.repo.GetByID(m.currentArtifactID)
	if cur == nil {
		return ""
	}
	switch cur.Type {
	case model.TypeFeature:
		return cur.ID
	case model.TypeScenario, model.TypeNote:
		if fid := cur.GetString("feature"); fid != "" {
			return fid
		}
	}
	return ""
}

func (m NewArtifactModel) View() string {
	var b strings.Builder

	header := lipgloss.NewStyle().Bold(true).
		Foreground(tuistyles.ColorFeature).
		Render("New Artifact")
	b.WriteString(header)
	b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).
		Render("  (Esc to cancel)"))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).
		Render(strings.Repeat("─", min(m.width, 60))))
	b.WriteString("\n\n")

	switch m.step {
	case stepType:
		m.viewTypeStep(&b)
	case stepForm:
		info := typeInfos[m.typeCursor]
		badge := lipgloss.NewStyle().Foreground(tuistyles.TypeColor(info.Type)).
			Render("[" + info.Label + "]")
		b.WriteString("  " + badge + "\n\n")
		b.WriteString(m.form.View())
		if m.errMsg != "" {
			b.WriteString("\n" + m.renderError())
		}
	}

	return b.String()
}

func (m NewArtifactModel) viewTypeStep(b *strings.Builder) {
	b.WriteString(m.renderLabel("Select artifact type") + "\n\n")

	for i, info := range typeInfos {
		cursor := "  "
		if i == m.typeCursor {
			cursor = lipgloss.NewStyle().Foreground(tuistyles.TypeColor(info.Type)).Render("> ")
		}

		nameStyle := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted)
		if i == m.typeCursor {
			nameStyle = lipgloss.NewStyle().Bold(true).Foreground(tuistyles.TypeColor(info.Type))
		}

		b.WriteString("  " + cursor + nameStyle.Render(info.Label))
		b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).
			Render(" (" + info.Prefix + "-*)"))
		b.WriteString("\n")

		if i == m.typeCursor {
			b.WriteString("      " + lipgloss.NewStyle().
				Foreground(tuistyles.ColorMuted).Italic(true).
				Render(info.Description))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n" + m.renderHint("Enter to select"))
}

func (m NewArtifactModel) renderLabel(text string) string {
	return "  " + lipgloss.NewStyle().Bold(true).Foreground(tuistyles.ColorBright).Render(text)
}

func (m NewArtifactModel) renderHint(text string) string {
	return "  " + lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(text)
}

func (m NewArtifactModel) renderError() string {
	return "  " + lipgloss.NewStyle().Foreground(tuistyles.ColorInvariant).Render(m.errMsg)
}

func (m *NewArtifactModel) createArtifact() (string, error) {
	info := typeInfos[m.typeCursor]
	result := m.form.Result()

	idPtr, ok := result.Fields["id"]
	if !ok || idPtr == nil {
		return "", fmt.Errorf("ID field missing")
	}
	id := strings.TrimSpace(*idPtr)

	titlePtr, ok := result.Fields["title"]
	if !ok || titlePtr == nil {
		return "", fmt.Errorf("title field missing")
	}
	title := strings.TrimSpace(*titlePtr)

	if id == "" || title == "" {
		return "", fmt.Errorf("ID and title are required")
	}
	if m.repo.GetByID(id) != nil {
		return "", fmt.Errorf("an artifact with ID %q already exists", id)
	}

	// Validate feature parent for types that require it.
	featureID := ""
	if info.NeedFeature {
		if fPtr, ok := result.Fields["feature"]; ok && fPtr != nil {
			featureID = strings.TrimSpace(*fPtr)
		}
		if featureID == "" {
			return "", fmt.Errorf("a parent feature is required for %s artifacts", info.Label)
		}
		if m.repo.GetByID(featureID) == nil {
			return "", fmt.Errorf("feature %q not found", featureID)
		}
	}

	// Build the YAML mapping node from form result in schema order.
	mapping := &yaml.Node{Kind: yaml.MappingNode}
	addScalarField(mapping, "id", id)
	addScalarField(mapping, "type", string(info.Type))

	schemaFields := schema.ForType(info.Type)
	for _, fd := range schemaFields {
		if fd.Name == "id" || fd.Name == "type" {
			continue
		}

		// Auto-managed timestamp fields.
		if fd.Name == "created" {
			addScalarField(mapping, "created", time.Now().Format("2006-01-02"))
			continue
		}
		if fd.Name == "updated" {
			continue // not set on creation
		}

		// Check scalar fields first.
		if valPtr, ok := result.Fields[fd.Name]; ok {
			val := strings.TrimSpace(*valPtr)
			if val != "" {
				addScalarField(mapping, fd.Name, val)
			}
			continue
		}

		// Then list fields.
		if valPtr, ok := result.Lists[fd.Name]; ok {
			items := splitLines(*valPtr)
			if len(items) > 0 {
				addStringListItems(mapping, fd.Name, items)
			}
		}
	}

	art := &model.Artifact{
		ID:             id,
		Type:           info.Type,
		Title:          title,
		Status:         model.StatusDraft,
		RawFrontMatter: mapping,
		Metadata:       parser.NodeToMap(mapping),
		Body:           "",
	}

	// Determine file path.
	filePath, err := m.determineFilePath(info, id, featureID)
	if err != nil {
		return "", err
	}

	art.FilePath = filePath
	content, err := parser.Serialize(art)
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		return "", err
	}

	return id, nil
}

func (m *NewArtifactModel) determineFilePath(info typeInfo, id, featureID string) (string, error) {
	switch info.Type {
	case model.TypeFeature:
		dir, err := m.repo.CreateFeatureDir(id)
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, "feature.md"), nil
	case model.TypeScenario:
		featureArt := m.repo.GetByID(featureID)
		if featureArt == nil {
			return "", fmt.Errorf("feature %q not found", featureID)
		}
		dir := filepath.Join(filepath.Dir(featureArt.FilePath), "scenarios")
		os.MkdirAll(dir, 0o755)
		return filepath.Join(dir, id+".md"), nil
	case model.TypeNote:
		featureArt := m.repo.GetByID(featureID)
		if featureArt == nil {
			return "", fmt.Errorf("feature %q not found", featureID)
		}
		dir := filepath.Join(filepath.Dir(featureArt.FilePath), "notes")
		os.MkdirAll(dir, 0o755)
		return filepath.Join(dir, id+".md"), nil
	case model.TypeConcept:
		dir := filepath.Join(m.repo.Root, "concepts")
		os.MkdirAll(dir, 0o755)
		return filepath.Join(dir, id+".md"), nil
	case model.TypeInvariant:
		dir := filepath.Join(m.repo.Root, "invariants")
		os.MkdirAll(dir, 0o755)
		return filepath.Join(dir, id+".md"), nil
	}
	return "", fmt.Errorf("unknown artifact type: %s", info.Type)
}

func addScalarField(mapping *yaml.Node, k, value string) {
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: k, Tag: "!!str"},
		&yaml.Node{Kind: yaml.ScalarNode, Value: value, Tag: "!!str"},
	)
}

func addStringListItems(mapping *yaml.Node, k string, items []string) {
	seqNode := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, item := range items {
		seqNode.Content = append(seqNode.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: item, Tag: "!!str"})
	}
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: k, Tag: "!!str"},
		seqNode,
	)
}

func splitLines(text string) []string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
