package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var impactCmd = &cobra.Command{
	Use:   "impact <id>",
	Short: "Show the neighborhood graph around an artifact",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id := args[0]

		art := r.GetByID(id)
		if art == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		depth, _ := cmd.Flags().GetInt("depth")
		neighbors := r.Neighborhood(id, depth)

		if flagJSON {
			items := make([]map[string]any, 0, len(neighbors))
			for _, n := range neighbors {
				items = append(items, map[string]any{
					"id":     n.ID,
					"type":   n.Type,
					"title":  n.Title,
					"status": n.Status,
				})
			}
			printJSON(envelope("impact", map[string]any{
				"root_id":   id,
				"depth":     depth,
				"artifacts": items,
			}))
			return
		}

		fmt.Printf("Impact neighborhood of %s (depth %d):\n", id, depth)
		for _, n := range neighbors {
			marker := " "
			if n.ID == id {
				marker = "*"
			}
			fmt.Printf("  %s %-30s %-12s %s\n", marker, n.ID, n.Type, n.Title)
		}
	},
}

func init() {
	impactCmd.Flags().Int("depth", 1, "neighborhood depth")
	rootCmd.AddCommand(impactCmd)
}
