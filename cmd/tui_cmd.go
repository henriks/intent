package cmd

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/hsaksela/intent/repo"
	"github.com/hsaksela/intent/tui"
	zone "github.com/lrstanley/bubblezone/v2"
	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch interactive TUI",
	Run: func(cmd *cobra.Command, args []string) {
		zone.NewGlobal()
		r := openOrInitRepo()
		app := tui.NewApp(r)

		p := tea.NewProgram(app)
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(ExitInternalError)
		}
	},
}

// openOrInitRepo opens the repo, creating the intent/ directory if needed.
func openOrInitRepo() *repo.Repository {
	root := flagRoot
	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			exitError(ExitInternalError, "cannot determine working directory: %v", err)
		}
		root, err = repo.EnsureRoot(cwd)
		if err != nil {
			exitError(ExitRepoStateError, "%v", err)
		}
	}

	r, err := repo.Open(root)
	if err != nil {
		exitError(ExitRepoStateError, "opening repository: %v", err)
	}
	return r
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
