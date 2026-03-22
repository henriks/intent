package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/parser"
)

// Repository is the top-level handle for an intent repository.
type Repository struct {
	// Root is the path to the intent/ directory.
	Root  string
	Index *Index

	// ScanFindings holds issues encountered during scanning.
	ScanFindings []model.Finding
}

// Open scans the intent directory at root and builds the index.
func Open(root string) (*Repository, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("opening intent repository: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", root)
	}

	r := &Repository{Root: root}
	if err := r.Reload(); err != nil {
		return nil, err
	}
	return r, nil
}

// Reload re-scans the directory and rebuilds the index.
func (r *Repository) Reload() error {
	artifacts, scanFindings := Scan(r.Root)
	r.ScanFindings = scanFindings

	idx := NewIndex()
	buildFindings := idx.Build(artifacts)
	r.ScanFindings = append(r.ScanFindings, buildFindings...)
	r.Index = idx

	return nil
}

// FindRoot searches from startDir upward for a directory named ".intent"
// that contains artifact files. Returns the path to the .intent/ directory.
func FindRoot(startDir string) (string, error) {
	dir := startDir
	for {
		candidate := filepath.Join(dir, ".intent")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("no .intent/ directory found from %s", startDir)
}

// EnsureRoot is like FindRoot but creates the .intent/ directory in startDir
// if one isn't found in any ancestor.
func EnsureRoot(startDir string) (string, error) {
	root, err := FindRoot(startDir)
	if err == nil {
		return root, nil
	}
	root = filepath.Join(startDir, ".intent")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", fmt.Errorf("creating .intent directory: %w", err)
	}
	return root, nil
}

// WriteArtifact atomically writes an artifact back to its file.
func (r *Repository) WriteArtifact(art *model.Artifact) error {
	content, err := parser.Serialize(art)
	if err != nil {
		return err
	}
	return AtomicWrite(art.FilePath, []byte(content))
}

// CreateFeatureDir creates the directory structure for a new feature.
func (r *Repository) CreateFeatureDir(featureID string) (string, error) {
	featureDir := filepath.Join(r.Root, "features", featureID)
	if err := os.MkdirAll(filepath.Join(featureDir, "scenarios"), 0o755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(featureDir, "notes"), 0o755); err != nil {
		return "", err
	}
	return featureDir, nil
}

// RenameID renames an artifact ID across the entire repository.
// Returns the list of files that were modified.
func (r *Repository) RenameID(oldID, newID string) ([]string, error) {
	art, ok := r.Index.ByID[oldID]
	if !ok {
		return nil, fmt.Errorf("artifact %q not found", oldID)
	}

	// Collect all files that need updating.
	type pendingChange struct {
		art     *model.Artifact
		content string
	}
	var changes []pendingChange

	// Update the artifact's own ID.
	parser.SetField(art, "id", newID)
	content, err := parser.Serialize(art)
	if err != nil {
		return nil, fmt.Errorf("serializing %s: %w", oldID, err)
	}
	changes = append(changes, pendingChange{art: art, content: content})

	// Update all artifacts that reference the old ID.
	for _, ref := range r.Index.Backlinks[oldID] {
		refArt, ok := r.Index.ByID[ref.SourceID]
		if !ok || refArt.ID == newID { // skip self (already updated)
			continue
		}
		if parser.RenameReference(refArt, oldID, newID) {
			c, err := parser.Serialize(refArt)
			if err != nil {
				return nil, fmt.Errorf("serializing %s: %w", refArt.ID, err)
			}
			changes = append(changes, pendingChange{art: refArt, content: c})
		}
	}

	// Atomic write: write all temp files first, then rename.
	var changedFiles []string
	var tempFiles []string
	for _, ch := range changes {
		tmpPath := ch.art.FilePath + ".tmp"
		if err := os.WriteFile(tmpPath, []byte(ch.content), 0o644); err != nil {
			// Cleanup temp files on failure.
			for _, tf := range tempFiles {
				os.Remove(tf)
			}
			return nil, fmt.Errorf("writing temp file for %s: %w", ch.art.ID, err)
		}
		tempFiles = append(tempFiles, tmpPath)
	}

	// Commit: rename all temp files to targets.
	for i, ch := range changes {
		if err := os.Rename(tempFiles[i], ch.art.FilePath); err != nil {
			return changedFiles, fmt.Errorf("renaming temp file for %s: %w", ch.art.ID, err)
		}
		changedFiles = append(changedFiles, ch.art.FilePath)
	}

	// Optionally rename the file itself if it contains the old ID.
	if strings.Contains(filepath.Base(art.FilePath), oldID) {
		newPath := filepath.Join(filepath.Dir(art.FilePath),
			strings.Replace(filepath.Base(art.FilePath), oldID, newID, 1))
		if err := os.Rename(art.FilePath, newPath); err == nil {
			art.FilePath = newPath
			changedFiles = append(changedFiles, newPath)
		}
	}

	return changedFiles, nil
}
