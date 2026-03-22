package validate

import (
	"fmt"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
	"github.com/hsaksela/intent/schema"
)

// validateRefs checks that all reference fields point to existing artifacts
// of the correct type.
func validateRefs(r *repo.Repository, artifacts []*model.Artifact) []model.Finding {
	var findings []model.Finding

	for _, art := range artifacts {
		refFields := schema.RefFields(art.Type)
		for _, fd := range refFields {
			val, ok := art.Metadata[fd.Name]
			if !ok {
				continue
			}

			switch fd.Type {
			case schema.IDRef:
				s, ok := val.(string)
				if !ok || s == "" {
					continue
				}
				findings = append(findings, checkRefTarget(r, art, fd, s, -1)...)

			case schema.IDRefList:
				list, ok := val.([]any)
				if !ok {
					continue
				}
				for i, item := range list {
					s, ok := item.(string)
					if !ok || s == "" {
						continue
					}
					findings = append(findings, checkRefTarget(r, art, fd, s, i)...)
				}
			}
		}
	}

	return findings
}

func checkRefTarget(r *repo.Repository, art *model.Artifact, fd schema.FieldDef, targetID string, index int) []model.Finding {
	var findings []model.Finding
	fieldLabel := fd.Name
	if index >= 0 {
		fieldLabel = fmt.Sprintf("%s[%d]", fd.Name, index)
	}

	// Check self-reference.
	if targetID == art.ID {
		findings = append(findings, model.Finding{
			Severity:   model.SeverityError,
			Code:       "self_reference",
			ArtifactID: art.ID,
			Path:       art.FilePath,
			Field:      fieldLabel,
			Message:    fmt.Sprintf("artifact references itself in %s", fd.Name),
		})
		return findings
	}

	// Check target exists.
	target, ok := r.Index.ByID[targetID]
	if !ok {
		findings = append(findings, model.Finding{
			Severity:   model.SeverityError,
			Code:       "unknown_reference",
			ArtifactID: art.ID,
			Path:       art.FilePath,
			Field:      fieldLabel,
			Message:    fmt.Sprintf("referenced artifact %q does not exist", targetID),
		})
		return findings
	}

	// Check target type is allowed.
	if len(fd.AllowedTargetTypes) > 0 {
		allowed := false
		for _, at := range fd.AllowedTargetTypes {
			if target.Type == at {
				allowed = true
				break
			}
		}
		if !allowed {
			findings = append(findings, model.Finding{
				Severity:   model.SeverityError,
				Code:       "wrong_reference_type",
				ArtifactID: art.ID,
				Path:       art.FilePath,
				Field:      fieldLabel,
				Message:    fmt.Sprintf("field %s references %q which is type %q, expected one of %v", fd.Name, targetID, target.Type, fd.AllowedTargetTypes),
			})
		}
	}

	// Check references to deprecated/superseded artifacts.
	if target.Status == model.StatusDeprecated || target.Status == model.StatusSuperseded {
		findings = append(findings, model.Finding{
			Severity:   model.SeverityWarning,
			Code:       "reference_to_inactive",
			ArtifactID: art.ID,
			Path:       art.FilePath,
			Field:      fieldLabel,
			Message:    fmt.Sprintf("references %q which has status %q", targetID, target.Status),
		})
	}

	return findings
}
