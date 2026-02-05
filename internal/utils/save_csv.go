package utils

import (
	"encoding/csv"
	"gosearch-gogo/internal/model"
	"os"
	"strings"
)

func SaveTraceCSV(filename string, endpoint string, apis []model.ApiDef, usages []model.Usage) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// tulis header
	writer.Write([]string{"Endpoint", "Function", "Defined At", "Used In"})

	for _, api := range apis {
		usedFiles := []string{}
		for _, u := range usages {
			if u.Function == api.Function {
				usedFiles = append(usedFiles, cleanPath(u.File))
			}
		}
		if len(usedFiles) == 0 {
			usedFiles = append(usedFiles, "(not used)")
		}

		// tulis per row
		writer.Write([]string{
			endpoint,
			api.Function,
			cleanPath(api.File),
			strings.Join(usedFiles, "; "), // kalau multiple usage, pisah pakai ;
		})
	}

	return nil
}
