package detail

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
)

func TestRenderMarkdownBody_RendersMarkdown(t *testing.T) {
	out := renderMarkdownBody("# Heading\n\n- item one\n- item two\n", 40)
	plain := ansi.Strip(out)

	if strings.Contains(plain, "# Heading") {
		t.Fatalf("expected heading marker to be rendered away, got %q", plain)
	}
	if !strings.Contains(plain, "Heading") {
		t.Fatalf("expected heading text in rendered output, got %q", plain)
	}
	if strings.Contains(plain, "- item one") {
		t.Fatalf("expected list markdown markers to be rendered away, got %q", plain)
	}
	if !strings.Contains(plain, "item one") || !strings.Contains(plain, "item two") {
		t.Fatalf("expected list items in rendered output, got %q", plain)
	}
}

func TestRenderArtifact_IncludesRenderedMarkdownBody(t *testing.T) {
	r := openTestRepo(t)
	art := &model.Artifact{
		ID:     "CON-test",
		Type:   model.TypeConcept,
		Title:  "Test concept",
		Status: model.StatusActive,
		Metadata: map[string]any{
			"id":         "CON-test",
			"type":       "concept",
			"title":      "Test concept",
			"status":     "active",
			"definition": "Short definition",
		},
		Body: "# Body heading\n\n- one\n",
	}

	m := New(r, 60, 20)
	m.SetArtifact(art)
	rendered := ansi.Strip(m.renderArtifact())

	if strings.Contains(rendered, "# Body heading") {
		t.Fatalf("expected rendered artifact body without raw markdown heading marker, got %q", rendered)
	}
	if !strings.Contains(rendered, "Body heading") {
		t.Fatalf("expected rendered artifact body heading text, got %q", rendered)
	}
}

func TestApplyExternalBodyEdit_PersistsChanges(t *testing.T) {
	root := t.TempDir()
	if err := copyDir("../../testdata/valid_repo/.intent", filepath.Join(root, ".intent")); err != nil {
		t.Fatalf("copyDir: %v", err)
	}

	r, err := repo.Open(filepath.Join(root, ".intent"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	art := r.GetByID("CON-checkout-session")
	if art == nil {
		t.Fatal("CON-checkout-session not found")
	}

	tmp, err := os.CreateTemp("", "intent-body-test-*.md")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	path := tmp.Name()
	newBody := "# Updated concept body\n\nExtra details.\n"
	if _, err := tmp.WriteString(newBody); err != nil {
		t.Fatalf("WriteString: %v", err)
	}
	if err := tmp.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	changed, err := applyExternalBodyEdit(art, r, path, nil)
	if err != nil {
		t.Fatalf("applyExternalBodyEdit: %v", err)
	}
	if !changed {
		t.Fatal("expected body edit to report changes")
	}
	if art.Body != newBody {
		t.Fatalf("expected artifact body to be updated, got %q", art.Body)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected temp file to be removed, stat err=%v", err)
	}

	data, err := os.ReadFile(art.FilePath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(data), newBody) {
		t.Fatalf("expected persisted file to contain new body, got %q", string(data))
	}
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
}
