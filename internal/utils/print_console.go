package utils

import (
	"fmt"
	"path/filepath"
	"strings"

	"gosearch-gogo/internal/model"
)

func PrintTrace(endpoint string, apis []model.ApiDef, usages []model.Usage) {
	fmt.Println("\n🔍 Endpoint Trace")
	fmt.Println("Endpoint:", endpoint)

	for _, api := range apis {
		fmt.Println("\nDefined at:")
		fmt.Printf("- %s\n", cleanPath(api.File))
		fmt.Printf("  Function: %s\n", api.Function)

		fmt.Println("\nUsed in:")
		found := false

		for _, u := range usages {
			if u.Function == api.Function {
				fmt.Printf("- %s\n", cleanPath(u.File))
				found = true
			}
		}

		if !found {
			fmt.Println("- (not used)")
		}
	}
}

// cleanPath: hapus "../" atau "..\" di awal path
func cleanPath(path string) string {
	// konsisten pakai slash /
	clean := filepath.ToSlash(path)

	// hapus semua ../ atau ./ di awal
	for strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "./") {
		clean = strings.TrimPrefix(clean, "../")
		clean = strings.TrimPrefix(clean, "./")
	}

	// hapus / awal kalau ada
	clean = strings.TrimPrefix(clean, "/")

	return clean
}
