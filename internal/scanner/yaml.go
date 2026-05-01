package scanner

import (
	"strings"

	"gopkg.in/yaml.v3"
	"loki-label-cardinality-checker/internal/rules"
)

func scanYAML(path string, content []byte, detected string) []rules.Finding {
	var root yaml.Node
	if err := yaml.Unmarshal(content, &root); err != nil {
		return nil
	}
	collector := rules.NewCollector()
	scanYAMLNode(path, detected, &root, nil, collector)
	return collector.Findings
}

func scanYAMLNode(path string, detected string, node *yaml.Node, ancestors []string, collector *rules.Collector) {
	if node == nil {
		return
	}
	if node.Kind == yaml.DocumentNode {
		for _, child := range node.Content {
			scanYAMLNode(path, detected, child, ancestors, collector)
		}
		return
	}

	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			keyNode := node.Content[i]
			valueNode := node.Content[i+1]
			key := strings.ToLower(keyNode.Value)
			nextAncestors := append(ancestors, key)

			if key == "target_label" && valueNode.Kind == yaml.ScalarNode {
				addLabelFinding(collector, path, valueNode.Line, detected, valueNode.Value)
			}
			if key == "expression" && valueNode.Kind == yaml.ScalarNode {
				collector.AddAll(rules.NamedRegexGroupFindings(path, valueNode.Line, detected, valueNode.Value))
			}
			if yamlLabelContext(ancestors, key) {
				addLabelFinding(collector, path, keyNode.Line, detected, keyNode.Value)
			}
			if valueNode.Kind == yaml.ScalarNode && yamlValueCanContainLabel(ancestors, key) {
				addLabelFinding(collector, path, valueNode.Line, detected, valueNode.Value)
			}

			scanYAMLNode(path, detected, valueNode, nextAncestors, collector)
		}
	case yaml.SequenceNode:
		for _, child := range node.Content {
			scanYAMLNode(path, detected, child, ancestors, collector)
		}
	case yaml.ScalarNode:
		collector.AddAll(rules.NamedRegexGroupFindings(path, node.Line, detected, node.Value))
	}
}

func yamlLabelContext(ancestors []string, key string) bool {
	if key == "labels" || key == "expressions" {
		return false
	}
	for _, ancestor := range ancestors {
		switch ancestor {
		case "labels", "expressions":
			return true
		case "relabel_configs", "pipeline_stages", "static_configs":
			return true
		}
	}
	return false
}

func yamlValueCanContainLabel(ancestors []string, key string) bool {
	if key == "target_label" {
		return true
	}
	for _, ancestor := range ancestors {
		if ancestor == "source_labels" {
			return true
		}
	}
	return false
}

func addLabelFinding(collector *rules.Collector, path string, line int, detected string, label string) {
	if finding, ok := rules.NewLabelFinding(path, line, detected, label); ok {
		collector.Add(finding)
	}
}
