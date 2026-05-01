package report

import (
	"bytes"
	"fmt"
	"strings"
)

func RenderMarkdown(result Result) []byte {
	var buf bytes.Buffer
	fmt.Fprintln(&buf, "# Loki Label Cardinality Checker")
	fmt.Fprintln(&buf)
	fmt.Fprintln(&buf, "## Summary")
	fmt.Fprintln(&buf)
	fmt.Fprintf(&buf, "Scanned files: `%d`\n\n", result.ScannedFiles)
	fmt.Fprintln(&buf, "| Risk | Count |")
	fmt.Fprintln(&buf, "|---|---:|")
	fmt.Fprintf(&buf, "| High | %d |\n", result.Summary.High)
	fmt.Fprintf(&buf, "| Medium | %d |\n", result.Summary.Medium)
	fmt.Fprintf(&buf, "| Low | %d |\n", result.Summary.Low)
	fmt.Fprintln(&buf)
	fmt.Fprintln(&buf, "## Findings")
	fmt.Fprintln(&buf)

	if len(result.Findings) == 0 {
		fmt.Fprintln(&buf, "No medium or high risk label findings found.")
		return buf.Bytes()
	}

	for _, finding := range result.Findings {
		fmt.Fprintf(&buf, "### %s / %s\n\n", strings.ToUpper(finding.Risk), finding.RuleID)
		fmt.Fprintf(&buf, "**File:** `%s:%d`  \n", finding.File, finding.Line)
		fmt.Fprintf(&buf, "**Evidence:** `%s`\n\n", finding.Evidence)
		fmt.Fprintln(&buf, finding.Explanation)
		fmt.Fprintln(&buf)
		fmt.Fprintf(&buf, "**Suggestion:** %s\n\n", finding.Suggestion)
	}
	return buf.Bytes()
}
