package tree

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/hsaksela/intent/repo"
	tuistyles "github.com/hsaksela/intent/tui/styles"
	zone "github.com/lrstanley/bubblezone/v2"
)

// SelectArtifactMsg is sent when the user selects an artifact node.
type SelectArtifactMsg struct {
	ID string
}

// DirectorySelectedMsg is sent when the cursor lands on a directory node (#11).
type DirectorySelectedMsg struct{}

type keyMap struct {
	Up       key.Binding
	Down     key.Binding
	Left     key.Binding
	Right    key.Binding
	Enter    key.Binding
	PageUp   key.Binding
	PageDown key.Binding
}

var treeKeys = keyMap{
	Up:       key.NewBinding(key.WithKeys("up", "k")),
	Down:     key.NewBinding(key.WithKeys("down", "j")),
	Left:     key.NewBinding(key.WithKeys("left", "h")),
	Right:    key.NewBinding(key.WithKeys("right", "l")),
	Enter:    key.NewBinding(key.WithKeys("enter")),
	PageUp:   key.NewBinding(key.WithKeys("pgup")),
	PageDown: key.NewBinding(key.WithKeys("pgdown")),
}

// Model is the interactive tree browser.
type Model struct {
	root     *TreeNode
	flatView []*TreeNode
	cursor   int
	offset   int // scroll offset
	width    int
	height   int
	prefix   string // zone ID prefix for mouse support
}

// New creates a tree model from a repository.
func New(r *repo.Repository, width, height int) Model {
	root := BuildTree(r)
	flat := Flatten(root)
	return Model{
		root:     root,
		flatView: flat,
		cursor:   0,
		offset:   0,
		width:    width,
		height:   height,
		prefix:   zone.NewPrefix(),
	}
}

func (m *Model) Rebuild(r *repo.Repository) {
	m.root = BuildTree(r)
	m.flatView = Flatten(m.root)
	if m.cursor >= len(m.flatView) {
		m.cursor = max(0, len(m.flatView)-1)
	}
}

func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m Model) Selected() *TreeNode {
	if m.cursor < 0 || m.cursor >= len(m.flatView) {
		return nil
	}
	return m.flatView[m.cursor]
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			// Check which visible node was clicked.
			for i := m.offset; i < m.offset+m.height && i < len(m.flatView); i++ {
				zoneID := fmt.Sprintf("%stree-%d", m.prefix, i)
				if zone.Get(zoneID).InBounds(msg) {
					m.cursor = i
					node := m.flatView[i]
					if node.IsDir {
						node.Expanded = !node.Expanded
						m.flatView = Flatten(m.root)
						if m.cursor >= len(m.flatView) {
							m.cursor = max(0, len(m.flatView)-1)
						}
					}
					m.ensureVisible()
					return m, m.emitSelection()
				}
			}
		}
		return m, nil

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, treeKeys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
			m.ensureVisible()
			return m, m.emitSelection()
		case key.Matches(msg, treeKeys.Down):
			if m.cursor < len(m.flatView)-1 {
				m.cursor++
			}
			m.ensureVisible()
			return m, m.emitSelection()
		case key.Matches(msg, treeKeys.Left):
			// #4: After collapse, clamp cursor and emit selection update.
			node := m.Selected()
			if node != nil && node.IsDir && node.Expanded {
				node.Expanded = false
				m.flatView = Flatten(m.root)
				if m.cursor >= len(m.flatView) {
					m.cursor = max(0, len(m.flatView)-1)
				}
				m.ensureVisible()
				return m, m.emitSelection()
			}
		case key.Matches(msg, treeKeys.Right):
			node := m.Selected()
			if node != nil && node.IsDir && !node.Expanded {
				node.Expanded = true
				m.flatView = Flatten(m.root)
				m.ensureVisible()
				return m, m.emitSelection()
			}
		case key.Matches(msg, treeKeys.Enter):
			node := m.Selected()
			if node == nil {
				break
			}
			if node.IsDir {
				node.Expanded = !node.Expanded
				m.flatView = Flatten(m.root)
				// #4: Clamp cursor after toggle.
				if m.cursor >= len(m.flatView) {
					m.cursor = max(0, len(m.flatView)-1)
				}
				m.ensureVisible()
				return m, m.emitSelection()
			} else if node.ArtifactID != "" {
				return m, func() tea.Msg { return SelectArtifactMsg{ID: node.ArtifactID} }
			}
		case key.Matches(msg, treeKeys.PageUp):
			m.cursor -= m.height
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.ensureVisible()
			return m, m.emitSelection()
		case key.Matches(msg, treeKeys.PageDown):
			m.cursor += m.height
			if m.cursor >= len(m.flatView) {
				m.cursor = len(m.flatView) - 1
			}
			m.ensureVisible()
			return m, m.emitSelection()
		}
	}
	return m, nil
}

// emitSelection returns a Cmd that sends SelectArtifactMsg if the current
// node is an artifact, or DirectorySelectedMsg if it's a directory (#11).
func (m Model) emitSelection() tea.Cmd {
	node := m.Selected()
	if node == nil {
		return nil
	}
	if node.ArtifactID != "" {
		id := node.ArtifactID
		return func() tea.Msg { return SelectArtifactMsg{ID: id} }
	}
	if node.IsDir || node.Orphaned {
		return func() tea.Msg { return DirectorySelectedMsg{} }
	}
	return nil
}

func (m *Model) ensureVisible() {
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+m.height {
		m.offset = m.cursor - m.height + 1
	}
}

func (m Model) View() string {
	if len(m.flatView) == 0 {
		return "No artifacts found"
	}

	var b strings.Builder
	end := m.offset + m.height
	if end > len(m.flatView) {
		end = len(m.flatView)
	}

	for i := m.offset; i < end; i++ {
		node := m.flatView[i]
		line := m.renderNode(node, i == m.cursor)
		zoneID := fmt.Sprintf("%stree-%d", m.prefix, i)
		b.WriteString(zone.Mark(zoneID, line))
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	// Pad remaining lines.
	rendered := end - m.offset
	for j := rendered; j < m.height; j++ {
		b.WriteString("\n")
	}

	return b.String()
}

func (m Model) renderNode(node *TreeNode, selected bool) string {
	indent := strings.Repeat("  ", node.Depth)

	var prefix string
	if node.IsDir {
		if node.Expanded {
			prefix = "▾ "
		} else {
			prefix = "▸ "
		}
	} else {
		prefix = "  "
	}

	label := node.Label

	// Type badge for artifact nodes.
	badgeText := ""
	if node.ArtifactID != "" {
		badgeText = " [" + tuistyles.TypeBadge(node.Type) + "]"
	}

	visiblePrefix := indent + prefix
	labelRendered := label
	showBadge := badgeText != ""

	plainLine := visiblePrefix + labelRendered + badgeText

	// Truncate to fit width. If truncation is needed, ellipsize the label and
	// hide the trailing type badge behind the ellipsis.
	if len([]rune(plainLine)) > m.width {
		showBadge = false
		maxLabel := m.width - len([]rune(visiblePrefix)) - 1 // +1 for ellipsis
		if maxLabel < 0 {
			maxLabel = 0
		}
		labelRunes := []rune(label)
		if len(labelRunes) > maxLabel {
			labelRendered = string(labelRunes[:maxLabel]) + "…"
		} else {
			labelRendered = label + "…"
		}
		plainLine = visiblePrefix + labelRendered
		if len([]rune(plainLine)) > m.width {
			runes := []rune(plainLine)
			if m.width <= 0 {
				plainLine = ""
			} else if len(runes) > m.width {
				plainLine = string(runes[:m.width])
			}
		}
	}

	// Pad to full width.
	padLen := m.width - len([]rune(plainLine))
	pad := ""
	if padLen > 0 {
		pad = strings.Repeat(" ", padLen)
	}

	if selected {
		return lipgloss.NewStyle().
			Background(tuistyles.ColorSelection).
			Foreground(tuistyles.ColorBright).
			Render(plainLine + pad)
	}

	// #16: Orphaned files rendered dimmed.
	if node.Orphaned {
		return lipgloss.NewStyle().Foreground(tuistyles.ColorMuted).Render(plainLine + pad)
	}

	if node.ArtifactID != "" {
		color := tuistyles.TypeColor(node.Type)
		labelText := plainLine
		if showBadge {
			labelText = visiblePrefix + labelRendered
		}
		styledLabel := lipgloss.NewStyle().Foreground(tuistyles.ColorBright).Render(labelText)
		if showBadge {
			styledBadge := lipgloss.NewStyle().Foreground(color).Render(badgeText)
			return styledLabel + styledBadge + pad
		}
		return styledLabel + pad
	}

	return plainLine + pad
}
