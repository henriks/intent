package detail

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
	tuistyles "github.com/hsaksela/intent/tui/styles"
)

// SavedMsg is sent when an artifact has been saved.
type SavedMsg struct{ ID string }

// SaveErrorMsg is sent when saving an artifact fails.
type SaveErrorMsg struct{ Err error }

// NoArtifactMsg is sent when an action is attempted with no artifact selected.
type NoArtifactMsg struct{}

// EditMode tracks the detail panel's state.
type EditMode int

const (
	ModeView EditMode = iota
	ModeEditMeta
)

// Model is the artifact detail/view panel.
type Model struct {
	artifact *model.Artifact
	repo     *repo.Repository
	viewport viewport.Model
	width    int
	height   int

	mode     EditMode
	metaForm MetadataForm
}

type bodyEditorFinishedMsg struct {
	Path string
	Err  error
}

// New creates a detail panel.
func New(r *repo.Repository, width, height int) Model {
	vp := viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))
	return Model{
		repo:     r,
		viewport: vp,
		width:    width,
		height:   height,
		mode:     ModeView,
	}
}

func (m *Model) SetArtifact(art *model.Artifact) {
	m.artifact = art
	m.mode = ModeView
	m.viewport.SetContent(m.renderArtifact())
	m.viewport.GotoTop()
}

// EnterEditMode opens the metadata form for the current artifact.
func (m *Model) EnterEditMode() {
	if m.artifact == nil {
		return
	}
	m.metaForm = BuildMetadataForm(m.artifact, m.repo, m.width, m.height)
	m.mode = ModeEditMeta
}

// ClearArtifact resets the detail panel to show no artifact (#11).
func (m *Model) ClearArtifact() {
	m.artifact = nil
	m.mode = ModeView
	m.viewport.SetContent("")
}

func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
	m.viewport.SetWidth(w)
	m.viewport.SetHeight(h)
	if m.artifact != nil && m.mode == ModeView {
		m.viewport.SetContent(m.renderArtifact())
	}
}

func (m *Model) SetRepo(r *repo.Repository) {
	m.repo = r
}

func (m Model) Mode() EditMode {
	return m.mode
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch m.mode {
	case ModeEditMeta:
		return m.updateEditMeta(msg)
	default:
		return m.updateView(msg)
	}
}

func (m Model) updateView(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case bodyEditorFinishedMsg:
		changed, err := applyExternalBodyEdit(m.artifact, m.repo, msg.Path, msg.Err)
		m.viewport.SetContent(m.renderArtifact())
		if err != nil {
			return m, func() tea.Msg { return SaveErrorMsg{Err: err} }
		}
		if changed {
			return m, func() tea.Msg { return SavedMsg{ID: m.artifact.ID} }
		}
		return m, nil
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("e"))):
			if m.artifact == nil {
				return m, func() tea.Msg { return NoArtifactMsg{} }
			}
			m.metaForm = BuildMetadataForm(m.artifact, m.repo, m.width, m.height)
			m.mode = ModeEditMeta
			return m, m.metaForm.Init()
		case key.Matches(msg, key.NewBinding(key.WithKeys("b"))):
			if m.artifact == nil {
				return m, func() tea.Msg { return NoArtifactMsg{} }
			}
			cmd, err := startExternalBodyEdit(m.artifact)
			if err != nil {
				return m, func() tea.Msg { return SaveErrorMsg{Err: err} }
			}
			return m, cmd
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m Model) updateEditMeta(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("esc"))) {
			m.mode = ModeView
			m.viewport.SetContent(m.renderArtifact())
			return m, nil
		}
	case FormSubmitMsg:
		result := m.metaForm.Result()
		if ApplyFormResult(m.artifact, result, m.repo) {
			// Auto-set updated timestamp.
			setFieldOnNode(m.artifact, "updated", time.Now().Format("2006-01-02"))
			if err := m.repo.WriteArtifact(m.artifact); err != nil {
				m.mode = ModeView
				m.viewport.SetContent(m.renderArtifact())
				return m, func() tea.Msg { return SaveErrorMsg{Err: err} }
			}
			m.repo.Reload()
		}
		m.mode = ModeView
		m.viewport.SetContent(m.renderArtifact())
		return m, func() tea.Msg { return SavedMsg{ID: m.artifact.ID} }
	}

	var cmd tea.Cmd
	m.metaForm, cmd = m.metaForm.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.artifact == nil {
		return lipgloss.NewStyle().
			Foreground(tuistyles.ColorMuted).
			Width(m.width).
			Height(m.height).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Select an artifact from the tree")
	}

	switch m.mode {
	case ModeEditMeta:
		header := lipgloss.NewStyle().Bold(true).
			Foreground(tuistyles.ColorFeature).
			Render("Editing: " + m.artifact.ID + "  (Esc cancel, Ctrl+S save)")
		return header + "\n" + m.metaForm.View()
	default:
		return m.viewport.View()
	}
}

func (m Model) renderArtifact() string {
	art := m.artifact
	if art == nil {
		return ""
	}

	var b strings.Builder
	w := m.width - 2

	typeColor := tuistyles.TypeColor(art.Type)
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(typeColor)
	b.WriteString(titleStyle.Render(art.Title))
	b.WriteString("\n")

	badgeStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(typeColor).
		Padding(0, 1)
	statusStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(lipgloss.Color("#888888")).
		Padding(0, 1)

	b.WriteString(badgeStyle.Render(string(art.Type)))
	b.WriteString(" ")
	b.WriteString(statusStyle.Render(string(art.Status)))
	b.WriteString("\n")

	separator := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(strings.Repeat("─", w))
	b.WriteString(separator)
	b.WriteString("\n\n")

	labelStyle := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Width(16)
	valueStyle := lipgloss.NewStyle().Foreground(tuistyles.ColorBright)
	refStyle := lipgloss.NewStyle().Foreground(tuistyles.ColorFeature).Underline(true)

	writeField := func(label, value string) {
		b.WriteString(labelStyle.Render(label + ":"))
		b.WriteString(valueStyle.Render(value))
		b.WriteString("\n")
	}

	writeRefField := func(label string, ids []string) {
		b.WriteString(labelStyle.Render(label + ":"))
		if len(ids) == 0 {
			b.WriteString(valueStyle.Render("(none)"))
			b.WriteString("\n")
			return
		}
		b.WriteString("\n")
		for _, id := range ids {
			title := ""
			if target := m.repo.GetByID(id); target != nil {
				title = target.Title
			}
			b.WriteString("  ")
			b.WriteString(refStyle.Render(id))
			if title != "" {
				b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(" — " + title))
			}
			b.WriteString("\n")
		}
	}

	writeListField := func(label string, items []string) {
		b.WriteString(labelStyle.Render(label + ":"))
		if len(items) == 0 {
			b.WriteString(valueStyle.Render("(none)"))
			b.WriteString("\n")
			return
		}
		b.WriteString("\n")
		for _, item := range items {
			b.WriteString("  • ")
			b.WriteString(valueStyle.Render(item))
			b.WriteString("\n")
		}
	}

	writeField("ID", art.ID)

	switch art.Type {
	case model.TypeFeature:
		writeField("Outcome", art.Outcome())
		writeListField("In scope", art.InScope())
		writeListField("Out of scope", art.OutOfScope())
		writeRefField("Touches", art.Touches())
		writeRefField("Specified by", derivedFeatureMirrorIDs(m.repo, art.ID, "specified_by"))
		writeRefField("Notes", derivedFeatureMirrorIDs(m.repo, art.ID, "notes"))
		if s := art.Supersedes(); s != "" {
			writeField("Supersedes", s)
		}

	case model.TypeConcept:
		writeField("Definition", art.Definition())
		writeListField("Aliases", art.Aliases())
		writeRefField("Related to", art.RelatedTo())

	case model.TypeScenario:
		writeRefField("Feature", []string{art.Feature()})
		writeListField("Given", art.Given())
		writeListField("When", art.When())
		writeListField("Then", art.Then())
		writeRefField("Touches", art.Touches())

	case model.TypeNote:
		writeRefField("Feature", []string{art.Feature()})
		writeField("Decision", art.Decision())
		writeListField("Because", art.Because())
		writeListField("Rejected", art.Rejected())
		writeListField("Consequences", art.Consequences())

	case model.TypeInvariant:
		writeField("Statement", art.Statement())
		writeRefField("Applies to", art.AppliesTo())
		writeRefField("Verified by", art.VerifiedBy())
	}

	if tags := art.Tags(); len(tags) > 0 {
		writeListField("Tags", tags)
	}

	if art.Body != "" {
		b.WriteString("\n")
		b.WriteString(separator)
		b.WriteString("\n\n")
		b.WriteString(renderMarkdownBody(art.Body, max(20, w)))
	}

	return b.String()
}

func renderMarkdownBody(body string, width int) string {
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(width),
		glamour.WithPreservedNewLines(),
	)
	if err != nil {
		return lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(body)
	}

	out, err := renderer.Render(body)
	if err != nil {
		return lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(body)
	}

	return strings.TrimRight(out, "\n")
}

func startExternalBodyEdit(art *model.Artifact) (tea.Cmd, error) {
	tmp, err := os.CreateTemp("", bodyEditTempPattern(art.ID))
	if err != nil {
		return nil, fmt.Errorf("create temp body file: %w", err)
	}
	path := tmp.Name()
	if _, err := tmp.WriteString(art.Body); err != nil {
		tmp.Close()
		_ = os.Remove(path)
		return nil, fmt.Errorf("write temp body file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(path)
		return nil, fmt.Errorf("close temp body file: %w", err)
	}

	cmd := externalEditorCommand(path)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return bodyEditorFinishedMsg{Path: path, Err: err}
	}), nil
}

func applyExternalBodyEdit(art *model.Artifact, r *repo.Repository, path string, editorErr error) (bool, error) {
	defer func() { _ = os.Remove(path) }()

	if editorErr != nil {
		return false, fmt.Errorf("running editor: %w", editorErr)
	}
	if art == nil {
		return false, fmt.Errorf("no artifact selected")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("read edited body: %w", err)
	}
	newBody := string(data)
	if newBody == art.Body {
		return false, nil
	}

	art.Body = newBody
	setFieldOnNode(art, "updated", time.Now().Format("2006-01-02"))
	if err := r.WriteArtifact(art); err != nil {
		return false, err
	}
	if err := r.Reload(); err != nil {
		return false, err
	}
	return true, nil
}

func externalEditorCommand(path string) *exec.Cmd {
	editor := strings.TrimSpace(os.Getenv("VISUAL"))
	if editor == "" {
		editor = strings.TrimSpace(os.Getenv("EDITOR"))
	}
	if editor == "" {
		editor = "vi"
	}
	return exec.Command("sh", "-c", editor+" "+shellQuote(path))
}

func bodyEditTempPattern(id string) string {
	id = strings.ReplaceAll(id, string(os.PathSeparator), "-")
	return "intent-" + id + "-*.md"
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
