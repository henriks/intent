package schema

import (
	"fmt"
	"slices"

	"github.com/hsaksela/intent/model"
)

// Validate checks one artifact against its type schema and returns findings.
// This performs local structural validation only — no cross-file reference
// checks.
func Validate(art *model.Artifact) []model.Finding {
	var findings []model.Finding

	// Check that the type is recognized.
	if !model.ValidArtifactTypes[art.Type] {
		findings = append(findings, model.Finding{
			Severity:   model.SeverityError,
			Code:       "unknown_type",
			ArtifactID: art.ID,
			Path:       art.FilePath,
			Field:      "type",
			Message:    fmt.Sprintf("unknown artifact type %q", art.Type),
		})
		return findings // can't validate further without a known type
	}

	fields := ForType(art.Type)
	knownNames := make(map[string]bool, len(fields))
	for _, fd := range fields {
		knownNames[fd.Name] = true
	}

	// Check required fields and types.
	for _, fd := range fields {
		val, present := art.Metadata[fd.Name]

		if fd.Required && !present {
			findings = append(findings, model.Finding{
				Severity:   model.SeverityError,
				Code:       "missing_required_field",
				ArtifactID: art.ID,
				Path:       art.FilePath,
				Field:      fd.Name,
				Message:    fmt.Sprintf("required field %q is missing", fd.Name),
			})
			continue
		}

		if !present {
			continue
		}

		// Type checking.
		switch fd.Type {
		case Scalar, IDRef:
			if _, ok := val.(string); !ok {
				findings = append(findings, model.Finding{
					Severity:   model.SeverityError,
					Code:       "wrong_field_type",
					ArtifactID: art.ID,
					Path:       art.FilePath,
					Field:      fd.Name,
					Message:    fmt.Sprintf("field %q must be a string, got %T", fd.Name, val),
				})
			}
		case Enum:
			s, ok := val.(string)
			if !ok {
				findings = append(findings, model.Finding{
					Severity:   model.SeverityError,
					Code:       "wrong_field_type",
					ArtifactID: art.ID,
					Path:       art.FilePath,
					Field:      fd.Name,
					Message:    fmt.Sprintf("field %q must be a string, got %T", fd.Name, val),
				})
			} else if !slices.Contains(fd.AllowedEnumValues, s) {
				findings = append(findings, model.Finding{
					Severity:   model.SeverityError,
					Code:       "invalid_enum_value",
					ArtifactID: art.ID,
					Path:       art.FilePath,
					Field:      fd.Name,
					Message:    fmt.Sprintf("field %q has invalid value %q; allowed: %v", fd.Name, s, fd.AllowedEnumValues),
				})
			}
		case StringList, IDRefList:
			switch list := val.(type) {
			case []any:
				for idx, item := range list {
					if _, ok := item.(string); !ok {
						findings = append(findings, model.Finding{
							Severity:   model.SeverityError,
							Code:       "wrong_field_type",
							ArtifactID: art.ID,
							Path:       art.FilePath,
							Field:      fmt.Sprintf("%s[%d]", fd.Name, idx),
							Message:    fmt.Sprintf("items in %q must be strings, got %T at index %d", fd.Name, item, idx),
						})
					}
				}
			default:
				findings = append(findings, model.Finding{
					Severity:   model.SeverityError,
					Code:       "wrong_field_type",
					ArtifactID: art.ID,
					Path:       art.FilePath,
					Field:      fd.Name,
					Message:    fmt.Sprintf("field %q must be a list, got %T", fd.Name, val),
				})
			}
		}

		// Check that list fields with Required=true are non-empty.
		if fd.Required && (fd.Type == StringList || fd.Type == IDRefList) {
			if list, ok := val.([]any); ok && len(list) == 0 {
				findings = append(findings, model.Finding{
					Severity:   model.SeverityError,
					Code:       "empty_required_list",
					ArtifactID: art.ID,
					Path:       art.FilePath,
					Field:      fd.Name,
					Message:    fmt.Sprintf("required list field %q must not be empty", fd.Name),
				})
			}
		}
	}

	return findings
}
