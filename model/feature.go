package model

// Feature-specific field accessors.

func (a *Artifact) Outcome() string       { return a.GetString("outcome") }
func (a *Artifact) InScope() []string      { return a.GetStringList("in_scope") }
func (a *Artifact) OutOfScope() []string   { return a.GetStringList("out_of_scope") }
func (a *Artifact) Touches() []string      { return a.GetStringList("touches") }
func (a *Artifact) SpecifiedBy() []string  { return a.GetStringList("specified_by") }
func (a *Artifact) Notes() []string        { return a.GetStringList("notes") }
func (a *Artifact) Supersedes() string     { return a.GetString("supersedes") }
func (a *Artifact) Tags() []string         { return a.GetStringList("tags") }
func (a *Artifact) Owners() []string       { return a.GetStringList("owners") }
func (a *Artifact) Created() string        { return a.GetString("created") }
func (a *Artifact) Updated() string        { return a.GetString("updated") }
