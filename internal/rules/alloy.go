package rules

func AlloyLabelFinding(file string, line int, label string) (Finding, bool) {
	return NewLabelFinding(file, line, "alloy", label)
}
