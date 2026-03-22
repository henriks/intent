package model

// Scenario-specific field accessors.

func (a *Artifact) Feature() string  { return a.GetString("feature") }
func (a *Artifact) Given() []string  { return a.GetStringList("given") }
func (a *Artifact) When() []string   { return a.GetStringList("when") }
func (a *Artifact) Then() []string   { return a.GetStringList("then") }
