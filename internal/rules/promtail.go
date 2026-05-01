package rules

func PromtailLabelFinding(file string, line int, label string) (Finding, bool) {
	return NewLabelFinding(file, line, "promtail", label)
}
