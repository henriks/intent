package schema

import "github.com/hsaksela/intent/model"

// FieldType describes the expected value type of a metadata field.
type FieldType int

const (
	Scalar     FieldType = iota // single string value
	StringList                  // []string
	IDRef                       // single artifact ID reference
	IDRefList                   // []string of artifact IDs
	Enum                        // string with restricted values
)

// FieldDef describes a single metadata field on an artifact type.
type FieldDef struct {
	Name               string
	Required           bool
	Type               FieldType
	AllowedEnumValues  []string             // for Enum fields
	AllowedTargetTypes []model.ArtifactType // for IDRef and IDRefList fields
}

// TypeSchema maps artifact type to its field definitions.
var TypeSchema = map[model.ArtifactType][]FieldDef{
	model.TypeFeature:   featureFields,
	model.TypeConcept:   conceptFields,
	model.TypeScenario:  scenarioFields,
	model.TypeNote:      noteFields,
	model.TypeInvariant: invariantFields,
}

var statusEnumValues = []string{"draft", "active", "deprecated", "superseded"}

// Common fields shared by all artifact types.
var commonFields = []FieldDef{
	{Name: "id", Required: true, Type: Scalar},
	{Name: "type", Required: true, Type: Scalar},
	{Name: "title", Required: true, Type: Scalar},
	{Name: "status", Required: true, Type: Enum, AllowedEnumValues: statusEnumValues},
	{Name: "tags", Required: false, Type: StringList},
	{Name: "created", Required: false, Type: Scalar},
	{Name: "updated", Required: false, Type: Scalar},
}

var featureFields = append(commonFields,
	FieldDef{Name: "outcome", Required: true, Type: Scalar},
	FieldDef{Name: "in_scope", Required: false, Type: StringList},
	FieldDef{Name: "out_of_scope", Required: false, Type: StringList},
	FieldDef{Name: "touches", Required: false, Type: IDRefList, AllowedTargetTypes: []model.ArtifactType{model.TypeConcept}},
	FieldDef{Name: "specified_by", Required: false, Type: IDRefList, AllowedTargetTypes: []model.ArtifactType{model.TypeScenario}},
	FieldDef{Name: "notes", Required: false, Type: IDRefList, AllowedTargetTypes: []model.ArtifactType{model.TypeNote}},
	FieldDef{Name: "supersedes", Required: false, Type: IDRef, AllowedTargetTypes: []model.ArtifactType{model.TypeFeature}},
)

var conceptFields = append(commonFields,
	FieldDef{Name: "definition", Required: true, Type: Scalar},
	FieldDef{Name: "aliases", Required: false, Type: StringList},
	FieldDef{Name: "related_to", Required: false, Type: IDRefList, AllowedTargetTypes: []model.ArtifactType{model.TypeConcept}},
)

var scenarioFields = append(commonFields,
	FieldDef{Name: "feature", Required: true, Type: IDRef, AllowedTargetTypes: []model.ArtifactType{model.TypeFeature}},
	FieldDef{Name: "given", Required: true, Type: StringList},
	FieldDef{Name: "when", Required: true, Type: StringList},
	FieldDef{Name: "then", Required: true, Type: StringList},
	FieldDef{Name: "touches", Required: false, Type: IDRefList, AllowedTargetTypes: []model.ArtifactType{model.TypeConcept}},
)

var noteFields = append(commonFields,
	FieldDef{Name: "feature", Required: true, Type: IDRef, AllowedTargetTypes: []model.ArtifactType{model.TypeFeature}},
	FieldDef{Name: "decision", Required: true, Type: Scalar},
	FieldDef{Name: "because", Required: false, Type: StringList},
	FieldDef{Name: "rejected", Required: false, Type: StringList},
	FieldDef{Name: "consequences", Required: false, Type: StringList},
)

var invariantFields = append(commonFields,
	FieldDef{Name: "statement", Required: true, Type: Scalar},
	FieldDef{Name: "applies_to", Required: false, Type: IDRefList, AllowedTargetTypes: []model.ArtifactType{model.TypeFeature, model.TypeConcept}},
	FieldDef{Name: "verified_by", Required: false, Type: IDRefList, AllowedTargetTypes: []model.ArtifactType{model.TypeScenario}},
)

// ForType returns the field definitions for a given artifact type.
func ForType(t model.ArtifactType) []FieldDef {
	return TypeSchema[t]
}

// FieldByName returns the field definition for a named field on a type,
// and whether it was found.
func FieldByName(t model.ArtifactType, name string) (FieldDef, bool) {
	for _, f := range TypeSchema[t] {
		if f.Name == name {
			return f, true
		}
	}
	return FieldDef{}, false
}

// IsRefField returns true if the named field on the given type is an
// ID reference (scalar or list).
func IsRefField(t model.ArtifactType, name string) bool {
	fd, ok := FieldByName(t, name)
	if !ok {
		return false
	}
	return fd.Type == IDRef || fd.Type == IDRefList
}

// RefFields returns all field definitions that are reference fields
// for the given artifact type.
func RefFields(t model.ArtifactType) []FieldDef {
	var refs []FieldDef
	for _, f := range TypeSchema[t] {
		if f.Type == IDRef || f.Type == IDRefList {
			refs = append(refs, f)
		}
	}
	return refs
}
