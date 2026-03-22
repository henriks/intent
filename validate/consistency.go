package validate

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
)

// validateConsistency checks bidirectional reference consistency and
// filesystem-path conventions.
func validateConsistency(r *repo.Repository, artifacts []*model.Artifact) []model.Finding {
	var findings []model.Finding

	for _, art := range artifacts {
		switch art.Type {
		case model.TypeScenario:
			findings = append(findings, checkChildParentConsistency(r, art, "feature", "specified_by")...)
			findings = append(findings, checkFilesystemConsistency(r, art, "feature", "scenarios")...)

		case model.TypeNote:
			findings = append(findings, checkChildParentConsistency(r, art, "feature", "notes")...)
			findings = append(findings, checkFilesystemConsistency(r, art, "feature", "notes")...)
		}
	}

	return findings
}

// checkChildParentConsistency verifies that if a parent Feature lists a child
// in its convenience mirror field, the child's canonical reference points back.
func checkChildParentConsistency(r *repo.Repository, child *model.Artifact, parentField, mirrorField string) []model.Finding {
	var findings []model.Finding

	parentID := child.GetString(parentField)
	if parentID == "" {
		return nil
	}

	parent, ok := r.Index.ByID[parentID]
	if !ok {
		return nil // reference validation handles missing targets
	}

	// If the parent has a convenience mirror field, check consistency.
	mirrorList := parent.GetStringList(mirrorField)
	if len(mirrorList) > 0 {
		found := false
		for _, id := range mirrorList {
			if id == child.ID {
				found = true
				break
			}
		}
		if !found {
			findings = append(findings, model.Finding{
				Severity:   model.SeverityWarning,
				Code:       "inconsistent_mirror",
				ArtifactID: parent.ID,
				Path:       parent.FilePath,
				Field:      mirrorField,
				Message:    fmt.Sprintf("%s %s references feature %s but is not listed in %s.%s", child.Type, child.ID, parentID, parent.ID, mirrorField),
			})
		}
	}

	return findings
}

// checkFilesystemConsistency warns if a child artifact that lives under a
// feature directory references a different feature.
func checkFilesystemConsistency(r *repo.Repository, child *model.Artifact, parentField, subdir string) []model.Finding {
	var findings []model.Finding

	parentID := child.GetString(parentField)
	if parentID == "" {
		return nil
	}

	// Check if the file is under features/<FEAT-X>/<subdir>/
	relPath := child.FilePath
	if idx := strings.Index(relPath, "features/"); idx >= 0 {
		afterFeatures := relPath[idx+len("features/"):]
		parts := strings.SplitN(afterFeatures, "/", 2)
		if len(parts) >= 2 {
			enclosingFeatureDir := parts[0]
			// Check if the file is in the expected subdirectory.
			if strings.Contains(afterFeatures, subdir+"/") {
				if enclosingFeatureDir != parentID {
					// Also check if the feature.md in this dir has the expected ID.
					featurePath := filepath.Join(
						relPath[:idx+len("features/")+len(enclosingFeatureDir)],
						"feature.md",
					)
					if enclosingArt, ok := r.Index.ByPath[featurePath]; ok {
						if enclosingArt.ID != parentID {
							findings = append(findings, model.Finding{
								Severity:   model.SeverityWarning,
								Code:       "filesystem_mismatch",
								ArtifactID: child.ID,
								Path:       child.FilePath,
								Field:      parentField,
								Message:    fmt.Sprintf("artifact is stored under %s/ but references feature %s", enclosingFeatureDir, parentID),
							})
						}
					}
				}
			}
		}
	}

	return findings
}
