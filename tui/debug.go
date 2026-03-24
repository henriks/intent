package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hsaksela/intent/repo"
	zone "github.com/lrstanley/bubblezone/v2"
)

// DebugOptions controls synthetic TUI rendering for debugging.
type DebugOptions struct {
	Width         int
	Height        int
	Keys          []string
	KeepANSI      bool
	AnnotateLines bool
	CmdTimeout    time.Duration
	MaxCmdDepth   int
}

// RenderDebugSnapshot renders the outermost TUI app into a synthetic terminal buffer.
func RenderDebugSnapshot(r *repo.Repository, opts DebugOptions) (string, error) {
	if opts.Width <= 0 {
		opts.Width = 80
	}
	if opts.Height <= 0 {
		opts.Height = 24
	}
	if opts.CmdTimeout <= 0 {
		opts.CmdTimeout = 10 * time.Millisecond
	}
	if opts.MaxCmdDepth <= 0 {
		opts.MaxCmdDepth = 16
	}

	zone.NewGlobal()

	driver := debugDriver{
		model:       NewApp(r),
		cmdTimeout:  opts.CmdTimeout,
		maxCmdDepth: opts.MaxCmdDepth,
	}

	if err := driver.dispatch(tea.WindowSizeMsg{Width: opts.Width, Height: opts.Height}); err != nil {
		return "", err
	}
	for _, key := range opts.Keys {
		msg, err := parseDebugKey(key)
		if err != nil {
			return "", err
		}
		if err := driver.dispatch(msg); err != nil {
			return "", err
		}
	}

	view := driver.model.View().Content
	if !opts.KeepANSI {
		view = ansi.Strip(view)
	}
	if opts.AnnotateLines {
		view = annotateDebugLines(view)
	}
	return view, nil
}

type debugDriver struct {
	model       tea.Model
	cmdTimeout  time.Duration
	maxCmdDepth int
}

func (d *debugDriver) dispatch(msg tea.Msg) error {
	next, cmd := d.model.Update(msg)
	d.model = next
	return d.runCmd(cmd, 0)
}

func (d *debugDriver) runCmd(cmd tea.Cmd, depth int) error {
	if cmd == nil || depth >= d.maxCmdDepth {
		return nil
	}

	resultCh := make(chan tea.Msg, 1)
	go func() {
		resultCh <- cmd()
	}()

	select {
	case msg := <-resultCh:
		if msg == nil {
			return nil
		}
		next, nextCmd := d.model.Update(msg)
		d.model = next
		return d.runCmd(nextCmd, depth+1)
	case <-time.After(d.cmdTimeout):
		return nil
	}
}

func parseDebugKey(s string) (tea.Msg, error) {
	switch s {
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}, nil
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}, nil
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}, nil
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}, nil
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}, nil
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}, nil
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, nil
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}, nil
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp}, nil
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}, nil
	}

	runes := []rune(s)
	if len(runes) == 1 {
		return tea.KeyPressMsg{Code: runes[0], Text: s}, nil
	}
	return nil, fmt.Errorf("unsupported debug key %q", s)
}

func annotateDebugLines(s string) string {
	lines := strings.Split(s, "\n")
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%02d|%s| (%d)", i+1, line, ansi.StringWidth(line))
	}
	return b.String()
}
