package parser

import (
	"os"
	"strings"
	"testing"
)

func TestSplitFrontMatter(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantYAML string
		wantBody string
		wantErr  error
	}{
		{
			name:     "basic front matter",
			input:    "---\nid: test\n---\n\nBody text.\n",
			wantYAML: "id: test\n",
			wantBody: "Body text.\n",
		},
		{
			name:     "no body",
			input:    "---\nid: test\n---\n",
			wantYAML: "id: test\n",
			wantBody: "",
		},
		{
			name:    "no front matter",
			input:   "Just a regular markdown file.\n",
			wantErr: ErrNoFrontMatter,
		},
		{
			name:    "unclosed front matter",
			input:   "---\nid: test\nno closing delimiter\n",
			wantErr: ErrUnclosedFrontMatter,
		},
		{
			name:     "multi-line body",
			input:    "---\nid: test\n---\n\nLine 1.\n\nLine 2.\n",
			wantYAML: "id: test\n",
			wantBody: "Line 1.\n\nLine 2.\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotYAML, gotBody, err := SplitFrontMatter(tt.input)
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("got error %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotYAML != tt.wantYAML {
				t.Errorf("YAML:\ngot:  %q\nwant: %q", gotYAML, tt.wantYAML)
			}
			if gotBody != tt.wantBody {
				t.Errorf("body:\ngot:  %q\nwant: %q", gotBody, tt.wantBody)
			}
		})
	}
}

func TestParseFile_Feature(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/features/FEAT-checkout-retry/feature.md")
	art, err := ParseFile(content, "feature.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	assertEqual(t, "ID", art.ID, "FEAT-checkout-retry")
	assertEqual(t, "Type", string(art.Type), "feature")
	assertEqual(t, "Title", art.Title, "Retry payment authorization safely")
	assertEqual(t, "Status", string(art.Status), "active")
	assertEqual(t, "Outcome", art.Outcome(), "Allow checkout to recover from timeout ambiguity without risking duplicate charge.")

	touches := art.Touches()
	if len(touches) != 2 || touches[0] != "CON-payment-attempt" || touches[1] != "CON-checkout-session" {
		t.Errorf("Touches: got %v", touches)
	}

	if !strings.Contains(art.Body, "retry behavior") {
		t.Errorf("Body should contain 'retry behavior', got: %q", art.Body)
	}
}

func TestParseFile_Scenario(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/features/FEAT-checkout-retry/scenarios/SCN-retry-after-timeout.md")
	art, err := ParseFile(content, "SCN-retry-after-timeout.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	assertEqual(t, "ID", art.ID, "SCN-retry-after-timeout")
	assertEqual(t, "Type", string(art.Type), "scenario")
	assertEqual(t, "Feature", art.Feature(), "FEAT-checkout-retry")

	given := art.Given()
	if len(given) != 2 {
		t.Errorf("Given: expected 2 items, got %d: %v", len(given), given)
	}

	then := art.Then()
	if len(then) != 3 {
		t.Errorf("Then: expected 3 items, got %d: %v", len(then), then)
	}
}

func TestParseFile_Concept(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/concepts/CON-payment-attempt.md")
	art, err := ParseFile(content, "CON-payment-attempt.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	assertEqual(t, "ID", art.ID, "CON-payment-attempt")
	assertEqual(t, "Definition", art.Definition(), "A single authorization attempt against a payment provider for a specific checkout session.")

	aliases := art.Aliases()
	if len(aliases) != 1 || aliases[0] != "authorization attempt" {
		t.Errorf("Aliases: got %v", aliases)
	}
}

func TestParseFile_Note(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/features/FEAT-checkout-retry/notes/NOTE-checkout-retry-ledger-choice.md")
	art, err := ParseFile(content, "NOTE-checkout-retry-ledger-choice.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	assertEqual(t, "ID", art.ID, "NOTE-checkout-retry-ledger-choice")
	assertEqual(t, "Decision", art.Decision(), "Record retry-relevant payment state changes as append-only events.")

	because := art.Because()
	if len(because) != 2 {
		t.Errorf("Because: expected 2 items, got %d", len(because))
	}
}

func TestParseFile_Invariant(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/invariants/INV-payment-atomicity.md")
	art, err := ParseFile(content, "INV-payment-atomicity.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	assertEqual(t, "ID", art.ID, "INV-payment-atomicity")
	assertEqual(t, "Statement", art.Statement(), "A checkout session results in at most one successful external charge.")

	appliesTo := art.AppliesTo()
	if len(appliesTo) != 1 || appliesTo[0] != "FEAT-checkout-retry" {
		t.Errorf("AppliesTo: got %v", appliesTo)
	}
}

func TestRoundTrip(t *testing.T) {
	files := []string{
		"../testdata/valid_repo/.intent/features/FEAT-checkout-retry/feature.md",
		"../testdata/valid_repo/.intent/concepts/CON-payment-attempt.md",
		"../testdata/valid_repo/.intent/features/FEAT-checkout-retry/scenarios/SCN-retry-after-timeout.md",
		"../testdata/valid_repo/.intent/features/FEAT-checkout-retry/notes/NOTE-checkout-retry-ledger-choice.md",
		"../testdata/valid_repo/.intent/invariants/INV-payment-atomicity.md",
	}

	for _, path := range files {
		t.Run(path, func(t *testing.T) {
			original := readTestFile(t, path)
			art, err := ParseFile(original, path)
			if err != nil {
				t.Fatalf("ParseFile: %v", err)
			}

			serialized, err := Serialize(art)
			if err != nil {
				t.Fatalf("Serialize: %v", err)
			}

			// Re-parse the serialized output.
			art2, err := ParseFile(serialized, path)
			if err != nil {
				t.Fatalf("Re-parse: %v", err)
			}

			// Verify core fields survived round-trip.
			assertEqual(t, "ID", art2.ID, art.ID)
			assertEqual(t, "Type", string(art2.Type), string(art.Type))
			assertEqual(t, "Title", art2.Title, art.Title)
			assertEqual(t, "Status", string(art2.Status), string(art.Status))

			// Body should be preserved.
			if strings.TrimSpace(art2.Body) != strings.TrimSpace(art.Body) {
				t.Errorf("body mismatch:\ngot:  %q\nwant: %q", art2.Body, art.Body)
			}
		})
	}
}

func TestSetField(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/features/FEAT-checkout-retry/feature.md")
	art, err := ParseFile(content, "feature.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	SetField(art, "outcome", "New outcome text")
	assertEqual(t, "Outcome", art.Outcome(), "New outcome text")

	serialized, err := Serialize(art)
	if err != nil {
		t.Fatalf("Serialize: %v", err)
	}

	art2, _ := ParseFile(serialized, "feature.md")
	assertEqual(t, "Outcome after round-trip", art2.Outcome(), "New outcome text")
}

func TestAddRemoveItem(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/features/FEAT-checkout-retry/feature.md")
	art, err := ParseFile(content, "feature.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	AddItem(art, "touches", "CON-new-concept")
	touches := art.Touches()
	if len(touches) != 3 || touches[2] != "CON-new-concept" {
		t.Errorf("After AddItem: %v", touches)
	}

	RemoveItem(art, "touches", "CON-new-concept")
	touches = art.Touches()
	if len(touches) != 2 {
		t.Errorf("After RemoveItem: %v", touches)
	}
}

func TestSerialize_ListsUseBlockStyle(t *testing.T) {
	content := `---
id: FEAT-flow-style
type: feature
title: Flow style feature
status: draft
outcome: Example
touches: [CON-one, CON-two]
in_scope: [first, second]
---
`

	art, err := ParseFile(content, "feature.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	serialized, err := Serialize(art)
	if err != nil {
		t.Fatalf("Serialize: %v", err)
	}

	if strings.Contains(serialized, "touches: [") {
		t.Fatalf("expected touches list to serialize in block style, got:\n%s", serialized)
	}
	if strings.Contains(serialized, "in_scope: [") {
		t.Fatalf("expected in_scope list to serialize in block style, got:\n%s", serialized)
	}
	if !strings.Contains(serialized, "touches:\n  - CON-one\n  - CON-two\n") {
		t.Fatalf("expected block-style touches list, got:\n%s", serialized)
	}
	if !strings.Contains(serialized, "in_scope:\n  - first\n  - second\n") {
		t.Fatalf("expected block-style in_scope list, got:\n%s", serialized)
	}
}

func TestRenameReference(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/features/FEAT-checkout-retry/feature.md")
	art, err := ParseFile(content, "feature.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	changed := RenameReference(art, "CON-payment-attempt", "CON-payment-auth")
	if !changed {
		t.Error("RenameReference should report changed=true")
	}

	touches := art.Touches()
	found := false
	for _, t2 := range touches {
		if t2 == "CON-payment-auth" {
			found = true
		}
		if t2 == "CON-payment-attempt" {
			t.Error("old ID should have been replaced")
		}
	}
	if !found {
		t.Error("new ID not found in touches")
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(data)
}

func assertEqual(t *testing.T, label, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %q, want %q", label, got, want)
	}
}
