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
		includeTrace, _ := cmd.Flags().GetBool("trace")

		var scope validate.Scope
		if len(args) > 0 {
			id := args[0]
			if r.GetByID(id) == nil {
				exitError(ExitInvalidInput, "artifact %q not found", id)
			}
			scope = validate.ArtifactNeighborhood(id)
		} else {
			if includeTrace {
				exitError(ExitInvalidInput, "--trace requires an artifact ID")
			}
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

			data := map[string]any{
				"scope":         scopeData,
				"error_count":   errorCount,
				"warning_count": warningCount,
				"findings":      findingList,
			}
			if includeTrace && len(args) > 0 {
				id := args[0]
				data["trace"] = r.Trace(id)
				data["verification"] = r.VerificationEvidence(id)
			}

			env := Envelope{
				OK:       errorCount == 0,
				Command:  "validate",
				Version:  "v1",
				Data:     data,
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

		if includeTrace && len(args) > 0 {
			id := args[0]
			trace := r.Trace(id)
			fmt.Printf("\nTrace for %s (%s) %q\n", trace.Root.ID, trace.Root.Type, trace.Root.Title)
			printTraceLinks("Specifies", trace.Specifies)
			printTraceLinks("Specified By", trace.SpecifiedBy)
			printTraceLinks("Explains", trace.Explains)
			printTraceLinks("Explained By", trace.ExplainedBy)
			printTraceLinks("Constrains", trace.Constrains)
			printTraceLinks("Constrained By", trace.ConstrainedBy)
			printTraceLinks("Verifies", trace.Verifies)
			printVerificationEvidence("Verified By", trace.VerifiedBy)
			printTraceLinks("Supersedes", trace.Supersedes)
			printTraceLinks("Superseded By", trace.SupersededBy)
		}

		if errorCount > 0 {
			os.Exit(ExitValidationError)
		}
	},
}

func init() {
	validateCmd.Flags().Bool("trace", false, "include semantic trace for a single artifact")
	rootCmd.AddCommand(validateCmd)
}
