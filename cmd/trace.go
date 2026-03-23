package cmd

import (
	"fmt"

	"github.com/hsaksela/intent/model"
	"github.com/spf13/cobra"
)

var traceCmd = &cobra.Command{
	Use:   "trace <id>",
	Short: "Show semantic trace relations for an artifact",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id := args[0]

		if r.GetByID(id) == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		trace := r.Trace(id)
		if flagJSON {
			printJSON(envelope("trace", trace))
			return
		}

		fmt.Printf("Trace for %s (%s) %q\n", trace.Root.ID, trace.Root.Type, trace.Root.Title)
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
	},
}

var verifyCmd = &cobra.Command{
	Use:   "verify <id>",
	Short: "Show invariant-to-scenario verification evidence for an artifact",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		id := args[0]

		root := r.GetByID(id)
		if root == nil {
			exitError(ExitInvalidInput, "artifact %q not found", id)
		}

		evidence := r.VerificationEvidence(id)
		if flagJSON {
			printJSON(envelope("verify", map[string]any{
				"root":           model.ArtifactSummary{ID: root.ID, Type: root.Type, Title: root.Title, Status: root.Status},
				"evidence":       evidence,
				"evidence_count": len(evidence),
			}))
			return
		}

		fmt.Printf("Verification evidence for %s (%s) %q\n", root.ID, root.Type, root.Title)
		printVerificationEvidence("Evidence", evidence)
	},
}

func init() {
	rootCmd.AddCommand(traceCmd)
	rootCmd.AddCommand(verifyCmd)
}

func printTraceLinks(title string, links []model.TraceLink) {
	if len(links) == 0 {
		return
	}
	fmt.Printf("\n%s:\n", title)
	for _, link := range links {
		fmt.Printf("  %s (%s) %q via %s\n", link.Artifact.ID, link.Artifact.Type, link.Artifact.Title, link.ViaField)
	}
}

func printVerificationEvidence(title string, evidence []model.VerificationEvidence) {
	if len(evidence) == 0 {
		return
	}
	fmt.Printf("\n%s:\n", title)
	for _, item := range evidence {
		fmt.Printf("  %s (%s) %q <- %s (%s) %q\n",
			item.Invariant.ID, item.Invariant.Type, item.Invariant.Title,
			item.Scenario.ID, item.Scenario.Type, item.Scenario.Title,
		)
	}
}
