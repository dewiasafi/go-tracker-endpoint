package main

import (
	"bufio"
	"fmt"
	"strings"
)

func ask(reader *bufio.Reader, label string) string {
	fmt.Printf("%s\n> ", label)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func confirm(reader *bufio.Reader, label string) bool {
	fmt.Printf("%s (y/n) ", label)
	ans, _ := reader.ReadString('\n')
	ans = strings.ToLower(strings.TrimSpace(ans))

	return ans == "y" || ans == "yes"
}
