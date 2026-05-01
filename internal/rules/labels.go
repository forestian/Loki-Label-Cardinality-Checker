package rules

import (
	"fmt"
	"regexp"
	"strings"

	"loki-label-cardinality-checker/internal/risk"
)

type LabelRule struct {
	Name        string
	Risk        risk.RiskLevel
	RuleID      string
	Title       string
	Explanation string
	Suggestion  string
}

var labelRisks = map[string]risk.RiskLevel{
	"request_id":        risk.RiskHigh,
	"req_id":            risk.RiskHigh,
	"correlation_id":    risk.RiskHigh,
	"trace_id":          risk.RiskHigh,
	"span_id":           risk.RiskHigh,
	"session_id":        risk.RiskHigh,
	"user_id":           risk.RiskHigh,
	"username":          risk.RiskHigh,
	"email":             risk.RiskHigh,
	"client_ip":         risk.RiskHigh,
	"ip":                risk.RiskHigh,
	"remote_addr":       risk.RiskHigh,
	"path":              risk.RiskHigh,
	"url":               risk.RiskHigh,
	"uri":               risk.RiskHigh,
	"full_path":         risk.RiskHigh,
	"query":             risk.RiskHigh,
	"query_string":      risk.RiskHigh,
	"container_id":      risk.RiskHigh,
	"pod_uid":           risk.RiskHigh,
	"pod_template_hash": risk.RiskHigh,
	"pod":               risk.RiskMedium,
	"pod_name":          risk.RiskMedium,
	"container":         risk.RiskMedium,
	"instance":          risk.RiskMedium,
	"host":              risk.RiskMedium,
	"hostname":          risk.RiskMedium,
	"node":              risk.RiskMedium,
	"filename":          risk.RiskMedium,
	"file":              risk.RiskMedium,
	"stream":            risk.RiskMedium,
	"endpoint":          risk.RiskMedium,
	"service":           risk.RiskLow,
	"app":               risk.RiskLow,
	"namespace":         risk.RiskLow,
	"cluster":           risk.RiskLow,
	"environment":       risk.RiskLow,
	"env":               risk.RiskLow,
	"team":              risk.RiskLow,
	"job":               risk.RiskLow,
	"level":             risk.RiskLow,
	"severity":          risk.RiskLow,
}

var unsafeToken = regexp.MustCompile(`[^a-z0-9_]+`)

func NormalizeLabel(label string) string {
	label = strings.Trim(label, ` "'`)
	label = strings.TrimPrefix(label, "$.")
	label = strings.ToLower(label)
	label = strings.ReplaceAll(label, "-", "_")
	label = unsafeToken.ReplaceAllString(label, "_")
	label = strings.Trim(label, "_")
	return label
}

func RuleForLabel(label string) (LabelRule, bool) {
	normalized := NormalizeLabel(label)
	level, ok := labelRisks[normalized]
	if !ok {
		return LabelRule{}, false
	}

	rule := LabelRule{
		Name:  normalized,
		Risk:  level,
		Title: fmt.Sprintf("%s used as Loki label", normalized),
	}

	switch {
	case isRequestLike(normalized):
		rule.RuleID = "high-cardinality-" + strings.ReplaceAll(normalized, "_", "-")
		rule.Explanation = fmt.Sprintf("%s is usually unique per request or trace. Using it as a Loki label can create very high cardinality.", normalized)
		rule.Suggestion = fmt.Sprintf("Keep %s in the log body or structured metadata. Use LogQL filters instead of labels for request-level lookup.", normalized)
	case isUserLike(normalized):
		rule.RuleID = "high-cardinality-user-identifier"
		rule.Explanation = fmt.Sprintf("%s can vary across many users and should not be promoted to a Loki label.", normalized)
		rule.Suggestion = "Keep user, session, and account identifiers as log fields. Search with LogQL filters when needed."
	case isIPLike(normalized):
		rule.RuleID = "high-cardinality-ip-address"
		rule.Explanation = fmt.Sprintf("%s can produce many distinct values, especially for public traffic or NAT-heavy environments.", normalized)
		rule.Suggestion = "Keep IP addresses in the log body or structured metadata unless you have a bounded, low-cardinality use case."
	case isPathLike(normalized):
		rule.RuleID = "high-cardinality-url-path"
		rule.Explanation = fmt.Sprintf("%s often contains IDs, query strings, or full URLs. Using it as a label can create very high cardinality.", normalized)
		rule.Suggestion = "Avoid full path or full URL labels. Prefer route templates such as /api/users/{id}, if available, and keep the full value in the log body."
	case isContainerIdentifier(normalized):
		rule.RuleID = "high-cardinality-" + strings.ReplaceAll(normalized, "_", "-")
		rule.Explanation = fmt.Sprintf("%s changes across pods, restarts, or rollouts and can create unstable label sets.", normalized)
		rule.Suggestion = "Avoid pod UID and container ID labels. Prefer namespace, app, service, job, and cluster labels."
	case normalized == "pod" || normalized == "pod_name":
		rule.RuleID = "medium-cardinality-pod-name"
		rule.Explanation = "Pod names can become high-cardinality in clusters with frequent rollouts or autoscaling."
		rule.Suggestion = "Prefer namespace, app, service, job, and cluster labels. Use pod labels only when necessary."
	case level == risk.RiskMedium:
		rule.RuleID = "medium-cardinality-" + strings.ReplaceAll(normalized, "_", "-")
		rule.Explanation = fmt.Sprintf("%s may be acceptable in some environments, but it can grow quickly with fleet size, churn, or file fan-out.", normalized)
		rule.Suggestion = "Use this label only when it has bounded, stable cardinality. Prefer cluster, namespace, app, service, job, environment, team, level, and severity."
	default:
		rule.RuleID = "low-cardinality-" + strings.ReplaceAll(normalized, "_", "-")
		rule.Explanation = fmt.Sprintf("%s is usually a safe, stable Loki label when values are bounded.", normalized)
		rule.Suggestion = "Keep label values low-cardinality and stable."
	}

	return rule, true
}

func NewLabelFinding(file string, line int, component string, label string) (Finding, bool) {
	if IgnoredLabel(label) {
		return Finding{}, false
	}
	rule, ok := RuleForLabel(label)
	if !ok || rule.Risk == risk.RiskLow || rule.Risk == risk.RiskNone {
		return Finding{}, false
	}
	return Finding{
		File:        file,
		Line:        line,
		Component:   component,
		Risk:        string(rule.Risk),
		RuleID:      rule.RuleID,
		Title:       rule.Title,
		Evidence:    rule.Name,
		Explanation: rule.Explanation,
		Suggestion:  rule.Suggestion,
	}, true
}

func IgnoredLabel(label string) bool {
	label = strings.TrimSpace(strings.ToLower(label))
	if strings.HasPrefix(label, "__") && strings.HasSuffix(label, "__") {
		return true
	}
	if strings.HasPrefix(label, "__meta_") {
		return true
	}
	return false
}

func isRequestLike(label string) bool {
	switch label {
	case "request_id", "req_id", "correlation_id", "trace_id", "span_id", "session_id":
		return true
	default:
		return false
	}
}

func isUserLike(label string) bool {
	switch label {
	case "user_id", "username", "email":
		return true
	default:
		return false
	}
}

func isIPLike(label string) bool {
	switch label {
	case "client_ip", "ip", "remote_addr":
		return true
	default:
		return false
	}
}

func isPathLike(label string) bool {
	switch label {
	case "path", "url", "uri", "full_path", "query", "query_string":
		return true
	default:
		return false
	}
}

func isContainerIdentifier(label string) bool {
	switch label {
	case "container_id", "pod_uid", "pod_template_hash":
		return true
	default:
		return false
	}
}
