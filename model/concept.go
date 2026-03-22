package model

// Concept-specific field accessors.

func (a *Artifact) Definition() string  { return a.GetString("definition") }
func (a *Artifact) Aliases() []string   { return a.GetStringList("aliases") }
func (a *Artifact) RelatedTo() []string { return a.GetStringList("related_to") }
