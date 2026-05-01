package risk

import "strings"

type RiskLevel string

const (
	RiskNone   RiskLevel = "none"
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

var rank = map[RiskLevel]int{
	RiskNone:   0,
	RiskLow:    1,
	RiskMedium: 2,
	RiskHigh:   3,
}

type FindingRisk interface {
	GetRisk() string
}

func Parse(value string) RiskLevel {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(RiskLow):
		return RiskLow
	case string(RiskMedium):
		return RiskMedium
	case string(RiskHigh):
		return RiskHigh
	default:
		return RiskNone
	}
}

func ValidThreshold(value string) bool {
	switch Parse(value) {
	case RiskNone, RiskLow, RiskMedium, RiskHigh:
		return strings.ToLower(strings.TrimSpace(value)) == string(Parse(value))
	default:
		return false
	}
}

func AtLeast(actual RiskLevel, threshold RiskLevel) bool {
	if threshold == RiskNone {
		return false
	}
	return rank[actual] >= rank[threshold]
}

func ShouldFail[T FindingRisk](findings []T, threshold string) bool {
	riskThreshold := Parse(threshold)
	if riskThreshold == RiskNone {
		return false
	}
	for _, finding := range findings {
		if AtLeast(Parse(finding.GetRisk()), riskThreshold) {
			return true
		}
	}
	return false
}

func Display(level string) string {
	switch Parse(level) {
	case RiskHigh:
		return "High"
	case RiskMedium:
		return "Medium"
	case RiskLow:
		return "Low"
	default:
		return "None"
	}
}
