package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/parser"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var newCmd = &cobra.Command{
	Use:   "new <type>",
	Short: "Create a new artifact",
	Long:  "Create a new artifact of the given type (feature, concept, scenario, note, invariant).",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()
		artType := model.ArtifactType(args[0])

		if !model.ValidArtifactTypes[artType] {
			exitError(ExitInvalidInput, "unknown artifact type %q", artType)
		}

		id, _ := cmd.Flags().GetString("id")
		title, _ := cmd.Flags().GetString("title")
		featureID, _ := cmd.Flags().GetString("feature")

		if id == "" {
			exitError(ExitInvalidInput, "--id is required")
		}
		if title == "" {
			exitError(ExitInvalidInput, "--title is required")
		}
		if r.GetByID(id) != nil {
			exitError(ExitInvalidInput, "artifact %q already exists", id)
		}

		// Require --feature for scenario and note types.
		if (artType == model.TypeScenario || artType == model.TypeNote) && featureID == "" {
			exitError(ExitInvalidInput, "--feature is required for %s artifacts", artType)
		}

		// Build the YAML mapping node.
		mapping := &yaml.Node{Kind: yaml.MappingNode}
		addScalarField(mapping, "id", id)
		addScalarField(mapping, "type", string(artType))
		addScalarField(mapping, "title", title)
		addScalarField(mapping, "status", "draft")
		addScalarField(mapping, "created", time.Now().Format("2006-01-02"))

		// Type-specific fields.
		switch artType {
		case model.TypeFeature:
			addScalarField(mapping, "outcome", "")
		case model.TypeConcept:
			addScalarField(mapping, "definition", "")
		case model.TypeScenario:
			addScalarField(mapping, "feature", featureID)
			addEmptyList(mapping, "given")
			addEmptyList(mapping, "when")
			addEmptyList(mapping, "then")
		case model.TypeNote:
			addScalarField(mapping, "feature", featureID)
			addScalarField(mapping, "decision", "")
		case model.TypeInvariant:
			addScalarField(mapping, "statement", "")
		}

		art := &model.Artifact{
			ID:             id,
			Type:           artType,
			Title:          title,
			Status:         model.StatusDraft,
			RawFrontMatter: mapping,
			Metadata:       parser.NodeToMap(mapping),
			Body:           "",
		}

		// Determine file path.
		var filePath string
		var dirCreated bool
		switch artType {
		case model.TypeFeature:
			dir, err := r.CreateFeatureDir(id)
			if err != nil {
				exitError(ExitMutationError, "creating feature directory: %v", err)
			}
			filePath = filepath.Join(dir, "feature.md")
			dirCreated = true
		case model.TypeScenario:
			featureArt := r.GetByID(featureID)
			if featureArt == nil {
				exitError(ExitInvalidInput, "feature %q not found", featureID)
			}
			dir := filepath.Join(filepath.Dir(featureArt.FilePath), "scenarios")
			os.MkdirAll(dir, 0o755)
			filePath = filepath.Join(dir, id+".md")
		case model.TypeNote:
			featureArt := r.GetByID(featureID)
			if featureArt == nil {
				exitError(ExitInvalidInput, "feature %q not found", featureID)
			}
			dir := filepath.Join(filepath.Dir(featureArt.FilePath), "notes")
			os.MkdirAll(dir, 0o755)
			filePath = filepath.Join(dir, id+".md")
		case model.TypeConcept:
			dir := filepath.Join(r.Root, "concepts")
			os.MkdirAll(dir, 0o755)
			filePath = filepath.Join(dir, id+".md")
		case model.TypeInvariant:
			dir := filepath.Join(r.Root, "invariants")
			os.MkdirAll(dir, 0o755)
			filePath = filepath.Join(dir, id+".md")
		}

		art.FilePath = filePath
		content, err := parser.Serialize(art)
		if err != nil {
			exitError(ExitMutationError, "serializing artifact: %v", err)
		}

		if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
			exitError(ExitMutationError, "writing file: %v", err)
		}

		relPath, _ := filepath.Rel(r.Root, filePath)
		audit := recordMutationAudit(cmd, r, "new", []string{id}, []string{filePath}, map[string]any{
			"type": artType,
			"path": relPath,
		})

		if flagJSON {
			printJSON(envelope("new", map[string]any{
				"id":          id,
				"type":        artType,
				"path":        relPath,
				"dir_created": dirCreated,
				"audit":       audit,
			}))
			return
		}

		fmt.Printf("Created %s %s at %s\n", artType, id, relPath)
	},
}

func addScalarField(mapping *yaml.Node, key, value string) {
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key, Tag: "!!str"},
		&yaml.Node{Kind: yaml.ScalarNode, Value: value, Tag: "!!str"},
	)
}

func addEmptyList(mapping *yaml.Node, key string) {
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key, Tag: "!!str"},
		&yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"},
	)
}

func init() {
	newCmd.Flags().String("id", "", "artifact ID")
	newCmd.Flags().String("title", "", "artifact title")
	newCmd.Flags().String("feature", "", "parent feature ID (for scenario/note)")
	attachMutationAuditFlags(newCmd)
	rootCmd.AddCommand(newCmd)
}
