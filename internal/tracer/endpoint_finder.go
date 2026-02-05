package tracer

import (
	"gosearch-gogo/internal/analyzer"
	"gosearch-gogo/internal/model"
	"gosearch-gogo/internal/walker"
	"io/fs"
)

func findEndPointDefinitions(root, endpoint string) []model.ApiDef {
	var results []model.ApiDef

	walker.WalkProject(root, func(path string, _ fs.FileInfo) error {
		if !analyzer.IsTargetFile(path) {
			return nil
		}

		matches, _ := analyzer.AnalyzeFile(path, endpoint)

		for _, m := range matches {
			results = append(results, model.ApiDef{
				Endpoint: endpoint,
				Function: m.Function,
				File:     m.File,
			})
		}
		return nil
	})

	return results
}
