package tree

import (
	"strings"
	"testing"

	"github.com/hsaksela/intent/model"
)

func TestRenderNode_TruncationHidesBadgeBehindEllipsis(t *testing.T) {
	m := Model{width: 24, height: 10}
	node := &TreeNode{
		Label:      "SCN-this-is-a-very-long-scenario-id",
		ArtifactID: "SCN-this-is-a-very-long-scenario-id",
		Type:       model.TypeScenario,
		Depth:      2,
	}

	line := m.renderNode(node, false)
	plain := stripANSI(line)

	if strings.Contains(plain, "[scn]") {
		t.Fatalf("expected truncated line to hide scenario badge, got %q", plain)
	}
	if !strings.Contains(plain, "…") {
		t.Fatalf("expected truncated line to contain ellipsis, got %q", plain)
	}
	if len([]rune(plain)) != m.width {
		t.Fatalf("expected rendered width %d, got %d in %q", m.width, len([]rune(plain)), plain)
	}
}

func TestRenderNode_TruncationDoesNotOverflowRenderedLabel(t *testing.T) {
	m := Model{width: 17, height: 10}
	node := &TreeNode{
		Label:      "SCN-checkout-retry-timeout",
		ArtifactID: "SCN-checkout-retry-timeout",
		Type:       model.TypeScenario,
		Depth:      1,
	}

	line := m.renderNode(node, false)
	plain := stripANSI(line)

	if strings.Contains(plain, "\n") {
		t.Fatalf("expected single-line render, got %q", plain)
	}
	if len([]rune(plain)) != m.width {
		t.Fatalf("expected rendered width %d, got %d in %q", m.width, len([]rune(plain)), plain)
	}
	if !strings.HasSuffix(strings.TrimRight(plain, " "), "…") {
		t.Fatalf("expected rendered label to end with ellipsis, got %q", plain)
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			i++
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
