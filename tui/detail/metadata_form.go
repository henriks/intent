package detail

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/parser"
	"github.com/hsaksela/intent/repo"
	"github.com/hsaksela/intent/schema"
	tuistyles "github.com/hsaksela/intent/tui/styles"
	zone "github.com/lrstanley/bubblezone"
)

// FormSubmitMsg is sent when the user submits the form.
type FormSubmitMsg struct{}

// FormMode distinguishes editing an existing artifact from creating a new one.
type FormMode int

const (
	FormModeEdit   FormMode = iota // editing existing artifact (skips id, type)
	FormModeCreate                 // creating new artifact (includes id field)
)

// FormResult holds current values for each editable field.
type FormResult struct {
	Fields map[string]*string // scalar fields: name → pointer
	Lists  map[string]*string // list fields: name → pointer (newline-separated)
}

// fieldKind determines how a form field is rendered and edited.
type fieldKind int

const (
	fieldInput    fieldKind = iota // short single-line input
	fieldTextArea                  // multi-line textarea (long scalars, lists)
	fieldEnum                      // select from predefined values
)

// formField is a single editable field in the metadata form.
type formField struct {
	Name      string
	Label     string
	Kind      fieldKind
	Hint      string // description text (e.g. ref hints)
	Category  string // "identity", "content", "refs", "metadata"
	LayoutRow int    // fields with the same LayoutRow render side-by-side

	// Editing state (only one is active based on Kind).
	Input    textinput.Model
	TextArea textarea.Model
	EnumOpts []string
	EnumIdx  int

	// Value pointers that we read results from.
	ValuePtr *string
	IsList   bool
	ZoneID   string

	// Autocomplete for ref fields.
	Completions         []string // all available IDs
	filteredCompletions []string // filtered by current input
	completionIdx       int     // -1 = no selection
}

// MetadataForm is a custom form model with column layout and mouse support.
type MetadataForm struct {
	fields   []formField
	cursor   int
	width    int
	height   int
	prefix   string // zone ID prefix
	offset   int    // scroll offset for viewport
	mode     FormMode
	idEdited bool               // creation mode: tracks if user manually edited the ID
	artType  model.ArtifactType // creation mode: for ID prefix derivation
}

// BuildMetadataForm constructs a MetadataForm for editing an artifact's metadata.
func BuildMetadataForm(art *model.Artifact, r *repo.Repository, width, height int) MetadataForm {
	prefix := zone.NewPrefix()
	schemaFields := schema.ForType(art.Type)

	var fields []formField
	for _, fd := range schemaFields {
		if fd.Name == "id" || fd.Name == "type" || fd.Name == "created" || fd.Name == "updated" {
			continue
		}
		fields = append(fields, buildField(fd, art, r, width, prefix))
	}

	assignLayoutRows(fields)

	m := MetadataForm{
		fields: fields,
		width:  width,
		height: height,
		prefix: prefix,
		mode:   FormModeEdit,
	}

	if len(m.fields) > 0 {
		m.focusField(0)
	}

	return m
}

// BuildCreationForm constructs a MetadataForm for creating a new artifact.
// It includes the id field (editable) and pre-populates sensible defaults.
func BuildCreationForm(artType model.ArtifactType, r *repo.Repository, width, height int) MetadataForm {
	prefix := zone.NewPrefix()
	schemaFields := schema.ForType(artType)

	// Seed artifact with defaults so field builders can read current values.
	seed := &model.Artifact{
		Type:   artType,
		Status: model.StatusDraft,
		Metadata: map[string]any{
			"status": "draft",
		},
	}

	// Build fields with title before id (id auto-derives from title).
	var fields []formField
	var idField *formField
	for _, fd := range schemaFields {
		if fd.Name == "type" || fd.Name == "created" || fd.Name == "updated" {
			continue
		}
		f := buildField(fd, seed, r, width, prefix)
		if fd.Name == "id" {
			idField = &f
			continue // insert after title
		}
		fields = append(fields, f)
		if fd.Name == "title" && idField != nil {
			fields = append(fields, *idField)
			idField = nil
		}
	}

	assignLayoutRows(fields)

	m := MetadataForm{
		fields:  fields,
		width:   width,
		height:  height,
		prefix:  prefix,
		mode:    FormModeCreate,
		artType: artType,
	}

	if len(m.fields) > 0 {
		m.focusField(0)
	}

	return m
}

// buildField creates a formField from a schema field definition and an artifact's current values.
func buildField(fd schema.FieldDef, art *model.Artifact, r *repo.Repository, width int, prefix string) formField {
	f := formField{
		Name:   fd.Name,
		Label:  fd.Name,
		ZoneID: prefix + fd.Name,
	}

	// Categorize.
	switch {
	case isIdentityField(fd.Name):
		f.Category = "identity"
	case fd.Type == schema.IDRef || fd.Type == schema.IDRefList:
		f.Category = "refs"
		f.Hint = refHint(r, fd)
	case isMetadataField(fd.Name):
		f.Category = "metadata"
	default:
		f.Category = "content"
	}

	// Build the field based on schema type.
	switch fd.Type {
	case schema.Enum:
		f.Kind = fieldEnum
		f.EnumOpts = fd.AllowedEnumValues
		currentVal := art.GetString(fd.Name)
		for i, v := range f.EnumOpts {
			if v == currentVal {
				f.EnumIdx = i
				break
			}
		}
		valPtr := new(string)
		*valPtr = currentVal
		f.ValuePtr = valPtr

	case schema.Scalar:
		currentVal := art.GetString(fd.Name)
		valPtr := new(string)
		*valPtr = currentVal
		f.ValuePtr = valPtr

		if isLongField(fd.Name) {
			f.Kind = fieldTextArea
			ta := textarea.New()
			ta.SetValue(currentVal)
			ta.SetWidth(width - 6)
			ta.SetHeight(3)
			ta.CharLimit = 0
			f.TextArea = ta
		} else {
			f.Kind = fieldInput
			ti := textinput.New()
			ti.SetValue(currentVal)
			ti.Width = width - 6
			f.Input = ti
		}

	case schema.IDRef:
		f.Kind = fieldInput
		currentVal := art.GetString(fd.Name)
		valPtr := new(string)
		*valPtr = currentVal
		f.ValuePtr = valPtr
		ti := textinput.New()
		ti.SetValue(currentVal)
		ti.Width = width - 6
		f.Input = ti
		f.Completions = refCompletions(r, fd)
		f.completionIdx = -1

	case schema.IDRefList:
		f.Kind = fieldTextArea
		f.IsList = true
		currentList := art.GetStringList(fd.Name)
		valPtr := new(string)
		*valPtr = strings.Join(currentList, "\n")
		f.ValuePtr = valPtr
		f.Label = fd.Name + " (one per line)"
		ta := textarea.New()
		ta.SetValue(*valPtr)
		ta.SetWidth(width - 6)
		ta.SetHeight(3)
		ta.CharLimit = 0
		f.TextArea = ta
		f.Completions = refCompletions(r, fd)
		f.completionIdx = -1

	case schema.StringList:
		f.Kind = fieldTextArea
		f.IsList = true
		currentList := art.GetStringList(fd.Name)
		valPtr := new(string)
		*valPtr = strings.Join(currentList, "\n")
		f.ValuePtr = valPtr
		f.Label = fd.Name + " (one per line)"
		ta := textarea.New()
		ta.SetValue(*valPtr)
		ta.SetWidth(width - 6)
		ta.SetHeight(3)
		ta.CharLimit = 0
		f.TextArea = ta
	}

	return f
}

// assignLayoutRows groups short fields on the same row for column rendering.
func assignLayoutRows(fields []formField) {
	row := 0
	i := 0
	for i < len(fields) {
		f := &fields[i]

		// Long fields and textareas always get their own row.
		if f.Kind == fieldTextArea {
			f.LayoutRow = row
			row++
			i++
			continue
		}

		// Check if this is a short field that can be paired.
		if isShortLayoutField(f.Name) && i+1 < len(fields) {
			// Look ahead for more short fields to pair.
			start := i
			for i < len(fields) && isShortLayoutField(fields[i].Name) && fields[i].Kind != fieldTextArea && i-start < 3 {
				fields[i].LayoutRow = row
				i++
			}
			row++
			continue
		}

		// Pairable metadata fields (tags + owners).
		if isPairableMetadataField(f.Name) && i+1 < len(fields) && isPairableMetadataField(fields[i+1].Name) {
			fields[i].LayoutRow = row
			fields[i+1].LayoutRow = row
			row++
			i += 2
			continue
		}

		f.LayoutRow = row
		row++
		i++
	}
}

func isShortLayoutField(name string) bool {
	switch name {
	case "status", "created", "updated":
		return true
	}
	return false
}

func isPairableMetadataField(name string) bool {
	switch name {
	case "tags", "aliases":
		return true
	}
	return false
}

func (m *MetadataForm) focusField(idx int) {
	// Blur current.
	if m.cursor >= 0 && m.cursor < len(m.fields) {
		f := &m.fields[m.cursor]
		switch f.Kind {
		case fieldInput:
			f.Input.Blur()
		case fieldTextArea:
			f.TextArea.Blur()
		}
		f.filteredCompletions = nil
		f.completionIdx = -1
	}

	m.cursor = idx
	if idx >= 0 && idx < len(m.fields) {
		f := &m.fields[idx]
		switch f.Kind {
		case fieldInput:
			f.Input.Focus()
			if len(f.Completions) > 0 {
				f.filteredCompletions = filterCompletions(f.Completions, f.Input.Value())
				if len(f.filteredCompletions) > 0 {
					f.completionIdx = 0
				}
			}
		case fieldTextArea:
			f.TextArea.Focus()
			if len(f.Completions) > 0 {
				currentLine := getCurrentLine(&f.TextArea)
				f.filteredCompletions = filterCompletions(f.Completions, currentLine)
				if len(f.filteredCompletions) > 0 {
					f.completionIdx = 0
				}
			}
		}
	}
}

// Init returns the initial command (cursor blink).
func (m MetadataForm) Init() tea.Cmd {
	if len(m.fields) > 0 && m.fields[0].Kind == fieldInput {
		return m.fields[0].Input.Cursor.BlinkCmd()
	}
	return nil
}

// Update handles keyboard/mouse input.
func (m MetadataForm) Update(msg tea.Msg) (MetadataForm, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		if msg.Type == tea.MouseLeft {
			for i := range m.fields {
				if zone.Get(m.fields[i].ZoneID).InBounds(msg) {
					m.focusField(i)
					return m, nil
				}
			}
		}
		return m, nil

	case tea.KeyMsg:
		// Check if current field has an active autocomplete dropdown.
		hasCompletions := false
		if m.cursor >= 0 && m.cursor < len(m.fields) {
			f := &m.fields[m.cursor]
			hasCompletions = len(f.Completions) > 0 && len(f.filteredCompletions) > 0
		}

		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("tab"))):
			// Tab accepts a completion when the dropdown is open.
			if hasCompletions {
				f := &m.fields[m.cursor]
				if f.completionIdx >= 0 && f.completionIdx < len(f.filteredCompletions) {
					m.acceptCompletion(f)
					return m, nil
				}
			}
			next := m.cursor + 1
			if next >= len(m.fields) {
				m.syncValues()
				return m, func() tea.Msg { return FormSubmitMsg{} }
			}
			m.focusField(next)
			return m, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("shift+tab"))):
			if m.cursor > 0 {
				m.focusField(m.cursor - 1)
			}
			return m, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+s"))):
			m.syncValues()
			return m, func() tea.Msg { return FormSubmitMsg{} }

		case key.Matches(msg, key.NewBinding(key.WithKeys("escape"))):
			// Esc dismisses completions first; if no completions, pass through.
			if hasCompletions {
				f := &m.fields[m.cursor]
				f.filteredCompletions = nil
				f.completionIdx = -1
				return m, nil
			}
		}

		// Per-field key handling.
		if m.cursor >= 0 && m.cursor < len(m.fields) {
			f := &m.fields[m.cursor]

			// Enum fields.
			if f.Kind == fieldEnum {
				switch {
				case key.Matches(msg, key.NewBinding(key.WithKeys("left", "h"))):
					if f.EnumIdx > 0 {
						f.EnumIdx--
						*f.ValuePtr = f.EnumOpts[f.EnumIdx]
					}
					return m, nil
				case key.Matches(msg, key.NewBinding(key.WithKeys("right", "l"))):
					if f.EnumIdx < len(f.EnumOpts)-1 {
						f.EnumIdx++
						*f.ValuePtr = f.EnumOpts[f.EnumIdx]
					}
					return m, nil
				case key.Matches(msg, key.NewBinding(key.WithKeys("enter", " "))):
					f.EnumIdx = (f.EnumIdx + 1) % len(f.EnumOpts)
					*f.ValuePtr = f.EnumOpts[f.EnumIdx]
					return m, nil
				}
				return m, nil
			}

			// Autocomplete navigation.
			if hasCompletions {
				switch {
				case key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+p"))):
					if f.completionIdx > 0 {
						f.completionIdx--
					} else {
						f.completionIdx = len(f.filteredCompletions) - 1
					}
					return m, nil
				case key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+n"))):
					if f.completionIdx < len(f.filteredCompletions)-1 {
						f.completionIdx++
					} else {
						f.completionIdx = 0
					}
					return m, nil
				case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
					if f.completionIdx >= 0 {
						m.acceptCompletion(f)
						return m, nil
					}
				}
			}
		}
	}

	// Forward to active field.
	if m.cursor >= 0 && m.cursor < len(m.fields) {
		f := &m.fields[m.cursor]
		var cmd tea.Cmd
		switch f.Kind {
		case fieldInput:
			f.Input, cmd = f.Input.Update(msg)
			// Auto-derive ID from title in creation mode.
			if m.mode == FormModeCreate {
				if f.Name == "title" && !m.idEdited {
					derived := deriveID(m.artType, f.Input.Value())
					for j := range m.fields {
						if m.fields[j].Name == "id" {
							m.fields[j].Input.SetValue(derived)
							*m.fields[j].ValuePtr = derived
							break
						}
					}
				} else if f.Name == "id" {
					m.idEdited = true
				}
			}
			// Update autocomplete for ref fields.
			if len(f.Completions) > 0 {
				f.filteredCompletions = filterCompletions(f.Completions, f.Input.Value())
				if len(f.filteredCompletions) > 0 {
					f.completionIdx = 0
				} else {
					f.completionIdx = -1
				}
			}
		case fieldTextArea:
			f.TextArea, cmd = f.TextArea.Update(msg)
			// Update autocomplete for ref textarea fields.
			if len(f.Completions) > 0 {
				currentLine := getCurrentLine(&f.TextArea)
				f.filteredCompletions = filterCompletions(f.Completions, currentLine)
				if len(f.filteredCompletions) > 0 {
					f.completionIdx = 0
				} else {
					f.completionIdx = -1
				}
			}
		}
		return m, cmd
	}

	return m, nil
}

// acceptCompletion inserts the selected completion into the field.
func (m *MetadataForm) acceptCompletion(f *formField) {
	if f.completionIdx < 0 || f.completionIdx >= len(f.filteredCompletions) {
		return
	}
	selected := f.filteredCompletions[f.completionIdx]
	if f.Kind == fieldInput {
		f.Input.SetValue(selected)
		*f.ValuePtr = selected
	} else if f.Kind == fieldTextArea {
		replaceCurrentLine(&f.TextArea, selected)
	}
	f.filteredCompletions = nil
	f.completionIdx = -1
}

// syncValues reads current widget values back into ValuePtr.
func (m *MetadataForm) syncValues() {
	for i := range m.fields {
		f := &m.fields[i]
		switch f.Kind {
		case fieldInput:
			*f.ValuePtr = f.Input.Value()
		case fieldTextArea:
			*f.ValuePtr = f.TextArea.Value()
		case fieldEnum:
			// Already synced on change.
		}
	}
}

// Result builds a FormResult from current field values.
func (m *MetadataForm) Result() *FormResult {
	m.syncValues()
	result := &FormResult{
		Fields: make(map[string]*string),
		Lists:  make(map[string]*string),
	}
	for i := range m.fields {
		f := &m.fields[i]
		if f.IsList {
			result.Lists[f.Name] = f.ValuePtr
		} else {
			result.Fields[f.Name] = f.ValuePtr
		}
	}
	return result
}

// View renders the form with column layout.
func (m MetadataForm) View() string {
	var b strings.Builder
	w := m.width - 2

	labelStyle := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted)
	sectionStyle := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Bold(true)

	// Group fields by layout row.
	type rowGroup struct {
		row    int
		fields []*formField
	}
	var rows []rowGroup
	lastRow := -1
	for i := range m.fields {
		f := &m.fields[i]
		if f.LayoutRow != lastRow {
			rows = append(rows, rowGroup{row: f.LayoutRow, fields: []*formField{f}})
			lastRow = f.LayoutRow
		} else {
			rows[len(rows)-1].fields = append(rows[len(rows)-1].fields, f)
		}
	}

	currentCategory := ""
	for _, rg := range rows {
		cat := rg.fields[0].Category

		// Section header when category changes.
		if cat != currentCategory {
			if currentCategory != "" {
				b.WriteString("\n")
			}
			switch cat {
			case "content":
				b.WriteString(sectionStyle.Render("─── Content " + strings.Repeat("─", max(0, w-13))) + "\n")
			case "refs":
				b.WriteString(sectionStyle.Render("─── References " + strings.Repeat("─", max(0, w-16))) + "\n")
			case "metadata":
				b.WriteString(sectionStyle.Render("─── Metadata " + strings.Repeat("─", max(0, w-14))) + "\n")
			}
			currentCategory = cat
		}

		if len(rg.fields) == 1 {
			// Single field — full width.
			f := rg.fields[0]
			rendered := m.renderField(f, w, m.cursor >= 0 && m.cursor < len(m.fields) && &m.fields[m.cursor] == f)
			b.WriteString(zone.Mark(f.ZoneID, rendered))
			b.WriteString("\n")
		} else {
			// Multiple fields — column layout.
			colWidth := (w - (len(rg.fields) - 1)*2) / len(rg.fields)
			var cols []string
			for _, f := range rg.fields {
				isFocused := m.cursor >= 0 && m.cursor < len(m.fields) && &m.fields[m.cursor] == f
				rendered := m.renderField(f, colWidth, isFocused)
				cols = append(cols, zone.Mark(f.ZoneID, lipgloss.NewStyle().Width(colWidth).Render(rendered)))
			}
			b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, cols...))
			b.WriteString("\n")
		}
	}

	// Footer hint.
	b.WriteString("\n")
	if m.mode == FormModeCreate {
		b.WriteString(labelStyle.Render("Tab: next  S-Tab: prev  Ctrl+S: create  Esc: cancel"))
	} else {
		b.WriteString(labelStyle.Render("Tab: next  S-Tab: prev  Ctrl+S: save  Esc: cancel"))
	}

	return b.String()
}

// renderField renders a single field with its label and editor widget.
func (m MetadataForm) renderField(f *formField, width int, focused bool) string {
	var b strings.Builder

	labelStyle := lipgloss.NewStyle().Foreground(tuistyles.ColorMuted)
	activeLabel := lipgloss.NewStyle().Foreground(tuistyles.ColorFeature).Bold(true)

	ls := labelStyle
	if focused {
		ls = activeLabel
	}

	switch f.Kind {
	case fieldEnum:
		b.WriteString(ls.Render(f.Label+": "))
		var opts []string
		for i, opt := range f.EnumOpts {
			if i == f.EnumIdx {
				if focused {
					opts = append(opts, lipgloss.NewStyle().
						Background(tuistyles.ColorFeature).
						Foreground(lipgloss.Color("#000000")).
						Padding(0, 1).
						Render(opt))
				} else {
					opts = append(opts, lipgloss.NewStyle().
						Foreground(tuistyles.ColorBright).Bold(true).
						Render("["+opt+"]"))
				}
			} else {
				opts = append(opts, lipgloss.NewStyle().
					Foreground(tuistyles.ColorMuted).
					Render(opt))
			}
		}
		b.WriteString(strings.Join(opts, " "))

	case fieldInput:
		b.WriteString(ls.Render(f.Label + ":"))
		if f.Hint != "" && !focused {
			b.WriteString(" " + lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Italic(true).Render(f.Hint))
		}
		b.WriteString("\n")
		if focused {
			b.WriteString(f.Input.View())
			// Render autocomplete dropdown for ref fields.
			if len(f.filteredCompletions) > 0 {
				b.WriteString("\n")
				b.WriteString(renderCompletionDropdown(f.filteredCompletions, f.completionIdx))
			}
		} else {
			val := f.Input.Value()
			if val == "" {
				val = "(empty)"
			}
			b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(val))
		}

	case fieldTextArea:
		b.WriteString(ls.Render(f.Label + ":"))
		if f.Hint != "" {
			b.WriteString(" " + lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Italic(true).Render(f.Hint))
		}
		b.WriteString("\n")
		if focused {
			b.WriteString(f.TextArea.View())
			// Render autocomplete dropdown for ref list fields.
			if len(f.filteredCompletions) > 0 {
				b.WriteString("\n")
				b.WriteString(renderCompletionDropdown(f.filteredCompletions, f.completionIdx))
			}
		} else {
			val := f.TextArea.Value()
			if val == "" {
				val = "(empty)"
			}
			// Truncate display for unfocused textareas.
			lines := strings.Split(val, "\n")
			if len(lines) > 2 {
				val = strings.Join(lines[:2], "\n") + fmt.Sprintf("\n...(%d more lines)", len(lines)-2)
			}
			b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(val))
		}
	}

	return b.String()
}

// SetFieldValue programmatically sets a field's value by name.
func (m *MetadataForm) SetFieldValue(name, value string) {
	for i := range m.fields {
		if m.fields[i].Name == name {
			f := &m.fields[i]
			switch f.Kind {
			case fieldInput:
				f.Input.SetValue(value)
			case fieldTextArea:
				f.TextArea.SetValue(value)
			case fieldEnum:
				for j, opt := range f.EnumOpts {
					if opt == value {
						f.EnumIdx = j
						break
					}
				}
			}
			*f.ValuePtr = value
			return
		}
	}
}

// Mode returns the form's mode (edit or create).
func (m MetadataForm) Mode() FormMode {
	return m.mode
}

// ID prefix mapping for auto-derivation.
var typePrefixes = map[model.ArtifactType]string{
	model.TypeFeature:   "FEAT",
	model.TypeConcept:   "CON",
	model.TypeScenario:  "SCN",
	model.TypeNote:      "NOTE",
	model.TypeInvariant: "INV",
}

// deriveID generates an ID from the title: PREFIX-lowercased-hyphenated-words.
func deriveID(artType model.ArtifactType, title string) string {
	prefix := typePrefixes[artType]
	title = strings.TrimSpace(title)
	if title == "" {
		return prefix + "-"
	}

	re := regexp.MustCompile(`[^a-zA-Z0-9\s-]+`)
	slug := re.ReplaceAllString(title, "")
	slug = strings.ToLower(strings.TrimSpace(slug))

	reSpaces := regexp.MustCompile(`[\s-]+`)
	slug = reSpaces.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")

	if len(slug) > 50 {
		slug = slug[:50]
		slug = strings.TrimRight(slug, "-")
	}

	return prefix + "-" + slug
}

// ApplyFormResult applies the form values back to the artifact.
func ApplyFormResult(art *model.Artifact, result *FormResult, r *repo.Repository) bool {
	changed := false

	for field, valPtr := range result.Fields {
		if field == "id" || field == "type" {
			continue
		}
		value := *valPtr
		oldValue := art.GetString(field)
		if value != oldValue {
			setFieldOnNode(art, field, value)
			changed = true
		}
	}

	for field, valPtr := range result.Lists {
		newItems := splitLines(*valPtr)
		oldItems := art.GetStringList(field)
		if !stringSliceEqual(newItems, oldItems) {
			setListFieldOnNode(art, field, newItems)
			changed = true
		}
	}

	return changed
}

// Helper functions.

func isIdentityField(name string) bool {
	switch name {
	case "id", "title", "status", "created", "updated":
		return true
	}
	return false
}

func isMetadataField(name string) bool {
	switch name {
	case "tags", "aliases":
		return true
	}
	return false
}

func isLongField(name string) bool {
	switch name {
	case "outcome", "definition", "statement", "decision":
		return true
	}
	return false
}

func refHint(r *repo.Repository, fd schema.FieldDef) string {
	ids := refCompletions(r, fd)
	if len(ids) == 0 {
		if len(fd.AllowedTargetTypes) > 0 {
			return "(no matching artifacts)"
		}
		return ""
	}
	const maxShow = 8
	hint := "Available: " + strings.Join(ids[:min(len(ids), maxShow)], ", ")
	if len(ids) > maxShow {
		hint += "..."
	}
	return hint
}

// refCompletions returns all IDs of artifacts matching the allowed target types.
func refCompletions(r *repo.Repository, fd schema.FieldDef) []string {
	if len(fd.AllowedTargetTypes) == 0 {
		return nil
	}
	var ids []string
	for _, t := range fd.AllowedTargetTypes {
		for _, art := range r.ListByType(t) {
			ids = append(ids, art.ID)
		}
	}
	return ids
}

// renderCompletionDropdown renders the autocomplete dropdown list.
func renderCompletionDropdown(completions []string, selectedIdx int) string {
	var b strings.Builder
	maxShow := 6
	if len(completions) < maxShow {
		maxShow = len(completions)
	}
	for i := 0; i < maxShow; i++ {
		c := completions[i]
		if i == selectedIdx {
			b.WriteString(lipgloss.NewStyle().
				Background(tuistyles.ColorFeature).
				Foreground(lipgloss.Color("#000000")).
				Render(" "+c+" "))
		} else {
			b.WriteString(lipgloss.NewStyle().
				Foreground(tuistyles.ColorMuted).
				Render("  "+c))
		}
		if i < maxShow-1 {
			b.WriteString("\n")
		}
	}
	if len(completions) > maxShow {
		b.WriteString("\n" + lipgloss.NewStyle().
			Foreground(tuistyles.ColorMuted).Italic(true).
			Render(fmt.Sprintf("  ...%d more", len(completions)-maxShow)))
	}
	b.WriteString("\n" + lipgloss.NewStyle().
		Foreground(tuistyles.ColorMuted).Italic(true).
		Render("  Tab/Enter: accept  Ctrl+N/P: navigate  Esc: dismiss"))
	return b.String()
}

// getCurrentLine returns the text of the current line in the textarea.
func getCurrentLine(ta *textarea.Model) string {
	val := ta.Value()
	row := ta.Line()
	lines := strings.Split(val, "\n")
	if row >= 0 && row < len(lines) {
		return strings.TrimSpace(lines[row])
	}
	return ""
}

// replaceCurrentLine replaces the current line in the textarea with the given text.
func replaceCurrentLine(ta *textarea.Model, text string) {
	val := ta.Value()
	row := ta.Line()
	lines := strings.Split(val, "\n")
	if row >= 0 && row < len(lines) {
		lines[row] = text
		ta.SetValue(strings.Join(lines, "\n"))
	}
}

// filterCompletions returns completions matching the given input (case-insensitive substring).
// An exact match is excluded — if the input already equals a completion, that one is not shown.
func filterCompletions(completions []string, input string) []string {
	if input == "" {
		return completions
	}
	lower := strings.ToLower(input)
	var result []string
	for _, c := range completions {
		cl := strings.ToLower(c)
		if cl == lower {
			continue // exact match — already selected, don't re-offer
		}
		if strings.Contains(cl, lower) {
			result = append(result, c)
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

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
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

func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func setFieldOnNode(art *model.Artifact, field, value string) {
	parser.SetField(art, field, value)
}

func setListFieldOnNode(art *model.Artifact, field string, values []string) {
	parser.SetListField(art, field, values)
}
