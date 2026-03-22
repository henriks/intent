package dialog

import (
	"os"
	"path/filepath"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/parser"
	"github.com/hsaksela/intent/repo"
	tuistyles "github.com/hsaksela/intent/tui/styles"
	"gopkg.in/yaml.v3"
)

// CreatedMsg is sent when a new artifact has been successfully created.
type CreatedMsg struct{ ID string }

// CancelMsg is sent when the dialog is cancelled.
type CancelMsg struct{}

// NewArtifactModel is the new artifact creation dialog.
type NewArtifactModel struct {
	repo      *repo.Repository
	form      *huh.Form
	artType   string
	id        string
	title     string
	featureID string
	width     int
	height    int
}

// NewArtifactDialog creates the new-artifact form.
func NewArtifactDialog(r *repo.Repository, width, height int) NewArtifactModel {
	m := NewArtifactModel{
		repo:   r,
		width:  width,
		height: height,
	}
	m.artType = "feature"
	m.buildForm()
	return m
}

func (m *NewArtifactModel) buildForm() {
	// Gather existing feature IDs for the feature selector.
	featureOpts := []huh.Option[string]{huh.NewOption("(none)", "")}
	for _, art := range m.repo.ListByType(model.TypeFeature) {
		featureOpts = append(featureOpts, huh.NewOption(art.ID+" — "+art.Title, art.ID))
	}

	m.form = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Artifact Type").
				Options(
					huh.NewOption("Feature", "feature"),
					huh.NewOption("Concept", "concept"),
					huh.NewOption("Scenario", "scenario"),
					huh.NewOption("Note", "note"),
					huh.NewOption("Invariant", "invariant"),
				).
				Value(&m.artType),
			huh.NewInput().
				Title("ID").
				Placeholder("e.g. FEAT-my-feature").
				Value(&m.id),
			huh.NewInput().
				Title("Title").
				Placeholder("Short descriptive title").
				Value(&m.title),
			huh.NewSelect[string]().
				Title("Parent Feature (for scenario/note)").
				Options(featureOpts...).
				Value(&m.featureID),
		),
	).WithShowHelp(true).WithShowErrors(true)
}

func (m NewArtifactModel) Init() tea.Cmd {
	return m.form.Init()
}

func (m NewArtifactModel) Update(msg tea.Msg) (NewArtifactModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("esc"))) {
			return m, func() tea.Msg { return CancelMsg{} }
		}
	}

	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}

	if m.form.State == huh.StateCompleted {
		id, err := m.createArtifact()
		if err != nil {
			return m, func() tea.Msg { return CancelMsg{} }
		}
		return m, func() tea.Msg { return CreatedMsg{ID: id} }
	}

	return m, cmd
}

func (m NewArtifactModel) View() string {
	header := lipgloss.NewStyle().Bold(true).
		Foreground(tuistyles.ColorFeature).
		Render("New Artifact  (Esc to cancel)")
	return header + "\n\n" + m.form.View()
}

func (m *NewArtifactModel) createArtifact() (string, error) {
	artType := model.ArtifactType(m.artType)
	id := m.id
	title := m.title
	featureID := m.featureID

	if id == "" || title == "" {
		return "", os.ErrInvalid
	}
	if m.repo.GetByID(id) != nil {
		return "", os.ErrExist
	}

	// Build the YAML mapping node.
	mapping := &yaml.Node{Kind: yaml.MappingNode}
	addScalarField(mapping, "id", id)
	addScalarField(mapping, "type", string(artType))
	addScalarField(mapping, "title", title)
	addScalarField(mapping, "status", "draft")
	addScalarField(mapping, "created", time.Now().Format("2006-01-02"))

	switch artType {
	case model.TypeFeature:
		addScalarField(mapping, "outcome", "")
	case model.TypeConcept:
		addScalarField(mapping, "definition", "")
	case model.TypeScenario:
		addScalarField(mapping, "feature", featureID)
		addEmptyList(mapping, "given")
		addEmptyList(mapping, "when")
		addEmptyList(mapping, "then")
	case model.TypeNote:
		addScalarField(mapping, "feature", featureID)
		addScalarField(mapping, "decision", "")
	case model.TypeInvariant:
		addScalarField(mapping, "statement", "")
	}

	art := &model.Artifact{
		ID:             id,
		Type:           artType,
		Title:          title,
		Status:         model.StatusDraft,
		RawFrontMatter: mapping,
		Metadata:       parser.NodeToMap(mapping),
		Body:           "",
	}

	// Determine file path.
	var filePath string
	switch artType {
	case model.TypeFeature:
		dir, err := m.repo.CreateFeatureDir(id)
		if err != nil {
			return "", err
		}
		filePath = filepath.Join(dir, "feature.md")
	case model.TypeScenario:
		featureArt := m.repo.GetByID(featureID)
		if featureArt == nil {
			return "", os.ErrInvalid
		}
		dir := filepath.Join(filepath.Dir(featureArt.FilePath), "scenarios")
		os.MkdirAll(dir, 0o755)
		filePath = filepath.Join(dir, id+".md")
	case model.TypeNote:
		featureArt := m.repo.GetByID(featureID)
		if featureArt == nil {
			return "", os.ErrInvalid
		}
		dir := filepath.Join(filepath.Dir(featureArt.FilePath), "notes")
		os.MkdirAll(dir, 0o755)
		filePath = filepath.Join(dir, id+".md")
	case model.TypeConcept:
		dir := filepath.Join(m.repo.Root, "concepts")
		os.MkdirAll(dir, 0o755)
		filePath = filepath.Join(dir, id+".md")
	case model.TypeInvariant:
		dir := filepath.Join(m.repo.Root, "invariants")
		os.MkdirAll(dir, 0o755)
		filePath = filepath.Join(dir, id+".md")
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

func addScalarField(mapping *yaml.Node, key, value string) {
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key, Tag: "!!str"},
		&yaml.Node{Kind: yaml.ScalarNode, Value: value, Tag: "!!str"},
	)
}

func addEmptyList(mapping *yaml.Node, key string) {
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key, Tag: "!!str"},
		&yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"},
	)
}
