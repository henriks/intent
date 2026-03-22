package cmd

import (
	"fmt"
	"os"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/validate"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate [id]",
	Short: "Validate the repository or a single artifact",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()

		var scope validate.Scope
		if len(args) > 0 {
			id := args[0]
			if r.GetByID(id) == nil {
				exitError(ExitInvalidInput, "artifact %q not found", id)
			}
			scope = validate.ArtifactNeighborhood(id)
		} else {
			scope = validate.FullRepo()
		}

		findings := validate.Validate(r, scope)

		var errorCount, warningCount int
		for _, f := range findings {
			switch f.Severity {
			case model.SeverityError:
				errorCount++
			case model.SeverityWarning:
				warningCount++
			}
		}

		if flagJSON {
			findingList := make([]map[string]any, 0, len(findings))
			for _, f := range findings {
				findingList = append(findingList, map[string]any{
					"severity":    f.Severity,
					"code":        f.Code,
					"artifact_id": f.ArtifactID,
					"path":        f.Path,
					"field":       f.Field,
					"message":     f.Message,
				})
			}

			scopeData := map[string]any{"mode": scope.Mode}
			if scope.RootID != "" {
				scopeData["root_id"] = scope.RootID
			}

			env := Envelope{
				OK:       errorCount == 0,
				Command:  "validate",
				Version:  "v1",
				Data: map[string]any{
					"scope":         scopeData,
					"error_count":   errorCount,
					"warning_count": warningCount,
					"findings":      findingList,
				},
				Warnings: []string{},
				Errors:   []string{},
			}
			printJSON(env)

			if errorCount > 0 {
				os.Exit(ExitValidationError)
			}
			return
		}

		// Human-readable output.
		for _, f := range findings {
			prefix := "  "
			switch f.Severity {
			case model.SeverityError:
				prefix = "ERROR"
			case model.SeverityWarning:
				prefix = "WARN "
			case model.SeverityInfo:
				prefix = "INFO "
			}
			loc := f.ArtifactID
			if f.Field != "" {
				loc += "." + f.Field
			}
			fmt.Printf("  %s  %-40s  %s\n", prefix, loc, f.Message)
		}

		fmt.Printf("\n%d errors, %d warnings\n", errorCount, warningCount)

		if errorCount > 0 {
			os.Exit(ExitValidationError)
		}
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
