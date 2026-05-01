package scanner

import (
	"regexp"
	"strings"

	"loki-label-cardinality-checker/internal/rules"
)

var (
	assignmentPattern  = regexp.MustCompile(`^\s*"?([A-Za-z_][A-Za-z0-9_-]*)"?\s*[:=]`)
	targetLabelPattern = regexp.MustCompile(`\btarget_label\b\s*[:=]\s*"?([A-Za-z_][A-Za-z0-9_-]*)"?`)
	sourceLabelPattern = regexp.MustCompile(`\b(__meta_[A-Za-z0-9_]*|[A-Za-z_][A-Za-z0-9_-]*)\b`)
)

func scanText(path string, content []byte, detected string) []rules.Finding {
	lines := strings.Split(string(content), "\n")
	collector := rules.NewCollector()
	inLabelContext := false
	contextDepth := 0

	for i, line := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)

		collector.AddAll(rules.NamedRegexGroupFindings(path, lineNo, detected, line))

		if match := targetLabelPattern.FindStringSubmatch(trimmed); len(match) == 2 {
			addLabelFinding(collector, path, lineNo, detected, match[1])
		}

		if startsTextLabelContext(lower) {
			inLabelContext = true
			contextDepth = max(1, contextDepth+countChar(line, '{')-countChar(line, '}'))
			addInlineAssignments(path, detected, lineNo, line, collector)
		} else if inLabelContext {
			addInlineAssignments(path, detected, lineNo, line, collector)
			contextDepth += countChar(line, '{') - countChar(line, '}')
			if contextDepth <= 0 || trimmed == "" {
				inLabelContext = false
				contextDepth = 0
			}
		}

		if containsAnyFold(lower, "source_labels", "label_keys", "label_names") {
			for _, match := range sourceLabelPattern.FindAllStringSubmatch(trimmed, -1) {
				if len(match) == 2 {
					addLabelFinding(collector, path, lineNo, detected, match[1])
				}
			}
		}
	}

	return collector.Findings
}

func startsTextLabelContext(line string) bool {
	return containsAnyFold(line,
		"stage.labels",
		"stage.json",
		"labels = {",
		"labels={",
		"labels:",
		"expressions:",
		"values = {",
		"values={",
		"relabel_configs:",
		"discovery.relabel",
		"rule {",
	)
}

func addInlineAssignments(path string, detected string, lineNo int, line string, collector *rules.Collector) {
	if match := assignmentPattern.FindStringSubmatch(line); len(match) == 2 {
		addLabelFinding(collector, path, lineNo, detected, match[1])
	}
}
