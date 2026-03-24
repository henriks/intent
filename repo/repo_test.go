package repo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hsaksela/intent/model"
)

func TestOpen_ValidRepo(t *testing.T) {
	r, err := Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	// Should have 6 artifacts total.
	if got := len(r.Index.ByID); got != 6 {
		t.Errorf("expected 6 artifacts, got %d", got)
		for id := range r.Index.ByID {
			t.Logf("  - %s", id)
		}
	}

	// Check specific artifacts exist.
	for _, id := range []string{
		"FEAT-checkout-retry",
		"SCN-retry-after-timeout",
		"NOTE-checkout-retry-ledger-choice",
		"CON-payment-attempt",
		"CON-checkout-session",
		"INV-payment-atomicity",
	} {
		if _, ok := r.Index.ByID[id]; !ok {
			t.Errorf("expected artifact %s in index", id)
		}
	}

	// Check forward refs from FEAT-checkout-retry.
	featRefs := r.Index.ForwardRefs["FEAT-checkout-retry"]
	if len(featRefs) == 0 {
		t.Error("expected forward refs from FEAT-checkout-retry")
	}

	// Check backlinks to CON-payment-attempt.
	conBacklinks := r.Index.Backlinks["CON-payment-attempt"]
	if len(conBacklinks) < 2 {
		t.Errorf("expected at least 2 backlinks to CON-payment-attempt, got %d", len(conBacklinks))
	}
}

func TestSearch(t *testing.T) {
	r, err := Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	results := r.Search("payment")
	if len(results) == 0 {
		t.Error("expected search results for 'payment'")
	}
}

func TestNeighborhood(t *testing.T) {
	r, err := Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	neighbors := r.Neighborhood("FEAT-checkout-retry", 1)
	if len(neighbors) < 4 {
		t.Errorf("expected at least 4 neighbors, got %d", len(neighbors))
		for _, n := range neighbors {
			t.Logf("  - %s", n.ID)
		}
	}
}

func TestListByType(t *testing.T) {
	r, err := Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	concepts := r.ListByType(model.TypeConcept)
	if len(concepts) != 2 {
		t.Errorf("expected 2 concepts, got %d", len(concepts))
	}
}

func TestRefsFrom(t *testing.T) {
	r, err := Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	refs := r.RefsFrom("SCN-retry-after-timeout")
	// Should have refs to FEAT-checkout-retry (feature) and CON-payment-attempt (touches).
	if len(refs) < 2 {
		t.Errorf("expected at least 2 refs from SCN-retry-after-timeout, got %d", len(refs))
	}
}

func TestBacklinksTo(t *testing.T) {
	r, err := Open("../testdata/valid_repo/.intent")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	backlinks := r.BacklinksTo("FEAT-checkout-retry")
	// Should have backlinks from SCN, NOTE, INV.
	if len(backlinks) < 3 {
		t.Errorf("expected at least 3 backlinks to FEAT-checkout-retry, got %d", len(backlinks))
	}
}

func TestRewriteAll_NormalizesSerializedFiles(t *testing.T) {
	root := t.TempDir()
	intentRoot := filepath.Join(root, ".intent")
	if err := copyDir("../testdata/valid_repo/.intent", intentRoot); err != nil {
		t.Fatalf("copyDir: %v", err)
	}

	featurePath := filepath.Join(intentRoot, "features", "FEAT-checkout-retry", "feature.md")
	data, err := os.ReadFile(featurePath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	updated := strings.Replace(string(data),
		"touches:\n  - CON-payment-attempt\n  - CON-checkout-session\n",
		"touches: [CON-payment-attempt, CON-checkout-session]\n",
		1,
	)
	if err := os.WriteFile(featurePath, []byte(updated), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	r, err := Open(intentRoot)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	candidates, err := r.RewriteCandidates()
	if err != nil {
		t.Fatalf("RewriteCandidates: %v", err)
	}
	if len(candidates) == 0 {
		t.Fatal("expected rewrite candidate for flow-style YAML list")
	}

	changed, err := r.RewriteAll()
	if err != nil {
		t.Fatalf("RewriteAll: %v", err)
	}
	if len(changed) == 0 {
		t.Fatal("expected RewriteAll to rewrite at least one artifact")
	}

	normalized, err := os.ReadFile(featurePath)
	if err != nil {
		t.Fatalf("ReadFile normalized: %v", err)
	}
	if strings.Contains(string(normalized), "touches: [") {
		t.Fatalf("expected block-style YAML list after rewrite, got:\n%s", string(normalized))
	}
	if !strings.Contains(string(normalized), "touches:\n  - CON-payment-attempt\n  - CON-checkout-session\n") {
		t.Fatalf("expected normalized list after rewrite, got:\n%s", string(normalized))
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
