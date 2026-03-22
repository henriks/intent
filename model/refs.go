package model

// Reference represents a typed link from one artifact to another.
type Reference struct {
	SourceID   string
	TargetID   string
	Field      string // e.g. "touches", "feature", "verified_by"
	FieldIndex int    // position in array field, -1 for scalar
}
