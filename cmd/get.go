package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an artifact by ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id := args[0]
		art := r.GetByID(id)
		if art == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		if flagJSON {
			relPath, _ := filepath.Rel(r.Root, art.FilePath)
			printJSON(envelope("get", map[string]any{
				"artifact": map[string]any{
					"id":       art.ID,
					"type":     art.Type,
					"path":     relPath,
					"metadata": art.Metadata,
					"body":     art.Body,
				},
			}))
			return
		}

		fmt.Printf("ID:     %s\n", art.ID)
		fmt.Printf("Type:   %s\n", art.Type)
		fmt.Printf("Title:  %s\n", art.Title)
		fmt.Printf("Status: %s\n", art.Status)
		fmt.Printf("Path:   %s\n", art.FilePath)
		if art.Body != "" {
			fmt.Printf("\n%s", art.Body)
		}
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
