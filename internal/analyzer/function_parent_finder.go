package analyzer

import "strings"

const (
	exportConstPrefix = "export const "
	constPrefix       = "const "
)

func FindParentFunction(lines []string, from int) string {
	for i := from; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])

		if fn := checkNamedArrow(line, lines, i, from); fn != "" {
			return fn
		}

		if fn := checkClassicFunction(line); fn != "" {
			return fn
		}
	}
	return "global"
}

// ===== helpers =====

func checkNamedArrow(line string, lines []string, idx, from int) string {
	if !strings.HasPrefix(line, exportConstPrefix) && !strings.HasPrefix(line, constPrefix) {
		return ""
	}

	name := extractName(line)
	if name == "" {
		return ""
	}

	for j := idx; j <= from && j < len(lines); j++ {
		n := strings.TrimSpace(lines[j])
		if strings.Contains(n, "=>") {
			return name
		}
		if strings.Contains(n, ") => (") {
			break
		}
		if j != idx && (strings.HasPrefix(n, exportConstPrefix) || strings.HasPrefix(n, constPrefix)) {
			break
		}
	}
	return ""
}

func checkClassicFunction(line string) string {
	if !strings.HasPrefix(line, "function ") {
		return ""
	}
	parts := strings.Fields(line)
	if len(parts) > 1 {
		return parts[1]
	}
	return ""
}

func extractName(line string) string {
	line = strings.TrimPrefix(line, exportConstPrefix)
	line = strings.TrimPrefix(line, constPrefix)

	if idx := strings.Index(line, "="); idx != -1 {
		return strings.TrimSpace(line[:idx])
	}
	if idx := strings.Index(line, "("); idx != -1 {
		return strings.TrimSpace(line[:idx])
	}
	return strings.TrimSpace(line)
}
