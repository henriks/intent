package validate

import (
	"fmt"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
)

// lint runs advisory checks that produce warnings, not errors.
func lint(r *repo.Repository, artifacts []*model.Artifact) []model.Finding {
	var findings []model.Finding

	for _, art := range artifacts {
		switch art.Type {
		case model.TypeFeature:
			findings = append(findings, lintFeature(r, art)...)
		case model.TypeNote:
			findings = append(findings, lintNote(r, art)...)
		case model.TypeInvariant:
			findings = append(findings, lintInvariant(r, art)...)
		}
	}

	return findings
}

func lintFeature(r *repo.Repository, art *model.Artifact) []model.Finding {
	var findings []model.Finding

	if art.Status != model.StatusActive {
		return nil
	}

	// Active Feature should have at least one Scenario.
	hasScenario := false
	for _, ref := range r.Index.Backlinks[art.ID] {
		if refArt, ok := r.Index.ByID[ref.SourceID]; ok {
			if refArt.Type == model.TypeScenario && ref.Field == "feature" {
				hasScenario = true
				break
			}
		}
	}
	if !hasScenario {
		findings = append(findings, model.Finding{
			Severity:   model.SeverityWarning,
			Code:       "feature_no_scenario",
			ArtifactID: art.ID,
			Path:       art.FilePath,
			Message:    "active feature has no scenarios",
		})
	}

	// Active Feature should touch at least one Concept.
	touches := art.Touches()
	if len(touches) == 0 {
		findings = append(findings, model.Finding{
			Severity:   model.SeverityWarning,
			Code:       "feature_no_concept",
			ArtifactID: art.ID,
			Path:       art.FilePath,
			Message:    "active feature does not touch any concepts",
		})
	}

	return findings
}

func lintNote(r *repo.Repository, art *model.Artifact) []model.Finding {
	var findings []model.Finding

	because := art.Because()
	if len(because) == 0 {
		findings = append(findings, model.Finding{
			Severity:   model.SeverityWarning,
			Code:       "note_no_because",
			ArtifactID: art.ID,
			Path:       art.FilePath,
			Message:    "note has no 'because' rationale",
		})
	}

	rejected := art.Rejected()
	if len(rejected) == 0 {
		findings = append(findings, model.Finding{
			Severity:   model.SeverityWarning,
			Code:       "note_no_rejected",
			ArtifactID: art.ID,
			Path:       art.FilePath,
			Message:    fmt.Sprintf("note %s has no rejected alternatives", art.ID),
		})
	}

	return findings
}

func lintInvariant(r *repo.Repository, art *model.Artifact) []model.Finding {
	var findings []model.Finding

	if art.Status != model.StatusActive {
		return nil
	}

	verifiedBy := art.VerifiedBy()
	if len(verifiedBy) == 0 {
		findings = append(findings, model.Finding{
			Severity:   model.SeverityWarning,
			Code:       "invariant_no_verification",
			ArtifactID: art.ID,
			Path:       art.FilePath,
			Message:    "active invariant has no verification links",
		})
	}

	return findings
}
