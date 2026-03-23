package detail

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	tuistyles "github.com/hsaksela/intent/tui/styles"
)

type refCandidate struct {
	ID    string
	Title string
}

// RefListEditor is a structured editor for list-valued reference fields.
// It keeps selected IDs separate from the query and candidate list so
// navigation remains stable as the query changes.
type RefListEditor struct {
	items               []string
	input               textinput.Model
	allCandidates       []refCandidate
	filteredCandidates  []refCandidate
	selectedCandidateID string
	titlesByID          map[string]string
	readOnly            bool
	width               int
}

func NewRefListEditor(items []string, candidates []refCandidate, width int, readOnly bool) RefListEditor {
	input := textinput.New()
	input.SetWidth(max(12, width-6))
	input.Prompt = "> "

	editor := RefListEditor{
		items:         uniqueStrings(items),
		input:         input,
		allCandidates: candidates,
		titlesByID:    make(map[string]string, len(candidates)),
		readOnly:      readOnly,
		width:         width,
	}
	for _, candidate := range candidates {
		editor.titlesByID[candidate.ID] = candidate.Title
	}
	editor.refresh()
	return editor
}

func (e *RefListEditor) SetWidth(width int) {
	e.width = width
	e.input.SetWidth(max(12, width-6))
}

func (e *RefListEditor) Focus() tea.Cmd {
	if e.readOnly {
		return nil
	}
	return e.input.Focus()
}

func (e *RefListEditor) Blur() {
	if e.readOnly {
		return
	}
	e.input.Blur()
}

func (e RefListEditor) Items() []string {
	items := make([]string, len(e.items))
	copy(items, e.items)
	return items
}

func (e *RefListEditor) SetItems(items []string) {
	e.items = uniqueStrings(items)
	e.refresh()
}

func (e RefListEditor) View(focused bool) string {
	var b strings.Builder

	if len(e.items) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render("(none)"))
	} else {
		for i, id := range e.items {
			line := "  • " + id
			if title := e.titlesByID[id]; title != "" {
				line += " — " + title
			}
			b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(line))
			if i < len(e.items)-1 {
				b.WriteString("\n")
			}
		}
	}

	if !focused || e.readOnly {
		return b.String()
	}

	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render("Add reference:"))
	b.WriteString("\n")
	b.WriteString(e.input.View())

	if len(e.filteredCandidates) > 0 {
		b.WriteString("\n")
		b.WriteString(renderRefCandidates(e.filteredCandidates, e.selectedCandidateID))
	} else if strings.TrimSpace(e.input.Value()) != "" {
		b.WriteString("\n")
		b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Italic(true).Render("  No matching artifacts"))
	}

	if len(e.items) > 0 {
		b.WriteString("\n")
		b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Italic(true).Render("  Enter: add  Up/Down: select  Backspace on empty query: remove last"))
	}

	return b.String()
}

func (e RefListEditor) Update(msg tea.Msg) (RefListEditor, tea.Cmd) {
	if e.readOnly {
		return e, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if e.addSelectedCandidate() {
				return e, nil
			}
			return e, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "ctrl+p"))):
			e.moveSelection(-1)
			return e, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "ctrl+n"))):
			e.moveSelection(1)
			return e, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("backspace"))):
			if e.input.Value() == "" && len(e.items) > 0 {
				e.items = e.items[:len(e.items)-1]
				e.refresh()
				return e, nil
			}
		}
	}

	var cmd tea.Cmd
	e.input, cmd = e.input.Update(msg)
	e.refresh()
	return e, cmd
}

func (e *RefListEditor) moveSelection(delta int) {
	if len(e.filteredCandidates) == 0 {
		e.selectedCandidateID = ""
		return
	}

	idx := 0
	for i, candidate := range e.filteredCandidates {
		if candidate.ID == e.selectedCandidateID {
			idx = i
			break
		}
	}

	idx = (idx + delta + len(e.filteredCandidates)) % len(e.filteredCandidates)
	e.selectedCandidateID = e.filteredCandidates[idx].ID
}

func (e *RefListEditor) addSelectedCandidate() bool {
	if len(e.filteredCandidates) == 0 {
		return false
	}

	selectedID := e.selectedCandidateID
	if selectedID == "" {
		selectedID = e.filteredCandidates[0].ID
	}

	for _, item := range e.items {
		if item == selectedID {
			e.input.SetValue("")
			e.refresh()
			return true
		}
	}

	e.items = append(e.items, selectedID)
	e.input.SetValue("")
	e.refresh()
	return true
}

func (e *RefListEditor) refresh() {
	e.filteredCandidates = filterRefCandidates(e.allCandidates, e.input.Value(), e.items)
	if len(e.filteredCandidates) == 0 {
		e.selectedCandidateID = ""
		return
	}
	for _, candidate := range e.filteredCandidates {
		if candidate.ID == e.selectedCandidateID {
			return
		}
	}
	e.selectedCandidateID = e.filteredCandidates[0].ID
}

func renderRefCandidates(candidates []refCandidate, selectedID string) string {
	var b strings.Builder

	maxShow := min(6, len(candidates))
	for i := 0; i < maxShow; i++ {
		candidate := candidates[i]
		line := "  " + candidate.ID
		if candidate.Title != "" {
			line += " — " + candidate.Title
		}

		if candidate.ID == selectedID {
			b.WriteString(lipgloss.NewStyle().
				Background(tuistyles.ColorFeature).
				Foreground(lipgloss.Color("#000000")).
				Render(" " + line + " "))
		} else {
			b.WriteString(lipgloss.NewStyle().
				Foreground(tuistyles.ColorMuted).
				Render(line))
		}

		if i < maxShow-1 {
			b.WriteString("\n")
		}
	}

	if len(candidates) > maxShow {
		b.WriteString("\n")
		b.WriteString(lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Italic(true).
			Render("  ..." + itoa(len(candidates)-maxShow) + " more"))
	}

	return b.String()
}

func filterRefCandidates(candidates []refCandidate, query string, selected []string) []refCandidate {
	selectedSet := make(map[string]bool, len(selected))
	for _, id := range selected {
		selectedSet[id] = true
	}

	query = strings.ToLower(strings.TrimSpace(query))
	filtered := make([]refCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if selectedSet[candidate.ID] {
			continue
		}
		if query == "" {
			filtered = append(filtered, candidate)
			continue
		}

		if strings.Contains(strings.ToLower(candidate.ID), query) ||
			strings.Contains(strings.ToLower(candidate.Title), query) {
			filtered = append(filtered, candidate)
		}
	}

	return filtered
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func itoa(v int) string {
	return strconv.Itoa(v)
}
