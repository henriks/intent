package tree

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/repo"
)

// TreeNode represents a node in the intent artifact tree.
type TreeNode struct {
	Label      string
	ArtifactID string // empty for directory nodes
	Type       model.ArtifactType
	Path       string // file or directory path
	Children   []*TreeNode
	Expanded   bool
	Depth      int
	IsDir      bool
	Orphaned   bool // #16: .md file that failed to parse as an artifact
}

// BuildTree creates a tree from the repository's filesystem layout.
func BuildTree(r *repo.Repository) *TreeNode {
	root := &TreeNode{
		Label:    filepath.Base(r.Root),
		Path:     r.Root,
		IsDir:    true,
		Expanded: true,
		Depth:    0,
	}

	buildSubtree(root, r.Root, 0, r)
	return root
}

func buildSubtree(parent *TreeNode, dir string, depth int, r *repo.Repository) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	// Sort entries: directories first, then files.
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		fullPath := filepath.Join(dir, entry.Name())
		child := &TreeNode{
			Label: entry.Name(),
			Path:  fullPath,
			IsDir: entry.IsDir(),
			Depth: depth + 1,
		}

		if entry.IsDir() {
			child.Expanded = depth < 1 // auto-expand first two levels
			buildSubtree(child, fullPath, depth+1, r)
			if len(child.Children) > 0 { // only show non-empty dirs
				parent.Children = append(parent.Children, child)
			}
		} else if strings.HasSuffix(entry.Name(), ".md") {
			if art, ok := r.Index.ByPath[fullPath]; ok {
				child.ArtifactID = art.ID
				child.Type = art.Type
				child.Label = art.ID
			} else {
				child.Orphaned = true // #16: file not parsed as artifact
			}
			parent.Children = append(parent.Children, child)
		}
	}
}

// Flatten returns the currently-visible nodes in depth-first order
// (accounting for collapsed directories).
func Flatten(root *TreeNode) []*TreeNode {
	var result []*TreeNode
	flattenRecursive(root, &result)
	return result
}

func flattenRecursive(node *TreeNode, result *[]*TreeNode) {
	*result = append(*result, node)
	if node.IsDir && node.Expanded {
		for _, child := range node.Children {
			flattenRecursive(child, result)
		}
	}
}
