package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search artifacts by ID or title",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		results := r.Search(args[0])

		if flagJSON {
			items := make([]map[string]any, 0, len(results))
			for _, a := range results {
				items = append(items, map[string]any{
					"id":     a.ID,
					"type":   a.Type,
					"title":  a.Title,
					"status": a.Status,
				})
			}
			printJSON(envelope("search", map[string]any{"artifacts": items}))
			return
		}

		for _, a := range results {
			fmt.Printf("%-30s %-12s %s\n", a.ID, a.Type, a.Title)
		}
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
