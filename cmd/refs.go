package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var refsCmd = &cobra.Command{
	Use:   "refs <id>",
	Short: "Show forward references from an artifact",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id := args[0]

		if r.GetByID(id) == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		refs := r.RefsFrom(id)

		if flagJSON {
			edges := make([]map[string]any, 0, len(refs))
			for _, ref := range refs {
				edge := map[string]any{
					"target_id": ref.TargetID,
					"field":     ref.Field,
				}
				if target := r.GetByID(ref.TargetID); target != nil {
					edge["target_type"] = target.Type
					edge["target_title"] = target.Title
				}
				edges = append(edges, edge)
			}
			printJSON(envelope("refs", map[string]any{"source_id": id, "refs": edges}))
			return
		}

		for _, ref := range refs {
			target := r.GetByID(ref.TargetID)
			if target != nil {
				fmt.Printf("  %s → %s (%s) %q\n", ref.Field, ref.TargetID, target.Type, target.Title)
			} else {
				fmt.Printf("  %s → %s (missing)\n", ref.Field, ref.TargetID)
			}
		}
	},
}

var backlinksCmd = &cobra.Command{
	Use:   "backlinks <id>",
	Short: "Show incoming references to an artifact",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id := args[0]

		if r.GetByID(id) == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		backlinks := r.BacklinksTo(id)

		if flagJSON {
			edges := make([]map[string]any, 0, len(backlinks))
			for _, ref := range backlinks {
				edge := map[string]any{
					"source_id": ref.SourceID,
					"field":     ref.Field,
				}
				if source := r.GetByID(ref.SourceID); source != nil {
					edge["source_type"] = source.Type
					edge["source_title"] = source.Title
				}
				edges = append(edges, edge)
			}
			printJSON(envelope("backlinks", map[string]any{"target_id": id, "backlinks": edges}))
			return
		}

		for _, ref := range backlinks {
			source := r.GetByID(ref.SourceID)
			if source != nil {
				fmt.Printf("  %s ← %s (%s) %q via %s\n", id, ref.SourceID, source.Type, source.Title, ref.Field)
			} else {
				fmt.Printf("  %s ← %s (missing) via %s\n", id, ref.SourceID, ref.Field)
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(refsCmd)
	rootCmd.AddCommand(backlinksCmd)
}
