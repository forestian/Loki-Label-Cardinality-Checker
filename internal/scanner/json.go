package scanner

import (
	"encoding/json"
	"strings"

	"loki-label-cardinality-checker/internal/rules"
)

func scanJSON(path string, content []byte, detected string) []rules.Finding {
	var decoded any
	if err := json.Unmarshal(content, &decoded); err != nil {
		return nil
	}
	collector := rules.NewCollector()
	scanJSONValue(path, content, detected, decoded, nil, collector)
	return collector.Findings
}

func scanJSONValue(path string, content []byte, detected string, value any, ancestors []string, collector *rules.Collector) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			lowerKey := strings.ToLower(key)
			if lowerKey == "target_label" {
				if label, ok := child.(string); ok {
					addLabelFinding(collector, path, estimatedLine(content, label), detected, label)
				}
			}
			if lowerKey == "expression" {
				if expression, ok := child.(string); ok {
					collector.AddAll(rules.NamedRegexGroupFindings(path, estimatedLine(content, expression), detected, expression))
				}
			}
			if jsonLabelContext(ancestors, lowerKey) {
				addLabelFinding(collector, path, estimatedLine(content, key), detected, key)
			}
			next := append(ancestors, lowerKey)
			scanJSONValue(path, content, detected, child, next, collector)
		}
	case []any:
		for _, child := range typed {
			scanJSONValue(path, content, detected, child, ancestors, collector)
		}
	case string:
		line := estimatedLine(content, typed)
		collector.AddAll(rules.NamedRegexGroupFindings(path, line, detected, typed))
	}
}

func jsonLabelContext(ancestors []string, key string) bool {
	if key == "labels" || key == "expressions" {
		return false
	}
	for _, ancestor := range ancestors {
		switch ancestor {
		case "labels", "expressions", "relabel_configs", "pipeline_stages", "static_configs":
			return true
		}
	}
	return false
}
