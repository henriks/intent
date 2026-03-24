package parser

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/hsaksela/intent/model"
	"gopkg.in/yaml.v3"
)

// ParseFile parses a Markdown file with YAML front matter into an Artifact.
// The filePath is stored on the artifact but is not used for reading — the
// content is provided directly.
func ParseFile(content string, filePath string) (*model.Artifact, error) {
	yamlStr, body, err := SplitFrontMatter(content)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", filePath, err)
	}

	// Parse YAML into a yaml.Node tree for round-trip preservation.
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(yamlStr), &doc); err != nil {
		return nil, fmt.Errorf("parsing YAML in %s: %w", filePath, err)
	}

	// The top-level node from Unmarshal is a Document node; the actual
	// mapping is its first child.
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil, fmt.Errorf("parsing %s: expected YAML document with mapping", filePath)
	}
	mapping := doc.Content[0]
	if mapping.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("parsing %s: front matter must be a YAML mapping", filePath)
	}

	// Extract into a flat map for easy access.
	metadata := NodeToMap(mapping)

	art := &model.Artifact{
		FilePath:       filePath,
		RawFrontMatter: mapping,
		Metadata:       metadata,
		Body:           body,
	}

	// Populate core fields from metadata.
	if v, ok := metadata["id"].(string); ok {
		art.ID = v
	}
	if v, ok := metadata["type"].(string); ok {
		art.Type = model.ArtifactType(v)
	}
	if v, ok := metadata["title"].(string); ok {
		art.Title = v
	}
	if v, ok := metadata["status"].(string); ok {
		art.Status = model.Status(v)
	}

	return art, nil
}

// NodeToMap converts a yaml.MappingNode into map[string]any.
// Nested mappings become nested maps; sequences become []any.
func NodeToMap(node *yaml.Node) map[string]any {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	m := make(map[string]any, len(node.Content)/2)
	for i := 0; i+1 < len(node.Content); i += 2 {
		key := node.Content[i]
		val := node.Content[i+1]
		m[key.Value] = nodeToValue(val)
	}
	return m
}

// nodeToValue converts a yaml.Node into a Go value.
func nodeToValue(node *yaml.Node) any {
	switch node.Kind {
	case yaml.ScalarNode:
		return node.Value
	case yaml.SequenceNode:
		seq := make([]any, 0, len(node.Content))
		for _, child := range node.Content {
			seq = append(seq, nodeToValue(child))
		}
		return seq
	case yaml.MappingNode:
		return NodeToMap(node)
	default:
		return node.Value
	}
}

// SetField updates a single scalar field in the artifact's YAML node tree.
// If the field does not exist, it is appended.
func SetField(art *model.Artifact, field string, value string) {
	mapping := art.RawFrontMatter
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == field {
			mapping.Content[i+1] = &yaml.Node{
				Kind:  yaml.ScalarNode,
				Value: value,
				Tag:   "!!str",
			}
			art.Metadata[field] = value
			updateCoreField(art, field, value)
			return
		}
	}
	// Field not found — append it.
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: field, Tag: "!!str"},
		&yaml.Node{Kind: yaml.ScalarNode, Value: value, Tag: "!!str"},
	)
	art.Metadata[field] = value
	updateCoreField(art, field, value)
}

// SetListField updates a list field in the artifact's YAML node tree.
func SetListField(art *model.Artifact, field string, values []string) {
	seqNode := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, v := range values {
		seqNode.Content = append(seqNode.Content, &yaml.Node{
			Kind:  yaml.ScalarNode,
			Value: v,
			Tag:   "!!str",
		})
	}

	mapping := art.RawFrontMatter
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == field {
			mapping.Content[i+1] = seqNode
			art.Metadata[field] = stringsToAny(values)
			return
		}
	}
	// Field not found — append it.
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: field, Tag: "!!str"},
		seqNode,
	)
	art.Metadata[field] = stringsToAny(values)
}

// AddItem appends a value to a list field.
func AddItem(art *model.Artifact, field string, value string) {
	mapping := art.RawFrontMatter
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == field {
			valNode := mapping.Content[i+1]
			if valNode.Kind == yaml.SequenceNode {
				valNode.Content = append(valNode.Content, &yaml.Node{
					Kind:  yaml.ScalarNode,
					Value: value,
					Tag:   "!!str",
				})
				// Update metadata.
				existing := art.GetStringList(field)
				art.Metadata[field] = stringsToAny(append(existing, value))
				return
			}
		}
	}
	// Field not found — create it as a new sequence.
	SetListField(art, field, []string{value})
}

// RemoveItem removes a value from a list field.
func RemoveItem(art *model.Artifact, field string, value string) {
	mapping := art.RawFrontMatter
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == field {
			valNode := mapping.Content[i+1]
			if valNode.Kind == yaml.SequenceNode {
				newContent := make([]*yaml.Node, 0, len(valNode.Content))
				for _, child := range valNode.Content {
					if child.Value != value {
						newContent = append(newContent, child)
					}
				}
				valNode.Content = newContent
				// Update metadata.
				existing := art.GetStringList(field)
				filtered := make([]string, 0, len(existing))
				for _, v := range existing {
					if v != value {
						filtered = append(filtered, v)
					}
				}
				art.Metadata[field] = stringsToAny(filtered)
				return
			}
		}
	}
}

func updateCoreField(art *model.Artifact, field string, value string) {
	switch field {
	case "id":
		art.ID = value
	case "type":
		art.Type = model.ArtifactType(value)
	case "title":
		art.Title = value
	case "status":
		art.Status = model.Status(value)
	}
}

func stringsToAny(ss []string) []any {
	result := make([]any, len(ss))
	for i, s := range ss {
		result[i] = s
	}
	return result
}

// RenameReference replaces all occurrences of oldID with newID in reference
// fields throughout an artifact's YAML node tree.
func RenameReference(art *model.Artifact, oldID, newID string) bool {
	changed := false
	mapping := art.RawFrontMatter
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		valNode := mapping.Content[i+1]
		switch valNode.Kind {
		case yaml.ScalarNode:
			if valNode.Value == oldID {
				valNode.Value = newID
				changed = true
			}
		case yaml.SequenceNode:
			for _, child := range valNode.Content {
				if child.Kind == yaml.ScalarNode && child.Value == oldID {
					child.Value = newID
					changed = true
				}
			}
		}
	}
	if changed {
		art.Metadata = NodeToMap(mapping)
		// Re-populate core fields.
		if v, ok := art.Metadata["id"].(string); ok {
			art.ID = v
		}
		if v, ok := art.Metadata["type"].(string); ok {
			art.Type = model.ArtifactType(v)
		}
		if v, ok := art.Metadata["title"].(string); ok {
			art.Title = v
		}
		if v, ok := art.Metadata["status"].(string); ok {
			art.Status = model.Status(v)
		}
	}
	return changed
}

// Serialize renders an artifact back to its Markdown+front-matter form.
func Serialize(art *model.Artifact) (string, error) {
	var buf bytes.Buffer

	buf.WriteString("---\n")

	normalizeNodeForSerialize(art.RawFrontMatter)

	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(art.RawFrontMatter); err != nil {
		return "", fmt.Errorf("serializing YAML for %s: %w", art.ID, err)
	}
	enc.Close()

	buf.WriteString("---\n")

	if art.Body != "" {
		body := art.Body
		if !strings.HasPrefix(body, "\n") {
			buf.WriteString("\n")
		}
		buf.WriteString(body)
	}

	return buf.String(), nil
}

func normalizeNodeForSerialize(node *yaml.Node) {
	if node == nil {
		return
	}
	if node.Kind == yaml.SequenceNode {
		node.Style &^= yaml.FlowStyle
	}
	for _, child := range node.Content {
		normalizeNodeForSerialize(child)
	}
}
