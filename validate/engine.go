package validate

import (
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
	"github.com/hsaksela/intent/schema"
)

// Scope controls what is validated.
type Scope struct {
	Mode   string   // "repository", "artifact-neighborhood"
	RootID string   // only for artifact-neighborhood
	IDs    []string // computed included IDs
}

// FullRepo returns a scope that validates the entire repository.
func FullRepo() Scope {
	return Scope{Mode: "repository"}
}

// ArtifactNeighborhood returns a scope for a single artifact and its
// immediate semantic neighbors.
func ArtifactNeighborhood(id string) Scope {
	return Scope{Mode: "artifact-neighborhood", RootID: id}
}

// Validate runs all validation checks on the repository within the given scope.
func Validate(r *repo.Repository, scope Scope) []model.Finding {
	var findings []model.Finding

	// Include any scan-time findings.
	findings = append(findings, r.ScanFindings...)

	artifacts := resolveScope(r, scope)

	// Per-artifact schema validation.
	for _, art := range artifacts {
		findings = append(findings, schema.Validate(art)...)
	}

	// Cross-file reference validation.
	findings = append(findings, validateRefs(r, artifacts)...)

	// Consistency checks.
	findings = append(findings, validateConsistency(r, artifacts)...)

	// Lint rules.
	findings = append(findings, lint(r, artifacts)...)

	return findings
}

// resolveScope determines which artifacts to validate.
func resolveScope(r *repo.Repository, scope Scope) []*model.Artifact {
	switch scope.Mode {
	case "artifact-neighborhood":
		return r.Neighborhood(scope.RootID, 1)
	default:
		return r.Index.AllArtifacts()
	}
}
