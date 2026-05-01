package scanner

import "strings"

func containsAnyFold(value string, needles ...string) bool {
	value = strings.ToLower(value)
	for _, needle := range needles {
		if strings.Contains(value, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func countChar(value string, char rune) int {
	count := 0
	for _, current := range value {
		if current == char {
			count++
		}
	}
	return count
}

func estimatedLine(content []byte, token string) int {
	if token == "" {
		return 1
	}
	lines := strings.Split(string(content), "\n")
	quoted := `"` + token + `"`
	for i, line := range lines {
		if strings.Contains(line, quoted) || strings.Contains(line, token) {
			return i + 1
		}
	}
	return 1
}
