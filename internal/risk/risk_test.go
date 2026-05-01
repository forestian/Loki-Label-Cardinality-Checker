package risk

import "testing"

type testFinding struct {
	risk string
}

func (f testFinding) GetRisk() string {
	return f.risk
}

func TestFailOnRiskBehavior(t *testing.T) {
	findings := []testFinding{{risk: "low"}, {risk: "medium"}, {risk: "high"}}

	tests := []struct {
		threshold string
		want      bool
	}{
		{threshold: "none", want: false},
		{threshold: "low", want: true},
		{threshold: "medium", want: true},
		{threshold: "high", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.threshold, func(t *testing.T) {
			if got := ShouldFail(findings, tt.threshold); got != tt.want {
				t.Fatalf("ShouldFail() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFailOnRiskThreshold(t *testing.T) {
	findings := []testFinding{{risk: "medium"}}
	if ShouldFail(findings, "high") {
		t.Fatal("medium finding should not fail high threshold")
	}
	if !ShouldFail(findings, "medium") {
		t.Fatal("medium finding should fail medium threshold")
	}
}
