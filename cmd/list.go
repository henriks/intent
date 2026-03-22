package cmd

import (
	"fmt"

	"github.com/hsaksela/intent/model"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List artifacts",
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()

		filterType, _ := cmd.Flags().GetString("type")
		filterStatus, _ := cmd.Flags().GetString("status")

		var artifacts []*model.Artifact
		if filterType != "" {
			artifacts = r.ListByType(model.ArtifactType(filterType))
		} else {
			artifacts = r.Index.AllArtifacts()
		}

		if filterStatus != "" {
			var filtered []*model.Artifact
			for _, a := range artifacts {
				if string(a.Status) == filterStatus {
					filtered = append(filtered, a)
				}
			}
			artifacts = filtered
		}

		if flagJSON {
			items := make([]map[string]any, 0, len(artifacts))
			for _, a := range artifacts {
				items = append(items, map[string]any{
					"id":     a.ID,
					"type":   a.Type,
					"title":  a.Title,
					"status": a.Status,
				})
			}
			printJSON(envelope("list", map[string]any{"artifacts": items}))
			return
		}

		for _, a := range artifacts {
			fmt.Printf("%-30s %-12s %-12s %s\n", a.ID, a.Type, a.Status, a.Title)
		}
	},
}

func init() {
	listCmd.Flags().String("type", "", "filter by artifact type")
	listCmd.Flags().String("status", "", "filter by status")
	rootCmd.AddCommand(listCmd)
}
