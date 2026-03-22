package model

import "gopkg.in/yaml.v3"

// ArtifactType identifies the kind of intent artifact.
type ArtifactType string

const (
	TypeFeature   ArtifactType = "feature"
	TypeConcept   ArtifactType = "concept"
	TypeScenario  ArtifactType = "scenario"
	TypeNote      ArtifactType = "note"
	TypeInvariant ArtifactType = "invariant"
)

// ValidArtifactTypes is the set of recognized artifact types.
var ValidArtifactTypes = map[ArtifactType]bool{
	TypeFeature:   true,
	TypeConcept:   true,
	TypeScenario:  true,
	TypeNote:      true,
	TypeInvariant: true,
}

// Status represents the lifecycle state of an artifact.
type Status string

const (
	StatusDraft      Status = "draft"
	StatusActive     Status = "active"
	StatusDeprecated Status = "deprecated"
	StatusSuperseded Status = "superseded"
)

// ValidStatuses is the set of recognized status values.
var ValidStatuses = map[Status]bool{
	StatusDraft:      true,
	StatusActive:     true,
	StatusDeprecated: true,
	StatusSuperseded: true,
}

// Artifact is the universal representation of an intent artifact.
// Every artifact file (Feature, Concept, Scenario, Note, Invariant)
// becomes one of these. Type-specific fields live in the Metadata map
// with typed accessor methods on each type-specific file.
type Artifact struct {
	// Core fields present on all artifacts.
	ID     string       `yaml:"id"`
	Type   ArtifactType `yaml:"type"`
	Title  string       `yaml:"title"`
	Status Status       `yaml:"status"`

	// FilePath is the resolved absolute path on disk. Not serialized.
	FilePath string `yaml:"-"`

	// RawFrontMatter preserves the original YAML node tree for round-trip
	// serialization. Mutations should modify this tree to preserve field
	// order and formatting.
	RawFrontMatter *yaml.Node `yaml:"-"`

	// Metadata holds all front matter fields as a flat map for fast
	// programmatic access. Derived from RawFrontMatter during parsing.
	Metadata map[string]any

	// Body is the Markdown content after the closing --- delimiter.
	Body string
}

// GetString returns a string metadata field value, or empty string if absent.
func (a *Artifact) GetString(field string) string {
	v, ok := a.Metadata[field]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

// GetStringList returns a []string metadata field value, or nil if absent.
func (a *Artifact) GetStringList(field string) []string {
	v, ok := a.Metadata[field]
	if !ok {
		return nil
	}
	switch val := v.(type) {
	case []any:
		result := make([]string, 0, len(val))
		for _, item := range val {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	case []string:
		return val
	default:
		return nil
	}
}
