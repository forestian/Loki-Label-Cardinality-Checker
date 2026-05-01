package component

import (
	"path/filepath"
	"strings"
)

const (
	Auto     = "auto"
	Promtail = "promtail"
	Alloy    = "alloy"
	Loki     = "loki"
	Generic  = "generic"
)

func Valid(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case Auto, Promtail, Alloy, Loki, Generic:
		return true
	default:
		return false
	}
}

func Detect(path string, content []byte, requested string) string {
	requested = strings.ToLower(strings.TrimSpace(requested))
	if requested != "" && requested != Auto {
		return requested
	}

	name := strings.ToLower(filepath.Base(path))
	ext := strings.ToLower(filepath.Ext(path))
	body := strings.ToLower(string(content))

	if ext == ".alloy" || ext == ".river" || strings.Contains(name, "alloy") || strings.Contains(body, "loki.process") {
		return Alloy
	}
	if strings.Contains(name, "promtail") || strings.Contains(body, "pipeline_stages") {
		return Promtail
	}
	if strings.Contains(name, "loki") && strings.Contains(body, "limits_config") {
		return Loki
	}
	return Generic
}
