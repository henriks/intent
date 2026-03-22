package tui

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Quit     key.Binding
	Tab      key.Binding
	ShiftTab key.Binding
	Search   key.Binding
	Validate key.Binding
	Refs     key.Binding
	Impact   key.Binding
	Reload   key.Binding
	New      key.Binding
	Help     key.Binding
}

var Keys = KeyMap{
	Quit:     key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	Tab:      key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next pane")),
	ShiftTab: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("S-tab", "prev pane")),
	Search:   key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
	Validate: key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "validate")),
	Refs:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refs")),
	Impact:   key.NewBinding(key.WithKeys("i"), key.WithHelp("i", "impact")),
	Reload:   key.NewBinding(key.WithKeys("ctrl+r"), key.WithHelp("C-r", "reload")),
	New:      key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new")),
	Help:     key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
}
