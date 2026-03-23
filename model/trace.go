package model

// ArtifactSummary is a small machine-friendly projection of an artifact.
type ArtifactSummary struct {
	ID     string       `json:"id"`
	Type   ArtifactType `json:"type"`
	Title  string       `json:"title"`
	Status Status       `json:"status"`
}

// TraceLink describes a direct semantic relation to another artifact.
type TraceLink struct {
	Artifact ArtifactSummary `json:"artifact"`
	ViaField string          `json:"via_field"`
}

// VerificationEvidence ties an invariant to a scenario that verifies it.
type VerificationEvidence struct {
	Invariant ArtifactSummary `json:"invariant"`
	Scenario  ArtifactSummary `json:"scenario"`
}

// TraceReport is a typed semantic view over the artifact graph.
type TraceReport struct {
	Root          ArtifactSummary        `json:"root"`
	Specifies     []TraceLink            `json:"specifies"`
	SpecifiedBy   []TraceLink            `json:"specified_by"`
	Explains      []TraceLink            `json:"explains"`
	ExplainedBy   []TraceLink            `json:"explained_by"`
	Constrains    []TraceLink            `json:"constrains"`
	ConstrainedBy []TraceLink            `json:"constrained_by"`
	Verifies      []TraceLink            `json:"verifies"`
	VerifiedBy    []VerificationEvidence `json:"verified_by"`
	Supersedes    []TraceLink            `json:"supersedes"`
	SupersededBy  []TraceLink            `json:"superseded_by"`
}

// MutationAuditEntry records a repository mutation for later review.
type MutationAuditEntry struct {
	Timestamp  string         `json:"timestamp"`
	Command    string         `json:"command"`
	Artifacts  []string       `json:"artifacts"`
	Paths      []string       `json:"paths,omitempty"`
	Reason     string         `json:"reason,omitempty"`
	ChangeNote string         `json:"change_note,omitempty"`
	Links      []string       `json:"links,omitempty"`
	Actor      string         `json:"actor,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}
