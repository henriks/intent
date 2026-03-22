package dialog

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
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

type dialogStep int

const (
	stepType dialogStep = iota
	stepTitle
	stepID
	stepFeature
	stepDetails
	stepConfirm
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
	repo          *repo.Repository
	step          dialogStep
	typeCursor    int
	titleInput    textinput.Model
	idInput       textinput.Model
	featureCursor int
	featureIDs    []string // feature IDs available for parent selection
	featureNames  []string // display strings
	idEdited      bool     // true once the user manually edits the ID
	errMsg        string
	width         int
	height        int

	// Type-specific detail fields collected after basic info.
	detailInputs  []textinput.Model
	detailLabels  []string
	detailCursor  int
}

// NewArtifactDialog creates the new-artifact dialog.
// currentArtifactID is the currently selected artifact (if any), used to
// pre-select the parent feature and default artifact type.
func NewArtifactDialog(r *repo.Repository, currentArtifactID string, width, height int) NewArtifactModel {
	ti := textinput.New()
	ti.Placeholder = "Short descriptive title"
	ti.CharLimit = 120
	ti.Width = 50

	idIn := textinput.New()
	idIn.Placeholder = "auto-derived from title"
	idIn.CharLimit = 80
	idIn.Width = 50

	// Build feature list for parent selector.
	features := r.ListByType(model.TypeFeature)
	featureIDs := []string{""}
	featureNames := []string{"(none)"}
	for _, f := range features {
		featureIDs = append(featureIDs, f.ID)
		featureNames = append(featureNames, f.ID+" — "+f.Title)
	}

	// Determine default feature: if current artifact is a feature, use it;
	// if it belongs to a feature (e.g. scenario/note), use its parent.
	defaultFeatureID := ""
	if currentArtifactID != "" {
		cur := r.GetByID(currentArtifactID)
		if cur != nil {
			switch cur.Type {
			case model.TypeFeature:
				defaultFeatureID = cur.ID
			case model.TypeScenario, model.TypeNote:
				if fid := cur.GetString("feature"); fid != "" {
					defaultFeatureID = fid
				}
			}
		}
	}

	// Find default feature cursor position.
	featureCursor := 0
	if defaultFeatureID != "" {
		for i, fid := range featureIDs {
			if fid == defaultFeatureID {
				featureCursor = i
				break
			}
		}
	}

	return NewArtifactModel{
		repo:          r,
		step:          stepType,
		titleInput:    ti,
		idInput:       idIn,
		featureIDs:    featureIDs,
		featureNames:  featureNames,
		featureCursor: featureCursor,
		width:         width,
		height:        height,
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
		case stepTitle:
			return m.updateTitleStep(msg)
		case stepID:
			return m.updateIDStep(msg)
		case stepFeature:
			return m.updateFeatureStep(msg)
		case stepDetails:
			return m.updateDetailsStep(msg)
		case stepConfirm:
			return m.updateConfirmStep(msg)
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
		m.step = stepTitle
		m.titleInput.Focus()
		return m, m.titleInput.Cursor.BlinkCmd()
	}
	return m, nil
}

func (m NewArtifactModel) updateTitleStep(msg tea.KeyMsg) (NewArtifactModel, tea.Cmd) {
	// #5: Go back to type selection.
	if key.Matches(msg, key.NewBinding(key.WithKeys("shift+tab"))) {
		m.titleInput.Blur()
		m.errMsg = ""
		m.step = stepType
		return m, nil
	}
	if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
		if strings.TrimSpace(m.titleInput.Value()) == "" {
			m.errMsg = "Title is required"
			return m, nil
		}
		m.errMsg = ""
		// Auto-derive ID if user hasn't manually edited it.
		if !m.idEdited {
			m.idInput.SetValue(m.deriveID())
		}
		m.step = stepID
		m.titleInput.Blur()
		m.idInput.Focus()
		return m, m.idInput.Cursor.BlinkCmd()
	}
	var cmd tea.Cmd
	m.titleInput, cmd = m.titleInput.Update(msg)
	return m, cmd
}

func (m NewArtifactModel) updateIDStep(msg tea.KeyMsg) (NewArtifactModel, tea.Cmd) {
	// #5: Go back to title.
	if key.Matches(msg, key.NewBinding(key.WithKeys("shift+tab"))) {
		m.idInput.Blur()
		m.errMsg = ""
		m.step = stepTitle
		m.titleInput.Focus()
		return m, m.titleInput.Cursor.BlinkCmd()
	}
	if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
		id := strings.TrimSpace(m.idInput.Value())
		if id == "" {
			m.errMsg = "ID is required"
			return m, nil
		}
		if m.repo.GetByID(id) != nil {
			m.errMsg = "An artifact with this ID already exists"
			return m, nil
		}
		m.errMsg = ""
		m.idInput.Blur()

		info := typeInfos[m.typeCursor]
		if info.NeedFeature {
			m.step = stepFeature
		} else {
			m.initDetailInputs()
			m.step = stepDetails
			if len(m.detailInputs) > 0 {
				m.detailInputs[0].Focus()
				return m, m.detailInputs[0].Cursor.BlinkCmd()
			}
		}
		return m, nil
	}
	m.idEdited = true
	var cmd tea.Cmd
	m.idInput, cmd = m.idInput.Update(msg)
	return m, cmd
}

func (m NewArtifactModel) updateFeatureStep(msg tea.KeyMsg) (NewArtifactModel, tea.Cmd) {
	switch {
	case key.Matches(msg, key.NewBinding(key.WithKeys("shift+tab"))):
		// #5: Go back to ID.
		m.errMsg = ""
		m.step = stepID
		m.idInput.Focus()
		return m, m.idInput.Cursor.BlinkCmd()
	case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
		if m.featureCursor > 0 {
			m.featureCursor--
		}
	case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
		if m.featureCursor < len(m.featureIDs)-1 {
			m.featureCursor++
		}
	case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
		selectedFeature := m.featureIDs[m.featureCursor]
		info := typeInfos[m.typeCursor]
		if info.NeedFeature && selectedFeature == "" {
			m.errMsg = "A parent feature is required for " + info.Label + " artifacts"
			return m, nil
		}
		m.errMsg = ""
		m.initDetailInputs()
		m.step = stepDetails
		if len(m.detailInputs) > 0 {
			m.detailInputs[0].Focus()
			return m, m.detailInputs[0].Cursor.BlinkCmd()
		}
	}
	return m, nil
}

func (m NewArtifactModel) updateConfirmStep(msg tea.KeyMsg) (NewArtifactModel, tea.Cmd) {
	switch {
	case key.Matches(msg, key.NewBinding(key.WithKeys("shift+tab"))):
		m.step = stepDetails
		if len(m.detailInputs) > 0 {
			idx := len(m.detailInputs) - 1
			m.detailCursor = idx
			m.detailInputs[idx].Focus()
			return m, m.detailInputs[idx].Cursor.BlinkCmd()
		}
		return m, nil
	case key.Matches(msg, key.NewBinding(key.WithKeys("enter", "y"))):
		id, err := m.createArtifact()
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		return m, func() tea.Msg { return CreatedMsg{ID: id} }
	case key.Matches(msg, key.NewBinding(key.WithKeys("n"))):
		return m, func() tea.Msg { return CancelMsg{} }
	}
	return m, nil
}

// initDetailInputs sets up the type-specific detail fields.
func (m *NewArtifactModel) initDetailInputs() {
	info := typeInfos[m.typeCursor]
	m.detailInputs = nil
	m.detailLabels = nil
	m.detailCursor = 0

	makeInput := func(placeholder string, charLimit int) textinput.Model {
		ti := textinput.New()
		ti.Placeholder = placeholder
		ti.CharLimit = charLimit
		ti.Width = 50
		return ti
	}

	switch info.Type {
	case model.TypeFeature:
		m.detailLabels = append(m.detailLabels, "Outcome (what success looks like)")
		m.detailInputs = append(m.detailInputs, makeInput("e.g. Users can retry failed checkouts", 200))
	case model.TypeConcept:
		m.detailLabels = append(m.detailLabels, "Definition")
		m.detailInputs = append(m.detailInputs, makeInput("Short definition of this concept", 200))
	case model.TypeScenario:
		m.detailLabels = append(m.detailLabels, "Given (precondition)")
		m.detailInputs = append(m.detailInputs, makeInput("e.g. a user with items in cart", 200))
		m.detailLabels = append(m.detailLabels, "When (action)")
		m.detailInputs = append(m.detailInputs, makeInput("e.g. checkout payment fails", 200))
		m.detailLabels = append(m.detailLabels, "Then (expected result)")
		m.detailInputs = append(m.detailInputs, makeInput("e.g. retry option is shown", 200))
	case model.TypeNote:
		m.detailLabels = append(m.detailLabels, "Decision")
		m.detailInputs = append(m.detailInputs, makeInput("What was decided?", 200))
	case model.TypeInvariant:
		m.detailLabels = append(m.detailLabels, "Statement (the rule)")
		m.detailInputs = append(m.detailInputs, makeInput("e.g. All API responses must include a request ID", 200))
	}
}

func (m NewArtifactModel) updateDetailsStep(msg tea.KeyMsg) (NewArtifactModel, tea.Cmd) {
	if len(m.detailInputs) == 0 {
		m.step = stepConfirm
		return m, nil
	}

	if key.Matches(msg, key.NewBinding(key.WithKeys("shift+tab"))) {
		m.detailInputs[m.detailCursor].Blur()
		if m.detailCursor > 0 {
			m.detailCursor--
			m.detailInputs[m.detailCursor].Focus()
			return m, m.detailInputs[m.detailCursor].Cursor.BlinkCmd()
		}
		// Go back to feature step or ID step.
		m.errMsg = ""
		info := typeInfos[m.typeCursor]
		if info.NeedFeature {
			m.step = stepFeature
		} else {
			m.step = stepID
			m.idInput.Focus()
			return m, m.idInput.Cursor.BlinkCmd()
		}
		return m, nil
	}

	if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
		// Move to next detail field or to confirm.
		if m.detailCursor < len(m.detailInputs)-1 {
			m.detailInputs[m.detailCursor].Blur()
			m.detailCursor++
			m.detailInputs[m.detailCursor].Focus()
			return m, m.detailInputs[m.detailCursor].Cursor.BlinkCmd()
		}
		// All detail fields done — move to confirm.
		m.detailInputs[m.detailCursor].Blur()
		m.errMsg = ""
		m.step = stepConfirm
		return m, nil
	}

	var cmd tea.Cmd
	m.detailInputs[m.detailCursor], cmd = m.detailInputs[m.detailCursor].Update(msg)
	return m, cmd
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
	case stepTitle:
		m.viewBreadcrumb(&b)
		b.WriteString(m.renderLabel("Title") + "\n")
		b.WriteString("  " + m.titleInput.View() + "\n")
		if m.errMsg != "" {
			b.WriteString(m.renderError() + "\n")
		}
		b.WriteString("\n" + m.renderHint("Enter to continue  S-Tab to go back"))
	case stepID:
		m.viewBreadcrumb(&b)
		b.WriteString(m.renderLabel("ID") + "\n")
		b.WriteString("  " + m.idInput.View() + "\n")
		if m.errMsg != "" {
			b.WriteString(m.renderError() + "\n")
		}
		b.WriteString("\n" + m.renderHint("Enter to continue  S-Tab to go back"))
	case stepFeature:
		m.viewBreadcrumb(&b)
		b.WriteString(m.renderLabel("Parent Feature") + "\n\n")
		for i, name := range m.featureNames {
			cursor := "  "
			if i == m.featureCursor {
				cursor = lipgloss.NewStyle().Foreground(tuistyles.ColorFeature).Render("> ")
			}
			style := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted)
			if i == m.featureCursor {
				style = lipgloss.NewStyle().Foreground(tuistyles.ColorBright)
			}
			b.WriteString("  " + cursor + style.Render(name) + "\n")
		}
		if m.errMsg != "" {
			b.WriteString(m.renderError() + "\n")
		}
		b.WriteString("\n" + m.renderHint("Enter to select  S-Tab to go back"))
	case stepDetails:
		m.viewBreadcrumb(&b)
		for i, label := range m.detailLabels {
			if i == m.detailCursor {
				b.WriteString(m.renderLabel(label) + "\n")
				b.WriteString("  " + m.detailInputs[i].View() + "\n\n")
			} else {
				val := m.detailInputs[i].Value()
				if val == "" {
					val = "(not set)"
				}
				dimLabel := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(label + ":")
				dimVal := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(" " + val)
				b.WriteString("  " + dimLabel + dimVal + "\n")
			}
		}
		if m.errMsg != "" {
			b.WriteString(m.renderError() + "\n")
		}
		b.WriteString("\n" + m.renderHint("Enter to continue  S-Tab to go back"))
	case stepConfirm:
		m.viewBreadcrumb(&b)
		b.WriteString("\n")
		m.viewSummary(&b)
		b.WriteString("\n" + m.renderHint("Enter/y to create  n to cancel  S-Tab to go back"))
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

func (m NewArtifactModel) viewBreadcrumb(b *strings.Builder) {
	info := typeInfos[m.typeCursor]
	badge := lipgloss.NewStyle().Foreground(tuistyles.TypeColor(info.Type)).
		Render("[" + info.Label + "]")
	parts := []string{badge}
	if m.titleInput.Value() != "" {
		parts = append(parts, lipgloss.NewStyle().Foreground(tuistyles.ColorBright).
			Render(m.titleInput.Value()))
	}
	if m.idInput.Value() != "" {
		parts = append(parts, lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).
			Render(m.idInput.Value()))
	}
	b.WriteString("  " + strings.Join(parts, "  ") + "\n\n")
}

func (m NewArtifactModel) viewSummary(b *strings.Builder) {
	info := typeInfos[m.typeCursor]
	labelStyle := lipgloss.NewStyle().Width(14).Foreground(tuistyles.ColorMuted)
	valStyle := lipgloss.NewStyle().Foreground(tuistyles.ColorBright)

	b.WriteString("  " + labelStyle.Render("Type:") + valStyle.Render(info.Label) + "\n")
	b.WriteString("  " + labelStyle.Render("Title:") + valStyle.Render(m.titleInput.Value()) + "\n")
	b.WriteString("  " + labelStyle.Render("ID:") + valStyle.Render(m.idInput.Value()) + "\n")
	if info.NeedFeature {
		featureName := m.featureNames[m.featureCursor]
		b.WriteString("  " + labelStyle.Render("Feature:") + valStyle.Render(featureName) + "\n")
	}
	for i, label := range m.detailLabels {
		val := m.detailInputs[i].Value()
		if val == "" {
			val = "(empty)"
		}
		// Use a short label for the summary.
		shortLabel := label
		if idx := strings.Index(label, " ("); idx > 0 {
			shortLabel = label[:idx]
		}
		b.WriteString("  " + labelStyle.Render(shortLabel+":") + valStyle.Render(val) + "\n")
	}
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

// deriveID generates an ID from the title: PREFIX-lowercased-hyphenated-words
func (m NewArtifactModel) deriveID() string {
	info := typeInfos[m.typeCursor]
	title := strings.TrimSpace(m.titleInput.Value())
	if title == "" {
		return info.Prefix + "-"
	}

	// Remove non-alphanumeric characters, lowercase, replace spaces with hyphens.
	re := regexp.MustCompile(`[^a-zA-Z0-9\s-]+`)
	slug := re.ReplaceAllString(title, "")
	slug = strings.ToLower(strings.TrimSpace(slug))

	// Collapse whitespace/hyphens into single hyphens.
	reSpaces := regexp.MustCompile(`[\s-]+`)
	slug = reSpaces.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")

	// Limit slug length.
	if len(slug) > 50 {
		slug = slug[:50]
		slug = strings.TrimRight(slug, "-")
	}

	return info.Prefix + "-" + slug
}

func (m *NewArtifactModel) createArtifact() (string, error) {
	info := typeInfos[m.typeCursor]
	artType := info.Type
	id := strings.TrimSpace(m.idInput.Value())
	title := strings.TrimSpace(m.titleInput.Value())
	featureID := ""
	if info.NeedFeature {
		featureID = m.featureIDs[m.featureCursor]
	}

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
		addScalarField(mapping, "outcome", m.detailValue(0))
	case model.TypeConcept:
		addScalarField(mapping, "definition", m.detailValue(0))
	case model.TypeScenario:
		addScalarField(mapping, "feature", featureID)
		addStringList(mapping, "given", m.detailValue(0))
		addStringList(mapping, "when", m.detailValue(1))
		addStringList(mapping, "then", m.detailValue(2))
	case model.TypeNote:
		addScalarField(mapping, "feature", featureID)
		addScalarField(mapping, "decision", m.detailValue(0))
	case model.TypeInvariant:
		addScalarField(mapping, "statement", m.detailValue(0))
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

	// Determine file path, creating directories as needed.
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

// detailValue returns the trimmed value of the i-th detail input, or empty string.
func (m *NewArtifactModel) detailValue(i int) string {
	if i < len(m.detailInputs) {
		return strings.TrimSpace(m.detailInputs[i].Value())
	}
	return ""
}

func addScalarField(mapping *yaml.Node, k, value string) {
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: k, Tag: "!!str"},
		&yaml.Node{Kind: yaml.ScalarNode, Value: value, Tag: "!!str"},
	)
}

// addStringList adds a YAML sequence field. If value is non-empty, creates a 1-item list.
func addStringList(mapping *yaml.Node, k, value string) {
	seqNode := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	if value != "" {
		seqNode.Content = append(seqNode.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: value, Tag: "!!str"})
	}
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: k, Tag: "!!str"},
		seqNode,
	)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
