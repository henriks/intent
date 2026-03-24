package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
)

var rewriteCmd = &cobra.Command{
	Use:   "rewrite",
	Short: "Rewrite all parsed intent artifacts using the current serializer",
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		candidates, err := r.RewriteCandidates()
		if err != nil {
			exitError(ExitMutationError, "computing rewrite candidates: %v", err)
		}

		relPaths := make([]string, 0, len(candidates))
		for _, path := range candidates {
			rel, relErr := filepath.Rel(r.Root, path)
			if relErr != nil {
				relPaths = append(relPaths, path)
			} else {
				relPaths = append(relPaths, rel)
			}
		}

		if dryRun {
			if flagJSON {
				printJSON(envelope("rewrite", map[string]any{
					"dry_run":       true,
					"changed_count": len(relPaths),
					"changed_files": relPaths,
				}))
			} else {
				fmt.Printf("Would rewrite %d artifacts\n", len(relPaths))
				for _, path := range relPaths {
					fmt.Printf("  %s\n", path)
				}
			}
			return
		}

		changedFiles, err := r.RewriteAll()
		if err != nil {
			exitError(ExitMutationError, "rewriting artifacts: %v", err)
		}

		changedRelPaths := make([]string, 0, len(changedFiles))
		for _, path := range changedFiles {
			rel, relErr := filepath.Rel(r.Root, path)
			if relErr != nil {
				changedRelPaths = append(changedRelPaths, path)
			} else {
				changedRelPaths = append(changedRelPaths, rel)
			}
		}

		audit := recordMutationAudit(cmd, r, "rewrite", r.ArtifactIDsForPaths(changedFiles), changedFiles, map[string]any{
			"changed_count": len(changedRelPaths),
		})

		if flagJSON {
			printJSON(envelope("rewrite", map[string]any{
				"changed_count": len(changedRelPaths),
				"changed_files": changedRelPaths,
				"audit":         audit,
			}))
			return
		}

		fmt.Printf("Rewrote %d artifacts\n", len(changedRelPaths))
		for _, path := range changedRelPaths {
			fmt.Printf("  %s\n", path)
		}
	},
}

func init() {
	rewriteCmd.Flags().Bool("dry-run", false, "show which artifacts would be rewritten")
	attachMutationAuditFlags(rewriteCmd)
	rootCmd.AddCommand(rewriteCmd)
}
