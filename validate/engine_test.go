package validate

import (
	"testing"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
)

func TestValidate_ValidRepo(t *testing.T) {
	r, err := repo.Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	findings := Validate(r, FullRepo())
	errors := filterBySeverity(findings, model.SeverityError)
	if len(errors) > 0 {
		for _, f := range errors {
			t.Errorf("unexpected error: [%s] %s %s: %s", f.Code, f.ArtifactID, f.Field, f.Message)
		}
	}
}

func TestValidate_InvalidRepo(t *testing.T) {
	r, err := repo.Open("../testdata/invalid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	findings := Validate(r, FullRepo())
	errors := filterBySeverity(findings, model.SeverityError)

	if len(errors) == 0 {
		t.Error("expected validation errors for invalid repo")
	}

	// Should find missing 'outcome' and invalid status.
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
		t.Error("expected missing_required_field for 'outcome'")
	}
	if !foundInvalidStatus {
		t.Error("expected invalid_enum_value for 'status'")
	}
}

func TestValidate_ArtifactNeighborhood(t *testing.T) {
	r, err := repo.Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	findings := Validate(r, ArtifactNeighborhood("FEAT-checkout-retry"))
	errors := filterBySeverity(findings, model.SeverityError)
	if len(errors) > 0 {
		for _, f := range errors {
			t.Errorf("unexpected error: [%s] %s %s: %s", f.Code, f.ArtifactID, f.Field, f.Message)
		}
	}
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
