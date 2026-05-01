package report

import (
	"encoding/json"
	"strings"
	"testing"

	"loki-label-cardinality-checker/internal/rules"
)

func TestJSONReportGeneration(t *testing.T) {
	result := NewResult(1, []rules.Finding{
		{File: "promtail.yaml", Line: 10, Risk: "high", RuleID: "high-cardinality-request-id", Evidence: "request_id"},
	})

	out, err := Render(result, "json")
	if err != nil {
		t.Fatal(err)
	}

	var decoded Result
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ScannedFiles != 1 {
		t.Fatalf("scanned_files = %d, want 1", decoded.ScannedFiles)
	}
	if decoded.Summary.High != 1 {
		t.Fatalf("high summary = %d, want 1", decoded.Summary.High)
	}
}

func TestMarkdownReportGeneration(t *testing.T) {
	result := NewResult(1, []rules.Finding{
		{
			File:        "promtail.yaml",
			Line:        10,
			Risk:        "medium",
			RuleID:      "medium-cardinality-pod-name",
			Evidence:    "pod",
			Explanation: "Pod names can become high-cardinality.",
			Suggestion:  "Prefer service labels.",
		},
	})

	out, err := Render(result, "markdown")
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	for _, want := range []string{
		"# Loki Label Cardinality Checker",
		"| Medium | 1 |",
		"### MEDIUM / medium-cardinality-pod-name",
		"**Evidence:** `pod`",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("markdown missing %q:\n%s", want, text)
		}
	}
}
