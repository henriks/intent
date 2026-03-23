package repo

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/hsaksela/intent/model"
)

const auditLogName = "history.ndjson"

// AuditLogPath returns the append-only mutation history file path.
func (r *Repository) AuditLogPath() string {
	return filepath.Join(r.Root, auditLogName)
}

// AppendAudit appends one mutation audit entry to the repository history log.
func (r *Repository) AppendAudit(entry model.MutationAuditEntry) error {
	if entry.Timestamp == "" {
		entry.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}

	sort.Strings(entry.Artifacts)
	sort.Strings(entry.Paths)
	sort.Strings(entry.Links)

	line, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal audit entry: %w", err)
	}

	f, err := os.OpenFile(r.AuditLogPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open audit log: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("write audit entry: %w", err)
	}

	return nil
}

// ValidateAuditLinks checks that linked rationale artifacts exist and are Feature or Note.
func (r *Repository) ValidateAuditLinks(ids []string) error {
	for _, id := range ids {
		art := r.GetByID(id)
		if art == nil {
			return fmt.Errorf("linked rationale artifact %q not found", id)
		}
		if art.Type != model.TypeFeature && art.Type != model.TypeNote {
			return fmt.Errorf("linked rationale artifact %q must be a feature or note", id)
		}
	}
	return nil
}
