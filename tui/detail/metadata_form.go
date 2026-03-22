package detail

import (
	"fmt"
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
	Hint      string   // description text (e.g. ref hints)
	Category  string   // "identity", "content", "refs", "metadata"
	LayoutRow int      // fields with the same LayoutRow render side-by-side

	// Editing state (only one is active based on Kind).
	Input    textinput.Model
	TextArea textarea.Model
	EnumOpts []string
	EnumIdx  int

	// Value pointers that we read results from.
	ValuePtr *string
	IsList   bool
	ZoneID   string
}

// MetadataForm is a custom form model with column layout and mouse support.
type MetadataForm struct {
	fields []formField
	cursor int
	width  int
	height int
	prefix string // zone ID prefix
	offset int    // scroll offset for viewport
}

// BuildMetadataForm constructs a MetadataForm for editing an artifact's metadata.
func BuildMetadataForm(art *model.Artifact, r *repo.Repository, width, height int) MetadataForm {
	prefix := zone.NewPrefix()
	schemaFields := schema.ForType(art.Type)

	var fields []formField
	rowCounter := 0

	for _, fd := range schemaFields {
		if fd.Name == "id" || fd.Name == "type" {
			continue
		}

		f := formField{
			Name:   fd.Name,
			Label:  fd.Name,
			ZoneID: prefix + fd.Name,
		}

		// Categorize and set layout row.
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

		fields = append(fields, f)
		rowCounter++
	}

	// Assign layout rows for column grouping.
	assignLayoutRows(fields)

	m := MetadataForm{
		fields: fields,
		width:  width,
		height: height,
		prefix: prefix,
	}

	// Focus the first field.
	if len(m.fields) > 0 {
		m.focusField(0)
	}

	return m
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
	case "tags", "owners", "aliases":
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
	}

	m.cursor = idx
	if idx >= 0 && idx < len(m.fields) {
		f := &m.fields[idx]
		switch f.Kind {
		case fieldInput:
			f.Input.Focus()
		case fieldTextArea:
			f.TextArea.Focus()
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
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("tab"))):
			next := m.cursor + 1
			if next >= len(m.fields) {
				// Submit on tab past last field.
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
		}

		// For enum fields, handle left/right/enter to cycle options.
		if m.cursor >= 0 && m.cursor < len(m.fields) {
			f := &m.fields[m.cursor]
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
				// Don't forward other keys to enum fields.
				return m, nil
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
		case fieldTextArea:
			f.TextArea, cmd = f.TextArea.Update(msg)
		}
		return m, cmd
	}

	return m, nil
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
	b.WriteString(labelStyle.Render("Tab: next  S-Tab: prev  Ctrl+S: save  Esc: cancel"))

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
		if f.Hint != "" {
			b.WriteString(" " + lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Italic(true).Render(f.Hint))
		}
		b.WriteString("\n")
		if focused {
			b.WriteString(f.Input.View())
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
	case "title", "status", "created", "updated":
		return true
	}
	return false
}

func isMetadataField(name string) bool {
	switch name {
	case "tags", "owners", "aliases":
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
	if len(fd.AllowedTargetTypes) == 0 {
		return ""
	}
	var ids []string
	for _, t := range fd.AllowedTargetTypes {
		for _, art := range r.ListByType(t) {
			ids = append(ids, art.ID)
		}
	}
	if len(ids) == 0 {
		return "(no matching artifacts)"
	}
	const maxShow = 8
	hint := "Available: " + strings.Join(ids[:min(len(ids), maxShow)], ", ")
	if len(ids) > maxShow {
		hint += "..."
	}
	return hint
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
