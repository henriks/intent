package repo

import (
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/schema"
)

// Index is the in-memory semantic index of all artifacts in the repository.
type Index struct {
	ByID   map[string]*model.Artifact
	ByPath map[string]*model.Artifact
	ByType map[model.ArtifactType][]*model.Artifact

	ForwardRefs map[string][]model.Reference // source ID → outgoing refs
	Backlinks   map[string][]model.Reference // target ID → incoming refs
}

// NewIndex creates an empty index.
func NewIndex() *Index {
	return &Index{
		ByID:        make(map[string]*model.Artifact),
		ByPath:      make(map[string]*model.Artifact),
		ByType:      make(map[model.ArtifactType][]*model.Artifact),
		ForwardRefs: make(map[string][]model.Reference),
		Backlinks:   make(map[string][]model.Reference),
	}
}

// Build populates the index from a slice of parsed artifacts.
// Returns findings for duplicate IDs encountered during building.
func (idx *Index) Build(artifacts []*model.Artifact) []model.Finding {
	var findings []model.Finding

	// First pass: register all artifacts by ID and path.
	for _, art := range artifacts {
		if existing, dup := idx.ByID[art.ID]; dup {
			findings = append(findings, model.Finding{
				Severity:   model.SeverityError,
				Code:       "duplicate_id",
				ArtifactID: art.ID,
				Path:       art.FilePath,
				Message:    "duplicate artifact ID (also in " + existing.FilePath + ")",
			})
			continue
		}
		idx.ByID[art.ID] = art
		idx.ByPath[art.FilePath] = art
		idx.ByType[art.Type] = append(idx.ByType[art.Type], art)
	}

	// Second pass: extract references from each artifact.
	for _, art := range artifacts {
		if _, ok := idx.ByID[art.ID]; !ok {
			continue // skip duplicates that were not registered
		}
		refs := extractRefs(art)
		if len(refs) > 0 {
			idx.ForwardRefs[art.ID] = refs
		}
		for _, ref := range refs {
			idx.Backlinks[ref.TargetID] = append(idx.Backlinks[ref.TargetID], ref)
		}
	}

	return findings
}

// extractRefs extracts all references from an artifact based on its schema.
func extractRefs(art *model.Artifact) []model.Reference {
	var refs []model.Reference
	refFields := schema.RefFields(art.Type)

	for _, fd := range refFields {
		val, ok := art.Metadata[fd.Name]
		if !ok {
			continue
		}

		switch fd.Type {
		case schema.IDRef:
			if s, ok := val.(string); ok && s != "" {
				refs = append(refs, model.Reference{
					SourceID:   art.ID,
					TargetID:   s,
					Field:      fd.Name,
					FieldIndex: -1,
				})
			}
		case schema.IDRefList:
			if list, ok := val.([]any); ok {
				for i, item := range list {
					if s, ok := item.(string); ok && s != "" {
						refs = append(refs, model.Reference{
							SourceID:   art.ID,
							TargetID:   s,
							Field:      fd.Name,
							FieldIndex: i,
						})
					}
				}
			}
		}
	}

	return refs
}

// AllArtifacts returns all indexed artifacts.
func (idx *Index) AllArtifacts() []*model.Artifact {
	result := make([]*model.Artifact, 0, len(idx.ByID))
	for _, art := range idx.ByID {
		result = append(result, art)
	}
	return result
}
