package model

// Invariant-specific field accessors.

func (a *Artifact) Statement() string    { return a.GetString("statement") }
func (a *Artifact) AppliesTo() []string  { return a.GetStringList("applies_to") }
func (a *Artifact) VerifiedBy() []string { return a.GetStringList("verified_by") }
