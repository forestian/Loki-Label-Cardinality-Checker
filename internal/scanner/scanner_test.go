package scanner

import (
	"os"
	"path/filepath"
	"testing"

	"loki-label-cardinality-checker/internal/rules"
)

func TestPromtailYAMLLabelsStageDetection(t *testing.T) {
	content := []byte(`
scrape_configs:
  - job_name: test
    pipeline_stages:
      - labels:
          request_id:
          pod:
`)
	findings := scanContent("promtail.yaml", content, "promtail")
	assertFinding(t, findings, "request_id", "high")
	assertFinding(t, findings, "pod", "medium")
}

func TestPromtailJSONStageDetection(t *testing.T) {
	content := []byte(`
scrape_configs:
  - job_name: test
    pipeline_stages:
      - json:
          expressions:
            user_id: user_id
            level: level
`)
	findings := scanContent("promtail.yaml", content, "promtail")
	assertFinding(t, findings, "user_id", "high")
	assertNoFinding(t, findings, "level")
}

func TestRegexNamedGroupDetectionInScanner(t *testing.T) {
	content := []byte(`
pipeline_stages:
  - regex:
      expression: '.*trace_id=(?P<trace_id>[a-zA-Z0-9-]+).*'
`)
	findings := scanContent("promtail.yaml", content, "promtail")
	assertFinding(t, findings, "trace_id", "high")
}

func TestAlloyStageLabelsDetection(t *testing.T) {
	content := []byte(`
loki.process "app" {
  stage.labels {
    values = {
      request_id = ""
      pod = ""
    }
  }
}
`)
	findings := scanContent("config.alloy", content, "alloy")
	assertFinding(t, findings, "request_id", "high")
	assertFinding(t, findings, "pod", "medium")
}

func TestTextScanning(t *testing.T) {
	content := []byte(`expression = ".*user_id=(?P<user_id>.*)"`)
	findings := scanContent("config.river", content, "generic")
	assertFinding(t, findings, "user_id", "high")
}

func TestDirectoryRecursiveScanning(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "nested")
	if err := os.Mkdir(nested, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "good.txt"), []byte("ignored"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "promtail.yaml"), []byte(`
pipeline_stages:
  - labels:
      request_id:
`), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(Options{Dir: dir, Component: "auto"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ScannedFiles != 1 {
		t.Fatalf("scanned files = %d, want 1", result.ScannedFiles)
	}
	assertFinding(t, result.Findings, "request_id", "high")
}

func assertFinding(t *testing.T, findings []rules.Finding, evidence string, risk string) {
	t.Helper()
	for _, finding := range findings {
		if finding.Evidence == evidence && finding.Risk == risk {
			return
		}
	}
	t.Fatalf("missing finding evidence=%q risk=%q in %#v", evidence, risk, findings)
}

func assertNoFinding(t *testing.T, findings []rules.Finding, evidence string) {
	t.Helper()
	for _, finding := range findings {
		if finding.Evidence == evidence {
			t.Fatalf("unexpected finding evidence=%q in %#v", evidence, findings)
		}
	}
}
