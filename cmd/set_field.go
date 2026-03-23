package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/parser"
	"github.com/hsaksela/intent/repo"
	"github.com/hsaksela/intent/schema"
	"github.com/hsaksela/intent/validate"
	"github.com/spf13/cobra"
)

var setFieldCmd = &cobra.Command{
	Use:   "set-field <id> <field> <value>",
	Short: "Set a scalar field on an artifact",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id, field, value := args[0], args[1], args[2]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		runValidate, _ := cmd.Flags().GetBool("validate")

		art := r.GetByID(id)
		if art == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		fd, ok := schema.FieldByName(art.Type, field)
		if !ok {
			exitError(ExitInvalidInput, "unknown field %q for type %s", field, art.Type)
		}
		if fd.Type != schema.Scalar && fd.Type != schema.Enum && fd.Type != schema.IDRef {
			exitError(ExitInvalidInput, "field %q is a list field; use add-item/remove-item", field)
		}

		if dryRun {
			relPath, _ := filepath.Rel(r.Root, art.FilePath)
			if flagJSON {
				printJSON(envelope("set-field", map[string]any{
					"id":      id,
					"field":   field,
					"value":   value,
					"path":    relPath,
					"dry_run": true,
				}))
			} else {
				fmt.Printf("Would set %s.%s = %q\n", id, field, value)
			}
			return
		}

		parser.SetField(art, field, value)
		if err := r.WriteArtifact(art); err != nil {
			exitError(ExitMutationError, "writing artifact: %v", err)
		}

		relPath, _ := filepath.Rel(r.Root, art.FilePath)
		audit := recordMutationAudit(cmd, r, "set-field", []string{id}, []string{art.FilePath}, map[string]any{
			"field": field,
			"value": value,
			"path":  relPath,
		})
		if flagJSON {
			result := map[string]any{
				"id":    id,
				"field": field,
				"value": value,
				"path":  relPath,
				"audit": audit,
			}
			if runValidate {
				r.Reload()
				result["validation"] = runValidation(r, id)
			}
			printJSON(envelope("set-field", result))
		} else {
			fmt.Printf("Set %s.%s = %q\n", id, field, value)
		}
	},
}

var addItemCmd = &cobra.Command{
	Use:   "add-item <id> <field> <value>",
	Short: "Add an item to a list field",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id, field, value := args[0], args[1], args[2]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		runValidate, _ := cmd.Flags().GetBool("validate")

		art := r.GetByID(id)
		if art == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		fd, ok := schema.FieldByName(art.Type, field)
		if !ok {
			exitError(ExitInvalidInput, "unknown field %q for type %s", field, art.Type)
		}
		if fd.Type != schema.StringList && fd.Type != schema.IDRefList {
			exitError(ExitInvalidInput, "field %q is not a list field", field)
		}

		if dryRun {
			if flagJSON {
				printJSON(envelope("add-item", map[string]any{"id": id, "field": field, "value": value, "dry_run": true}))
			} else {
				fmt.Printf("Would add %q to %s.%s\n", value, id, field)
			}
			return
		}

		parser.AddItem(art, field, value)
		if err := r.WriteArtifact(art); err != nil {
			exitError(ExitMutationError, "writing artifact: %v", err)
		}

		audit := recordMutationAudit(cmd, r, "add-item", []string{id}, []string{art.FilePath}, map[string]any{
			"field": field,
			"value": value,
		})
		if flagJSON {
			result := map[string]any{"id": id, "field": field, "value": value, "audit": audit}
			if runValidate {
				r.Reload()
				result["validation"] = runValidation(r, id)
			}
			printJSON(envelope("add-item", result))
		} else {
			fmt.Printf("Added %q to %s.%s\n", value, id, field)
		}
	},
}

var removeItemCmd = &cobra.Command{
	Use:   "remove-item <id> <field> <value>",
	Short: "Remove an item from a list field",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id, field, value := args[0], args[1], args[2]

		art := r.GetByID(id)
		if art == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		parser.RemoveItem(art, field, value)
		if err := r.WriteArtifact(art); err != nil {
			exitError(ExitMutationError, "writing artifact: %v", err)
		}

		audit := recordMutationAudit(cmd, r, "remove-item", []string{id}, []string{art.FilePath}, map[string]any{
			"field": field,
			"value": value,
		})
		if flagJSON {
			printJSON(envelope("remove-item", map[string]any{"id": id, "field": field, "value": value, "audit": audit}))
		} else {
			fmt.Printf("Removed %q from %s.%s\n", value, id, field)
		}
	},
}

var setBodyCmd = &cobra.Command{
	Use:   "set-body <id>",
	Short: "Set the markdown body of an artifact",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id := args[0]
		fromFile, _ := cmd.Flags().GetString("from-file")

		art := r.GetByID(id)
		if art == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		if fromFile == "" {
			exitError(ExitInvalidInput, "--from-file is required")
		}

		data, err := readFileContent(fromFile)
		if err != nil {
			exitError(ExitInvalidInput, "reading body file: %v", err)
		}

		art.Body = string(data)
		if err := r.WriteArtifact(art); err != nil {
			exitError(ExitMutationError, "writing artifact: %v", err)
		}

		audit := recordMutationAudit(cmd, r, "set-body", []string{id}, []string{art.FilePath}, map[string]any{
			"from_file": fromFile,
		})
		if flagJSON {
			printJSON(envelope("set-body", map[string]any{"id": id, "audit": audit}))
		} else {
			fmt.Printf("Updated body for %s\n", id)
		}
	},
}

func init() {
	setFieldCmd.Flags().Bool("dry-run", false, "show what would change without writing")
	setFieldCmd.Flags().Bool("validate", false, "run validation after mutation")
	addItemCmd.Flags().Bool("dry-run", false, "show what would change without writing")
	addItemCmd.Flags().Bool("validate", false, "run validation after mutation")
	setBodyCmd.Flags().String("from-file", "", "file to read body from")
	attachMutationAuditFlags(setFieldCmd)
	attachMutationAuditFlags(addItemCmd)
	attachMutationAuditFlags(removeItemCmd)
	attachMutationAuditFlags(setBodyCmd)

	rootCmd.AddCommand(setFieldCmd)
	rootCmd.AddCommand(addItemCmd)
	rootCmd.AddCommand(removeItemCmd)
	rootCmd.AddCommand(setBodyCmd)
}

func readFileContent(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func runValidation(r *repo.Repository, id string) map[string]any {
	findings := validate.Validate(r, validate.ArtifactNeighborhood(id))
	var errorCount, warningCount int
	findingList := make([]map[string]any, 0, len(findings))
	for _, f := range findings {
		if f.Severity == model.SeverityError {
			errorCount++
		} else if f.Severity == model.SeverityWarning {
			warningCount++
		}
		findingList = append(findingList, map[string]any{
			"severity":    f.Severity,
			"code":        f.Code,
			"artifact_id": f.ArtifactID,
			"field":       f.Field,
			"message":     f.Message,
		})
	}
	return map[string]any{
		"error_count":   errorCount,
		"warning_count": warningCount,
		"findings":      findingList,
	}
}
