package tracer

import (
	"gosearch-gogo/internal/analyzer"
	"gosearch-gogo/internal/model"
	"gosearch-gogo/internal/walker"
	"io/fs"
	"os"
	"strings"
)

func findFunctionUsages(root string, apis []model.ApiDef) []model.Usage {
	var usages []model.Usage
	targets := map[string]bool{}

	for _, api := range apis {
		if api.Function != "global" {
			targets[api.Function] = true
		}
	}

	if len(targets) == 0 {
		return usages
	}

	walker.WalkProject(root, func(path string, _ fs.FileInfo) error {
		if !analyzer.IsTargetFile(path) {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		text := string(data)

		for fn := range targets {
			if strings.Contains(text, fn+"(") {
				usages = append(usages, model.Usage{
					Function: fn,
					File:     path,
				})
			}
		}
		return nil
	})

	return usages
}
