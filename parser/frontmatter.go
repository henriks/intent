package parser

import (
	"errors"
	"strings"
)

var (
	ErrNoFrontMatter    = errors.New("no YAML front matter found")
	ErrUnclosedFrontMatter = errors.New("unclosed YAML front matter (missing closing ---)")
)

// SplitFrontMatter splits a Markdown file with YAML front matter into
// the raw YAML string and the remaining Markdown body.
//
// Front matter must begin at the very start of the file with a line
// that is exactly "---" (possibly with trailing whitespace) and end
// with a subsequent "---" line.
func SplitFrontMatter(content string) (yaml string, body string, err error) {
	lines := strings.SplitAfter(content, "\n")

	// First line must be the opening ---
	if len(lines) == 0 || strings.TrimSpace(stripLineEnding(lines[0])) != "---" {
		return "", "", ErrNoFrontMatter
	}

	// Find the closing ---
	closeIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(stripLineEnding(lines[i])) == "---" {
			closeIdx = i
			break
		}
	}

	if closeIdx == -1 {
		return "", "", ErrUnclosedFrontMatter
	}

	// YAML is everything between the two --- lines (exclusive).
	yamlLines := lines[1:closeIdx]
	yaml = strings.Join(yamlLines, "")

	// Body is everything after the closing --- line.
	bodyLines := lines[closeIdx+1:]
	body = strings.Join(bodyLines, "")

	// Trim a single leading newline from body if present, since files
	// conventionally have a blank line after the closing ---.
	if strings.HasPrefix(body, "\n") {
		body = body[1:]
	}

	return yaml, body, nil
}

func stripLineEnding(s string) string {
	s = strings.TrimRight(s, "\n")
	s = strings.TrimRight(s, "\r")
	return s
}
