package report

import (
	"bytes"
	"fmt"
	"strings"
)

func RenderText(result Result) []byte {
	var buf bytes.Buffer
	fmt.Fprintln(&buf, "Loki Label Cardinality Checker")
	fmt.Fprintln(&buf)
	fmt.Fprintf(&buf, "Scanned files: %d\n", result.ScannedFiles)
	fmt.Fprintf(&buf, "Findings: %d\n", len(result.Findings))
	fmt.Fprintln(&buf)
	fmt.Fprintln(&buf, "Summary:")
	fmt.Fprintf(&buf, "- High risk: %d\n", result.Summary.High)
	fmt.Fprintf(&buf, "- Medium risk: %d\n", result.Summary.Medium)
	fmt.Fprintf(&buf, "- Low risk: %d\n", result.Summary.Low)
	fmt.Fprintln(&buf)
	fmt.Fprintln(&buf, "Findings:")
	fmt.Fprintln(&buf)

	if len(result.Findings) == 0 {
		fmt.Fprintln(&buf, "No medium or high risk label findings found.")
		return buf.Bytes()
	}

	for i, finding := range result.Findings {
		if i > 0 {
			fmt.Fprintln(&buf)
		}
		fmt.Fprintf(&buf, "[%s] %s\n", strings.ToUpper(finding.Risk), finding.Title)
		fmt.Fprintf(&buf, "File: %s:%d\n", finding.File, finding.Line)
		fmt.Fprintf(&buf, "Rule: %s\n", finding.RuleID)
		fmt.Fprintf(&buf, "Evidence: %s\n", finding.Evidence)
		fmt.Fprintln(&buf)
		fmt.Fprintln(&buf, "Explanation:")
		fmt.Fprintln(&buf, finding.Explanation)
		fmt.Fprintln(&buf)
		fmt.Fprintln(&buf, "Suggestion:")
		fmt.Fprintln(&buf, finding.Suggestion)
	}
	return buf.Bytes()
}
