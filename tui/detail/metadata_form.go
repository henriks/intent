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
func BuildMetadataForm(art *model.Artifact, r *repo.Repository) (*huh.Form, *FormResult) {
	result := &FormResult{
		Fields: make(map[string]*string),
		Lists:  make(map[string]*string),
	}

	fields := schema.ForType(art.Type)
	var formFields []huh.Field

	for _, fd := range fields {
		// Skip 'id' and 'type' — these should not be casually edited.
		if fd.Name == "id" || fd.Name == "type" {
			continue
		}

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
			formFields = append(formFields, huh.NewSelect[string]().
				Title(fd.Name).
				Options(options...).
				Value(valPtr))

		case schema.Scalar, schema.IDRef:
			currentVal := art.GetString(fd.Name)
			valPtr := new(string)
			*valPtr = currentVal
			result.Fields[fd.Name] = valPtr

			// Use Text for longer fields, Input for short ones.
			if isLongField(fd.Name) {
				formFields = append(formFields, huh.NewText().
					Title(fd.Name).
					Value(valPtr).
					CharLimit(0))
			} else {
				formFields = append(formFields, huh.NewInput().
					Title(fd.Name).
					Value(valPtr))
			}

		case schema.StringList, schema.IDRefList:
			currentList := art.GetStringList(fd.Name)
			valPtr := new(string)
			*valPtr = strings.Join(currentList, "\n")
			result.Lists[fd.Name] = valPtr
			formFields = append(formFields, huh.NewText().
				Title(fd.Name+" (one per line)").
				Value(valPtr).
				CharLimit(0))
		}
	}

	// Split into groups of ~4 fields for usability.
	var groups []*huh.Group
	for i := 0; i < len(formFields); i += 4 {
		end := i + 4
		if end > len(formFields) {
			end = len(formFields)
		}
		groups = append(groups, huh.NewGroup(formFields[i:end]...))
	}

	form := huh.NewForm(groups...).WithShowHelp(true).WithShowErrors(true)
	return form, result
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
