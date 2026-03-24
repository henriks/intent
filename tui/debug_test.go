package tui

import (
	"strings"
	"testing"

	"github.com/hsaksela/intent/repo"
)

func TestRenderDebugSnapshot(t *testing.T) {
	r, err := repo.Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	out, err := RenderDebugSnapshot(r, DebugOptions{
		Width:         80,
		Height:        24,
		AnnotateLines: true,
	})
	if err != nil {
		t.Fatalf("RenderDebugSnapshot: %v", err)
	}

	if out == "" {
		t.Fatal("expected non-empty debug snapshot")
	}
	if !strings.Contains(out, "01|") {
		t.Fatalf("expected annotated lines in output, got %q", out)
	}
}

func TestRenderDebugSnapshot_WithKeys(t *testing.T) {
	r, err := repo.Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	out, err := RenderDebugSnapshot(r, DebugOptions{
		Width:    80,
		Height:   24,
		Keys:     []string{"down", "down", "enter"},
		KeepANSI: false,
	})
	if err != nil {
		t.Fatalf("RenderDebugSnapshot: %v", err)
	}

	if !strings.Contains(out, "Checkout session") {
		t.Fatalf("expected snapshot to include selected concept detail, got %q", out)
	}
}

func TestRenderDebugSnapshot_DoesNotWrapTreeLabelsAcrossLines(t *testing.T) {
	r, err := repo.Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	out, err := RenderDebugSnapshot(r, DebugOptions{
		Width:    80,
		Height:   24,
		KeepANSI: false,
	})
	if err != nil {
		t.Fatalf("RenderDebugSnapshot: %v", err)
	}

	if !strings.Contains(out, "CON-checkout-\u2026") {
		t.Fatalf("expected ellipsized tree label in snapshot, got %q", out)
	}
	if strings.Contains(out, "│se…") || strings.Contains(out, "│att…") || strings.Contains(out, "│r…") {
		t.Fatalf("expected tree labels to remain on one line, got %q", out)
	}
}
