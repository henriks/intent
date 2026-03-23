package cmd

import (
	"fmt"

	"github.com/hsaksela/intent/parser"
	"github.com/spf13/cobra"
)

var renameIDCmd = &cobra.Command{
	Use:   "rename-id <old-id> <new-id>",
	Short: "Rename an artifact ID across the repository",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		oldID, newID := args[0], args[1]
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		if r.GetByID(oldID) == nil {
			exitError(ExitInvalidInput, "artifact %q not found", oldID)
		}
		if r.GetByID(newID) != nil {
			exitError(ExitInvalidInput, "artifact %q already exists", newID)
		}

		if dryRun {
			// Show what would be affected.
			backlinks := r.BacklinksTo(oldID)
			affected := []string{oldID}
			for _, ref := range backlinks {
				affected = append(affected, ref.SourceID)
			}
			if flagJSON {
				printJSON(envelope("rename-id", map[string]any{
					"old_id":   oldID,
					"new_id":   newID,
					"affected": affected,
					"dry_run":  true,
				}))
			} else {
				fmt.Printf("Would rename %s → %s (affecting %d artifacts)\n", oldID, newID, len(affected))
			}
			return
		}

		changedFiles, err := r.RenameID(oldID, newID)
		if err != nil {
			exitError(ExitMutationError, "%v", err)
		}

		audit := recordMutationAudit(cmd, r, "rename-id", []string{oldID, newID}, changedFiles, map[string]any{
			"old_id": oldID,
			"new_id": newID,
		})
		if flagJSON {
			printJSON(envelope("rename-id", map[string]any{
				"old_id":        oldID,
				"new_id":        newID,
				"changed_files": changedFiles,
				"atomic":        true,
				"audit":         audit,
			}))
		} else {
			fmt.Printf("Renamed %s → %s (%d files changed)\n", oldID, newID, len(changedFiles))
		}
	},
}

var supersedeCmd = &cobra.Command{
	Use:   "supersede <old-id> <new-id>",
	Short: "Mark an artifact as superseded by another",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		oldID, newID := args[0], args[1]

		oldArt := r.GetByID(oldID)
		if oldArt == nil {
			exitError(ExitInvalidInput, "artifact %q not found", oldID)
		}
		newArt := r.GetByID(newID)
		if newArt == nil {
			exitError(ExitInvalidInput, "artifact %q not found", newID)
		}

		parser.SetField(oldArt, "status", "superseded")
		if err := r.WriteArtifact(oldArt); err != nil {
			exitError(ExitMutationError, "writing old artifact: %v", err)
		}

		parser.SetField(newArt, "supersedes", oldID)
		if err := r.WriteArtifact(newArt); err != nil {
			exitError(ExitMutationError, "writing new artifact: %v", err)
		}

		audit := recordMutationAudit(cmd, r, "supersede", []string{oldID, newID}, []string{oldArt.FilePath, newArt.FilePath}, map[string]any{
			"old_id": oldID,
			"new_id": newID,
		})
		if flagJSON {
			printJSON(envelope("supersede", map[string]any{
				"old_id": oldID,
				"new_id": newID,
				"audit":  audit,
			}))
		} else {
			fmt.Printf("Marked %s as superseded by %s\n", oldID, newID)
		}
	},
}

func init() {
	renameIDCmd.Flags().Bool("dry-run", false, "show what would change without writing")
	attachMutationAuditFlags(renameIDCmd)
	attachMutationAuditFlags(supersedeCmd)
	rootCmd.AddCommand(renameIDCmd)
	rootCmd.AddCommand(supersedeCmd)
}
