package schema

import (
	"os"
	"testing"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/parser"
)

func TestValidate_ValidFeature(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/features/FEAT-checkout-retry/feature.md")
	art, err := parser.ParseFile(content, "feature.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	findings := Validate(art)
	errors := filterBySeverity(findings, model.SeverityError)
	if len(errors) > 0 {
		for _, f := range errors {
			t.Errorf("unexpected error: [%s] %s: %s", f.Code, f.Field, f.Message)
		}
	}
}

func TestValidate_ValidScenario(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/features/FEAT-checkout-retry/scenarios/SCN-retry-after-timeout.md")
	art, err := parser.ParseFile(content, "SCN-retry-after-timeout.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	findings := Validate(art)
	errors := filterBySeverity(findings, model.SeverityError)
	if len(errors) > 0 {
		for _, f := range errors {
			t.Errorf("unexpected error: [%s] %s: %s", f.Code, f.Field, f.Message)
		}
	}
}

func TestValidate_ValidConcept(t *testing.T) {
	content := readTestFile(t, "../testdata/valid_repo/.intent/concepts/CON-payment-attempt.md")
	art, err := parser.ParseFile(content, "CON-payment-attempt.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	findings := Validate(art)
	errors := filterBySeverity(findings, model.SeverityError)
	if len(errors) > 0 {
		for _, f := range errors {
			t.Errorf("unexpected error: [%s] %s: %s", f.Code, f.Field, f.Message)
		}
	}
}

func TestValidate_MissingRequiredField(t *testing.T) {
	// Feature missing 'outcome' field.
	content := readTestFile(t, "../testdata/invalid_repo/.intent/features/FEAT-broken/feature.md")
	art, err := parser.ParseFile(content, "feature.md")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	findings := Validate(art)
	errors := filterBySeverity(findings, model.SeverityError)

	// Should have at least errors for missing 'outcome' and invalid status.
	foundMissingOutcome := false
	foundInvalidStatus := false
	for _, f := range errors {
		if f.Code == "missing_required_field" && f.Field == "outcome" {
			foundMissingOutcome = true
		}
		if f.Code == "invalid_enum_value" && f.Field == "status" {
			foundInvalidStatus = true
		}
	}
	if !foundMissingOutcome {
		t.Error("expected missing_required_field error for 'outcome'")
	}
	if !foundInvalidStatus {
		t.Error("expected invalid_enum_value error for 'status'")
	}
}

func TestFieldByName(t *testing.T) {
	fd, ok := FieldByName(model.TypeFeature, "outcome")
	if !ok {
		t.Fatal("expected to find 'outcome' field on feature")
	}
	if !fd.Required {
		t.Error("outcome should be required")
	}
	if fd.Type != Scalar {
		t.Error("outcome should be Scalar type")
	}
}

func TestRefFields(t *testing.T) {
	refs := RefFields(model.TypeFeature)
	names := make(map[string]bool)
	for _, r := range refs {
		names[r.Name] = true
	}
	if !names["touches"] {
		t.Error("expected 'touches' in feature ref fields")
	}
	if !names["specified_by"] {
		t.Error("expected 'specified_by' in feature ref fields")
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

func filterBySeverity(findings []model.Finding, sev model.Severity) []model.Finding {
	var result []model.Finding
	for _, f := range findings {
		if f.Severity == sev {
			result = append(result, f)
		}
	}
	return result
}
