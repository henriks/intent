package repo

import (
	"strings"

	"github.com/hsaksela/intent/model"
)

// GetByID returns the artifact with the given ID, or nil.
func (r *Repository) GetByID(id string) *model.Artifact {
	return r.Index.ByID[id]
}

// ListByType returns all artifacts of the given type.
func (r *Repository) ListByType(t model.ArtifactType) []*model.Artifact {
	return r.Index.ByType[t]
}

// ListByStatus returns all artifacts with the given status.
func (r *Repository) ListByStatus(status model.Status) []*model.Artifact {
	var result []*model.Artifact
	for _, art := range r.Index.ByID {
		if art.Status == status {
			result = append(result, art)
		}
	}
	return result
}

// Search returns artifacts whose ID or title contains the query string
// (case-insensitive).
func (r *Repository) Search(query string) []*model.Artifact {
	q := strings.ToLower(query)
	var results []*model.Artifact
	for _, art := range r.Index.ByID {
		if strings.Contains(strings.ToLower(art.ID), q) ||
			strings.Contains(strings.ToLower(art.Title), q) {
			results = append(results, art)
		}
	}
	return results
}

// RefsFrom returns forward references from the given artifact.
func (r *Repository) RefsFrom(id string) []model.Reference {
	return r.Index.ForwardRefs[id]
}

// BacklinksTo returns incoming references to the given artifact.
func (r *Repository) BacklinksTo(id string) []model.Reference {
	return r.Index.Backlinks[id]
}

// Neighborhood returns all artifact IDs reachable within depth hops
// of the given artifact, following both forward refs and backlinks.
func (r *Repository) Neighborhood(id string, depth int) []*model.Artifact {
	visited := make(map[string]bool)
	queue := []string{id}
	visited[id] = true

	for d := 0; d < depth && len(queue) > 0; d++ {
		var next []string
		for _, current := range queue {
			// Forward refs.
			for _, ref := range r.Index.ForwardRefs[current] {
				if !visited[ref.TargetID] {
					visited[ref.TargetID] = true
					next = append(next, ref.TargetID)
				}
			}
			// Backlinks.
			for _, ref := range r.Index.Backlinks[current] {
				if !visited[ref.SourceID] {
					visited[ref.SourceID] = true
					next = append(next, ref.SourceID)
				}
			}
		}
		queue = next
	}

	var result []*model.Artifact
	for vid := range visited {
		if art, ok := r.Index.ByID[vid]; ok {
			result = append(result, art)
		}
	}
	return result
}
