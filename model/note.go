package model

// Note-specific field accessors.

func (a *Artifact) Decision() string       { return a.GetString("decision") }
func (a *Artifact) Because() []string      { return a.GetStringList("because") }
func (a *Artifact) Rejected() []string     { return a.GetStringList("rejected") }
func (a *Artifact) Consequences() []string { return a.GetStringList("consequences") }
