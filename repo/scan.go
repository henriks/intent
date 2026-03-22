package repo

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/hsaksela/intent/model"
	"github.com/hsaksela/intent/parser"
)

// Scan walks the intent directory and parses all .md files into artifacts.
// Files that fail to parse are recorded as findings rather than stopping
// the scan.
func Scan(intentRoot string) ([]*model.Artifact, []model.Finding) {
	var artifacts []*model.Artifact
	var findings []model.Finding

	filepath.WalkDir(intentRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			findings = append(findings, model.Finding{
				Severity: model.SeverityError,
				Code:     "scan_error",
				Path:     path,
				Message:  err.Error(),
			})
			return nil
		}

		if d.IsDir() {
			return nil
		}

		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			findings = append(findings, model.Finding{
				Severity: model.SeverityError,
				Code:     "read_error",
				Path:     path,
				Message:  err.Error(),
			})
			return nil
		}

		art, err := parser.ParseFile(string(data), path)
		if err != nil {
			findings = append(findings, model.Finding{
				Severity: model.SeverityError,
				Code:     "parse_error",
				Path:     path,
				Message:  err.Error(),
			})
			return nil
		}

		artifacts = append(artifacts, art)
		return nil
	})

	return artifacts, findings
}
