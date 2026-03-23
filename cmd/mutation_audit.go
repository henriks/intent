package cmd

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
	"github.com/spf13/cobra"
)

func attachMutationAuditFlags(cmd *cobra.Command) {
	cmd.Flags().String("reason", "", "short rationale for this mutation")
	cmd.Flags().String("change-note", "", "additional audit note for this mutation")
	cmd.Flags().StringArray("link", nil, "related feature or note ID for auditability (repeatable)")
}

func recordMutationAudit(cmd *cobra.Command, r *repo.Repository, command string, artifactIDs []string, paths []string, metadata map[string]any) map[string]any {
	reason, _ := cmd.Flags().GetString("reason")
	changeNote, _ := cmd.Flags().GetString("change-note")
	links, _ := cmd.Flags().GetStringArray("link")

	if err := r.ValidateAuditLinks(links); err != nil {
		exitError(ExitInvalidInput, "%v", err)
	}

	relPaths := make([]string, 0, len(paths))
	for _, p := range paths {
		if p == "" {
			continue
		}
		if rel, err := filepath.Rel(r.Root, p); err == nil {
			relPaths = append(relPaths, rel)
		} else {
			relPaths = append(relPaths, p)
		}
	}

	entry := model.MutationAuditEntry{
		Command:    command,
		Artifacts:  compactStrings(artifactIDs),
		Paths:      compactStrings(relPaths),
		Reason:     strings.TrimSpace(reason),
		ChangeNote: strings.TrimSpace(changeNote),
		Links:      compactStrings(links),
		Actor:      currentActor(),
		Metadata:   metadata,
	}

	if err := r.AppendAudit(entry); err != nil {
		exitError(ExitMutationError, "writing audit log: %v", err)
	}

	return map[string]any{
		"log":         filepath.Base(r.AuditLogPath()),
		"reason":      entry.Reason,
		"change_note": entry.ChangeNote,
		"links":       entry.Links,
	}
}

func currentActor() string {
	for _, key := range []string{"USER", "USERNAME"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	return ""
}

func compactStrings(items []string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
