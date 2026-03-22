package model

// Severity classifies validation findings.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// Finding represents a single validation result.
type Finding struct {
	Severity   Severity `json:"severity"`
	Code       string   `json:"code"`
	ArtifactID string   `json:"artifact_id"`
	Path       string   `json:"path"`
	Field      string   `json:"field,omitempty"`
	Message    string   `json:"message"`
}
