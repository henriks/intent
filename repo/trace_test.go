package repo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hsaksela/intent/model"
)

func TestTrace_FeatureSections(t *testing.T) {
	r, err := Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	trace := r.Trace("FEAT-checkout-retry")

	if trace.Root.ID != "FEAT-checkout-retry" {
		t.Fatalf("expected feature trace root, got %q", trace.Root.ID)
	}
	if !hasTraceLink(trace.SpecifiedBy, "SCN-retry-after-timeout") {
		t.Fatalf("expected feature to be specified by SCN-retry-after-timeout")
	}
	if !hasTraceLink(trace.ExplainedBy, "NOTE-checkout-retry-ledger-choice") {
		t.Fatalf("expected feature to be explained by NOTE-checkout-retry-ledger-choice")
	}
	if !hasTraceLink(trace.ConstrainedBy, "INV-payment-atomicity") {
		t.Fatalf("expected feature to be constrained by INV-payment-atomicity")
	}
	if !hasVerificationEvidence(trace.VerifiedBy, "INV-payment-atomicity", "SCN-retry-after-timeout") {
		t.Fatalf("expected feature verification evidence INV-payment-atomicity <- SCN-retry-after-timeout")
	}
}

func TestTrace_ScenarioSections(t *testing.T) {
	r, err := Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	trace := r.Trace("SCN-retry-after-timeout")

	if !hasTraceLink(trace.Specifies, "FEAT-checkout-retry") {
		t.Fatalf("expected scenario to specify FEAT-checkout-retry")
	}
	if !hasTraceLink(trace.Verifies, "INV-payment-atomicity") {
		t.Fatalf("expected scenario to verify INV-payment-atomicity")
	}
	if !hasVerificationEvidence(trace.VerifiedBy, "INV-payment-atomicity", "SCN-retry-after-timeout") {
		t.Fatalf("expected scenario verification evidence INV-payment-atomicity <- SCN-retry-after-timeout")
	}
}

func TestTrace_Supersession(t *testing.T) {
	root := t.TempDir()
	intentRoot := filepath.Join(root, ".intent")
	if err := os.MkdirAll(filepath.Join(intentRoot, "features", "FEAT-old"), 0o755); err != nil {
		t.Fatalf("mkdir old feature: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(intentRoot, "features", "FEAT-new"), 0o755); err != nil {
		t.Fatalf("mkdir new feature: %v", err)
	}

	oldContent := `---
id: FEAT-old
type: feature
title: Old feature
status: superseded
outcome: Old behavior
---
`
	newContent := `---
id: FEAT-new
type: feature
title: New feature
status: active
outcome: New behavior
supersedes: FEAT-old
---
`
	if err := os.WriteFile(filepath.Join(intentRoot, "features", "FEAT-old", "feature.md"), []byte(oldContent), 0o644); err != nil {
		t.Fatalf("write old feature: %v", err)
	}
	if err := os.WriteFile(filepath.Join(intentRoot, "features", "FEAT-new", "feature.md"), []byte(newContent), 0o644); err != nil {
		t.Fatalf("write new feature: %v", err)
	}

	r, err := Open(intentRoot)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	oldTrace := r.Trace("FEAT-old")
	if !hasTraceLink(oldTrace.SupersededBy, "FEAT-new") {
		t.Fatalf("expected FEAT-old to be superseded by FEAT-new")
	}

	newTrace := r.Trace("FEAT-new")
	if !hasTraceLink(newTrace.Supersedes, "FEAT-old") {
		t.Fatalf("expected FEAT-new to supersede FEAT-old")
	}
}

func TestAppendAudit_WritesNDJSON(t *testing.T) {
	root := t.TempDir()
	intentRoot := filepath.Join(root, ".intent")
	if err := os.MkdirAll(intentRoot, 0o755); err != nil {
		t.Fatalf("mkdir .intent: %v", err)
	}

	r, err := Open(intentRoot)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	entry := model.MutationAuditEntry{
		Timestamp:  "2026-03-23T12:00:00Z",
		Command:    "set-field",
		Artifacts:  []string{"FEAT-b", "FEAT-a"},
		Paths:      []string{"b.md", "a.md"},
		Reason:     "align behavior with retry flow",
		ChangeNote: "follow-up cleanup",
		Links:      []string{"NOTE-a", "FEAT-a"},
		Actor:      "tester",
		Metadata:   map[string]any{"field": "status", "value": "active"},
	}

	if err := r.AppendAudit(entry); err != nil {
		t.Fatalf("AppendAudit: %v", err)
	}

	data, err := os.ReadFile(r.AuditLogPath())
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 audit line, got %d", len(lines))
	}

	var got model.MutationAuditEntry
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if got.Command != "set-field" || got.Reason != entry.Reason || got.ChangeNote != entry.ChangeNote {
		t.Fatalf("unexpected audit entry: %+v", got)
	}
	if strings.Join(got.Artifacts, ",") != "FEAT-a,FEAT-b" {
		t.Fatalf("expected sorted artifacts, got %v", got.Artifacts)
	}
	if strings.Join(got.Paths, ",") != "a.md,b.md" {
		t.Fatalf("expected sorted paths, got %v", got.Paths)
	}
	if strings.Join(got.Links, ",") != "FEAT-a,NOTE-a" {
		t.Fatalf("expected sorted links, got %v", got.Links)
	}
}

func hasTraceLink(items []model.TraceLink, id string) bool {
	for _, item := range items {
		if item.Artifact.ID == id {
			return true
		}
	}
	return false
}

func hasVerificationEvidence(items []model.VerificationEvidence, invariantID, scenarioID string) bool {
	for _, item := range items {
		if item.Invariant.ID == invariantID && item.Scenario.ID == scenarioID {
			return true
		}
	}
	return false
}
