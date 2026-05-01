package rules

import "regexp"

var namedGroupPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\(\?P<([A-Za-z_][A-Za-z0-9_-]*)>`),
	regexp.MustCompile(`\(\?<([A-Za-z_][A-Za-z0-9_-]*)>`),
}

func NamedRegexGroupFindings(file string, line int, component string, text string) []Finding {
	var findings []Finding
	for _, pattern := range namedGroupPatterns {
		for _, match := range pattern.FindAllStringSubmatch(text, -1) {
			if len(match) < 2 {
				continue
			}
			if finding, ok := NewLabelFinding(file, line, component, match[1]); ok {
				findings = append(findings, finding)
			}
		}
	}
	return findings
}
