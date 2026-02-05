package analyzer

import (
	"gosearch-gogo/internal/model"
	"os"
	"path/filepath"
	"strings"
)

func IsTargetFile(path string) bool {
	ext := filepath.Ext(path)
	switch ext {
	case ".js", ".jsx", ".ts", ".tsx":
		return true
	default:
		return false
	}
}

func AnalyzeFile(path string, keyword string) ([]model.Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	var results []model.Result

	for i, line := range lines {
		clean := normalize(line)

		if strings.Contains(clean, keyword) {
			if strings.HasPrefix(strings.TrimSpace(line), "import") {
				continue
			}

			fn := FindParentFunction(lines, i)

			results = append(results, model.Result{
				File:     path,
				Line:     i + 1,
				Function: fn,
				LineText: strings.TrimSpace(line),
			})
		}
	}
	return results, nil
}

func normalize(s string) string {
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, "${", "")
	s = strings.ReplaceAll(s, "}", "")
	return s
}
