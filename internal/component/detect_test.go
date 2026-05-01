package component

import "testing"

func TestDetectComponent(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		content  string
		expected string
	}{
		{name: "promtail filename", path: "promtail.yaml", content: "", expected: Promtail},
		{name: "promtail content", path: "config.yaml", content: "pipeline_stages: []", expected: Promtail},
		{name: "alloy extension", path: "config.alloy", content: "", expected: Alloy},
		{name: "alloy content", path: "config.txt", content: `loki.process "x" {}`, expected: Alloy},
		{name: "loki limits", path: "loki.yaml", content: "limits_config:\n  ingestion_rate_mb: 4", expected: Loki},
		{name: "generic", path: "config.yaml", content: "server: {}", expected: Generic},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Detect(tt.path, []byte(tt.content), Auto)
			if got != tt.expected {
				t.Fatalf("Detect() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestDetectHonorsExplicitComponent(t *testing.T) {
	got := Detect("config.alloy", []byte(`loki.process "x" {}`), Generic)
	if got != Generic {
		t.Fatalf("Detect() = %q, want %q", got, Generic)
	}
}
