package rules

import (
	"fmt"
	"sort"
)

type Finding struct {
	File        string `json:"file"`
	Line        int    `json:"line"`
	Component   string `json:"component"`
	Risk        string `json:"risk"`
	RuleID      string `json:"rule_id"`
	Title       string `json:"title"`
	Evidence    string `json:"evidence"`
	Explanation string `json:"explanation"`
	Suggestion  string `json:"suggestion"`
}

func (f Finding) GetRisk() string {
	return f.Risk
}

type Collector struct {
	Findings []Finding
	seen     map[string]struct{}
}

func NewCollector() *Collector {
	return &Collector{seen: map[string]struct{}{}}
}

func (c *Collector) Add(f Finding) {
	key := fmt.Sprintf("%s:%d:%s:%s:%s", f.File, f.Line, f.Component, f.RuleID, f.Evidence)
	if _, ok := c.seen[key]; ok {
		return
	}
	c.seen[key] = struct{}{}
	c.Findings = append(c.Findings, f)
}

func (c *Collector) AddAll(findings []Finding) {
	for _, finding := range findings {
		c.Add(finding)
	}
}

func Sort(findings []Finding) {
	riskRank := map[string]int{"high": 0, "medium": 1, "low": 2, "none": 3}
	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if riskRank[a.Risk] != riskRank[b.Risk] {
			return riskRank[a.Risk] < riskRank[b.Risk]
		}
		return a.RuleID < b.RuleID
	})
}
