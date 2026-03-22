package detail

import (
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/parser"
	"github.com/hsaksela/intent/repo"
	"github.com/hsaksela/intent/schema"
)

// FormResult holds the values extracted from a completed form.
type FormResult struct {
	Fields map[string]*string // field name → pointer to new value (scalar fields)
	Lists  map[string]*string // field name → pointer to newline-separated values (list fields)
}

// BuildMetadataForm constructs a huh.Form for editing an artifact's metadata.
// Fields are organized into semantic groups: identity, content, relationships, metadata.
func BuildMetadataForm(art *model.Artifact, r *repo.Repository) (*huh.Form, *FormResult) {
	result := &FormResult{
		Fields: make(map[string]*string),
		Lists:  make(map[string]*string),
	}

	fields := schema.ForType(art.Type)

	// Categorize fields for semantic grouping.
	var identityFields []huh.Field  // title, status, created, updated
	var contentFields []huh.Field   // outcome, definition, statement, decision, given/when/then, in_scope, etc.
	var refFields []huh.Field       // IDRef and IDRefList fields
	var metadataFields []huh.Field  // tags, owners, aliases

	for _, fd := range fields {
		if fd.Name == "id" || fd.Name == "type" {
			continue
		}

		field := buildFormField(fd, art, r, result)
		if field == nil {
			continue
		}

		switch {
		case isIdentityField(fd.Name):
			identityFields = append(identityFields, field)
		case fd.Type == schema.IDRef || fd.Type == schema.IDRefList:
			refFields = append(refFields, field)
		case isMetadataField(fd.Name):
			metadataFields = append(metadataFields, field)
		default:
			contentFields = append(contentFields, field)
		}
	}

	var groups []*huh.Group

	// Group 1: Identity (title, status, dates) — short fields users adjust often.
	if len(identityFields) > 0 {
		groups = append(groups, huh.NewGroup(identityFields...))
	}

	// Group 2: Content fields (outcome, definition, scoped lists, etc.)
	if len(contentFields) > 0 {
		groups = append(groups, huh.NewGroup(contentFields...))
	}

	// Group 3: References
	if len(refFields) > 0 {
		groups = append(groups, huh.NewGroup(refFields...))
	}

	// Group 4: Tags, owners, aliases
	if len(metadataFields) > 0 {
		groups = append(groups, huh.NewGroup(metadataFields...))
	}

	form := huh.NewForm(groups...).
		WithLayout(huh.LayoutStack).
		WithShowHelp(true).
		WithShowErrors(true)
	return form, result
}

// buildFormField creates a huh.Field for the given schema field definition.
func buildFormField(fd schema.FieldDef, art *model.Artifact, r *repo.Repository, result *FormResult) huh.Field {
	switch fd.Type {
	case schema.Enum:
		currentVal := art.GetString(fd.Name)
		valPtr := new(string)
		*valPtr = currentVal
		result.Fields[fd.Name] = valPtr
		options := make([]huh.Option[string], 0, len(fd.AllowedEnumValues))
		for _, v := range fd.AllowedEnumValues {
			options = append(options, huh.NewOption(v, v))
		}
		return huh.NewSelect[string]().
			Title(fd.Name).
			Options(options...).
			Value(valPtr)

	case schema.Scalar:
		currentVal := art.GetString(fd.Name)
		valPtr := new(string)
		*valPtr = currentVal
		result.Fields[fd.Name] = valPtr

		if isLongField(fd.Name) {
			return huh.NewText().
				Title(fd.Name).
				Value(valPtr).
				CharLimit(0)
		}
		return huh.NewInput().
			Title(fd.Name).
			Value(valPtr)

	case schema.IDRef:
		currentVal := art.GetString(fd.Name)
		valPtr := new(string)
		*valPtr = currentVal
		result.Fields[fd.Name] = valPtr

		desc := refHint(r, fd)
		return huh.NewInput().
			Title(fd.Name).
			Description(desc).
			Value(valPtr)

	case schema.IDRefList:
		currentList := art.GetStringList(fd.Name)
		valPtr := new(string)
		*valPtr = strings.Join(currentList, "\n")
		result.Lists[fd.Name] = valPtr

		desc := refHint(r, fd)
		return huh.NewText().
			Title(fd.Name+" (one per line)").
			Description(desc).
			Value(valPtr).
			CharLimit(0)

	case schema.StringList:
		currentList := art.GetStringList(fd.Name)
		valPtr := new(string)
		*valPtr = strings.Join(currentList, "\n")
		result.Lists[fd.Name] = valPtr
		return huh.NewText().
			Title(fd.Name+" (one per line)").
			Value(valPtr).
			CharLimit(0)
	}
	return nil
}

// isIdentityField returns true for short header fields shown in the identity group.
func isIdentityField(name string) bool {
	switch name {
	case "title", "status", "created", "updated":
		return true
	}
	return false
}

// isMetadataField returns true for auxiliary list fields like tags and owners.
func isMetadataField(name string) bool {
	switch name {
	case "tags", "owners", "aliases":
		return true
	}
	return false
}

// ApplyFormResult applies the form values back to the artifact.
func ApplyFormResult(art *model.Artifact, result *FormResult, r *repo.Repository) bool {
	changed := false

	for field, valPtr := range result.Fields {
		if field == "id" || field == "type" {
			continue
		}
		value := *valPtr
		oldValue := art.GetString(field)
		if value != oldValue {
			setFieldOnNode(art, field, value)
			changed = true
		}
	}

	for field, valPtr := range result.Lists {
		newItems := splitLines(*valPtr)
		oldItems := art.GetStringList(field)
		if !stringSliceEqual(newItems, oldItems) {
			setListFieldOnNode(art, field, newItems)
			changed = true
		}
	}

	return changed
}

func isLongField(name string) bool {
	switch name {
	case "outcome", "definition", "statement", "decision":
		return true
	}
	return false
}

// refHint builds a description string listing available artifact IDs
// for a reference field (#7).
func refHint(r *repo.Repository, fd schema.FieldDef) string {
	if len(fd.AllowedTargetTypes) == 0 {
		return ""
	}
	var ids []string
	for _, t := range fd.AllowedTargetTypes {
		for _, art := range r.ListByType(t) {
			ids = append(ids, art.ID)
		}
	}
	if len(ids) == 0 {
		return "(no matching artifacts)"
	}
	const maxShow = 8
	hint := "Available: " + strings.Join(ids[:min(len(ids), maxShow)], ", ")
	if len(ids) > maxShow {
		hint += "..."
	}
	return hint
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func splitLines(text string) []string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func setFieldOnNode(art *model.Artifact, field, value string) {
	parser.SetField(art, field, value)
}

func setListFieldOnNode(art *model.Artifact, field string, values []string) {
	parser.SetListField(art, field, values)
}
