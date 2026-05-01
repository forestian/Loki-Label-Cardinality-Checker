package report

import (
	"fmt"
	"strings"

	"loki-label-cardinality-checker/internal/rules"
)

type Summary struct {
	High   int `json:"high"`
	Medium int `json:"medium"`
	Low    int `json:"low"`
}

type Result struct {
	ScannedFiles int             `json:"scanned_files"`
	Summary      Summary         `json:"summary"`
	Findings     []rules.Finding `json:"findings"`
}

func NewResult(scannedFiles int, findings []rules.Finding) Result {
	result := Result{
		ScannedFiles: scannedFiles,
		Findings:     findings,
	}
	for _, finding := range findings {
		switch finding.Risk {
		case "high":
			result.Summary.High++
		case "medium":
			result.Summary.Medium++
		case "low":
			result.Summary.Low++
		}
	}
	return result
}

func ValidFormat(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "text", "json", "markdown":
		return true
	default:
		return false
	}
}

func Render(result Result, format string) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "text":
		return RenderText(result), nil
	case "json":
		return RenderJSON(result)
	case "markdown":
		return RenderMarkdown(result), nil
	default:
		return nil, fmt.Errorf("unsupported output format: %s", format)
	}
}
