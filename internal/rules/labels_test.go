package rules

import "testing"

func TestHighCardinalityLabelDetection(t *testing.T) {
	finding, ok := NewLabelFinding("promtail.yaml", 10, "promtail", "request_id")
	if !ok {
		t.Fatal("expected request_id finding")
	}
	if finding.Risk != "high" {
		t.Fatalf("risk = %q, want high", finding.Risk)
	}
	if finding.RuleID != "high-cardinality-request-id" {
		t.Fatalf("rule id = %q", finding.RuleID)
	}
}

func TestMediumRiskPodDetection(t *testing.T) {
	finding, ok := NewLabelFinding("promtail.yaml", 10, "promtail", "pod")
	if !ok {
		t.Fatal("expected pod finding")
	}
	if finding.Risk != "medium" {
		t.Fatalf("risk = %q, want medium", finding.Risk)
	}
	if finding.RuleID != "medium-cardinality-pod-name" {
		t.Fatalf("rule id = %q", finding.RuleID)
	}
}

func TestLowRiskLabelsAreNotReportedByDefault(t *testing.T) {
	if _, ok := NewLabelFinding("promtail.yaml", 10, "promtail", "service"); ok {
		t.Fatal("did not expect low-risk service finding by default")
	}
}

func TestInternalPromtailLabelsAreIgnored(t *testing.T) {
	if _, ok := NewLabelFinding("promtail.yaml", 10, "promtail", "__path__"); ok {
		t.Fatal("did not expect __path__ finding")
	}
}

func TestNamedRegexGroupDetection(t *testing.T) {
	findings := NamedRegexGroupFindings("config.yaml", 4, "promtail", `.*request_id=(?P<request_id>[a-z]+).*`)
	if len(findings) != 1 {
		t.Fatalf("findings = %d, want 1", len(findings))
	}
	if findings[0].Evidence != "request_id" {
		t.Fatalf("evidence = %q", findings[0].Evidence)
	}
}
