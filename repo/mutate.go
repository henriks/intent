package repo

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"

	"github.com/hsaksela/intent/parser"
)

// AtomicWrite writes data to path atomically by writing to a temp file
// first and then renaming. The temp file is created in the same directory
// to ensure it's on the same filesystem.
func AtomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".intent-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}

	return os.Rename(tmpName, path)
}

// RewriteCandidates returns artifact files whose current serialized form differs
// from the bytes currently on disk.
func (r *Repository) RewriteCandidates() ([]string, error) {
	type candidate struct {
		path string
	}

	arts := r.Index.AllArtifacts()
	sort.Slice(arts, func(i, j int) bool {
		return arts[i].FilePath < arts[j].FilePath
	})

	var changed []string
	for _, art := range arts {
		serialized, err := parser.Serialize(art)
		if err != nil {
			return nil, err
		}
		current, err := os.ReadFile(art.FilePath)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(current, []byte(serialized)) {
			changed = append(changed, art.FilePath)
		}
	}

	return changed, nil
}

// RewriteAll rewrites all parsed artifacts whose normalized serialized form
// differs from the bytes currently on disk.
func (r *Repository) RewriteAll() ([]string, error) {
	changed, err := r.RewriteCandidates()
	if err != nil {
		return nil, err
	}
	for _, path := range changed {
		art := r.Index.ByPath[path]
		if art == nil {
			return nil, os.ErrNotExist
		}
		if err := r.WriteArtifact(art); err != nil {
			return nil, err
		}
	}
	if len(changed) > 0 {
		if err := r.Reload(); err != nil {
			return changed, err
		}
	}
	return changed, nil
}

// ArtifactIDsForPaths maps changed file paths back to artifact IDs when known.
func (r *Repository) ArtifactIDsForPaths(paths []string) []string {
	ids := make([]string, 0, len(paths))
	for _, path := range paths {
		if art := r.Index.ByPath[path]; art != nil {
			ids = append(ids, art.ID)
		}
	}
	sort.Strings(ids)
	return ids
}
