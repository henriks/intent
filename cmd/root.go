package cmd

import (
	"fmt"
	"os"

	"github.com/hsaksela/intent/repo"
	"github.com/spf13/cobra"
)

var (
	flagJSON bool
	flagRoot string
)

var rootCmd = &cobra.Command{
	Use:   "intent",
	Short: "Intent artifact management tool",
	Long:  "A tool for managing structured intent artifacts (features, concepts, scenarios, notes, invariants).",
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "output in JSON format")
	rootCmd.PersistentFlags().StringVar(&flagRoot, "root", "", "path to intent/ directory (auto-detected if omitted)")
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(ExitInternalError)
	}
}

// openRepo resolves and opens the intent repository.
func openRepo() *repo.Repository {
	root := flagRoot
	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			exitError(ExitInternalError, "cannot determine working directory: %v", err)
		}
		root, err = repo.FindRoot(cwd)
		if err != nil {
			exitError(ExitRepoStateError, "%v", err)
		}
	}

	r, err := repo.Open(root)
	if err != nil {
		exitError(ExitRepoStateError, "opening repository: %v", err)
	}

	if len(r.ScanFindings) > 0 && !flagJSON {
		for _, f := range r.ScanFindings {
			fmt.Fprintf(os.Stderr, "warning: %s: %s\n", f.Path, f.Message)
		}
	}

	return r
}
