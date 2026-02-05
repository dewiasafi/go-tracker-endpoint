package main

import (
	"bufio"
	"fmt"
	"gosearch-gogo/internal/tracer"
	"gosearch-gogo/internal/utils"
	"os"
	"time"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		root := ask(reader, "📂 Masukkan root directory (kosong = current dir):")
		if root == "" {
			root, _ = os.Getwd()
		}

		keyword := ask(reader, "🔎 Masukkan keyword pencarian:")
		if keyword == "" {
			fmt.Println("❌ Keyword tidak boleh kosong\n")
			continue
		}

		if !confirm(reader, fmt.Sprintf("Scan folder %s ?", root)) {
			fmt.Println("⏭️  Dibatalkan\n")
			continue
		}

		fmt.Println("\n🚀 Searching...\n")
		start := time.Now()
		apis, usages := tracer.TraceEndpoint(root, keyword)
		if len(apis) == 0 {
			fmt.Println("❌ Endpoint not found")
			return
		}

		utils.PrintTrace(keyword, apis, usages)
		csvFile := "assets/endpoint-trace.csv"
		if err := utils.SaveTraceCSV(csvFile, keyword, apis, usages); err != nil {
			fmt.Println("❌ Failed to save CSV:", err)
		} else {
			fmt.Println("✅ Saved to", csvFile)
		}
		if !confirm(reader, "\n🔁 Cari lagi?") {
			fmt.Println("👋 Bye")
			break
		}

		fmt.Println("\nDuration: ", time.Since(start))
	}

}
