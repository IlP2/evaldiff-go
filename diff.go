package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
)

type Run struct {
	RunID string `json:"run_id"`
	Cases []Case `json:"cases"`
}

type Case struct {
	ID     string  `json:"id"`
	Passed bool    `json:"passed"`
	Score  float64 `json:"score"`
}

type Change struct {
	ID         string
	Kind       string
	BaseScore  float64
	NewScore   float64
	Delta      float64
	BasePassed bool
	NewPassed  bool
}

type Summary struct {
	Compared     int
	Regressions  int
	Improvements int
	Unchanged    int
}

type Report struct {
	BaseRun   string
	NewRun    string
	Threshold float64
	Summary   Summary
	Changes   []Change
}

func loadRun(path string) (Run, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Run{}, fmt.Errorf("read %s: %w", path, err)
	}
	var run Run
	if err := json.Unmarshal(data, &run); err != nil {
		return Run{}, fmt.Errorf("decode %s: %w", path, err)
	}
	if err := run.validate(); err != nil {
		return Run{}, fmt.Errorf("validate %s: %w", path, err)
	}
	return run, nil
}

func (r Run) validate() error {
	if strings.TrimSpace(r.RunID) == "" {
		return fmt.Errorf("run_id is empty")
	}
	if len(r.Cases) == 0 {
		return fmt.Errorf("cases is empty")
	}
	seen := make(map[string]bool, len(r.Cases))
	for i, c := range r.Cases {
		if strings.TrimSpace(c.ID) == "" {
			return fmt.Errorf("case %d has empty id", i)
		}
		if seen[c.ID] {
			return fmt.Errorf("duplicate case id %q", c.ID)
		}
		seen[c.ID] = true
		if math.IsNaN(c.Score) || math.IsInf(c.Score, 0) {
			return fmt.Errorf("case %q has non-finite score", c.ID)
		}
	}
	return nil
}

func compareRuns(base, next Run, threshold float64) (Report, error) {
	if math.IsNaN(threshold) || math.IsInf(threshold, 0) || threshold < 0 {
		return Report{}, fmt.Errorf("threshold must be a non-negative finite number")
	}
	if err := base.validate(); err != nil {
		return Report{}, fmt.Errorf("base run: %w", err)
	}
	if err := next.validate(); err != nil {
		return Report{}, fmt.Errorf("new run: %w", err)
	}

	baseByID := make(map[string]Case, len(base.Cases))
	for _, c := range base.Cases {
		baseByID[c.ID] = c
	}

	report := Report{
		BaseRun:   base.RunID,
		NewRun:    next.RunID,
		Threshold: threshold,
	}
	seen := make(map[string]bool, len(next.Cases))
	for _, n := range next.Cases {
		b, ok := baseByID[n.ID]
		if !ok {
			return Report{}, fmt.Errorf("case %q is missing from base run", n.ID)
		}
		seen[n.ID] = true
		delta := n.Score - b.Score
		kind := "unchanged"
		switch {
		case b.Passed && !n.Passed:
			kind = "regression"
		case !b.Passed && n.Passed:
			kind = "improvement"
		case threshold > 0 && delta <= -threshold:
			kind = "regression"
		case threshold > 0 && delta >= threshold:
			kind = "improvement"
		}
		report.Summary.Compared++
		switch kind {
		case "regression":
			report.Summary.Regressions++
		case "improvement":
			report.Summary.Improvements++
		default:
			report.Summary.Unchanged++
		}
		if kind != "unchanged" {
			report.Changes = append(report.Changes, Change{
				ID:         n.ID,
				Kind:       kind,
				BaseScore:  b.Score,
				NewScore:   n.Score,
				Delta:      delta,
				BasePassed: b.Passed,
				NewPassed:  n.Passed,
			})
		}
	}
	if len(seen) != len(base.Cases) {
		return Report{}, fmt.Errorf("new run has %d cases but base run has %d", len(next.Cases), len(base.Cases))
	}
	return report, nil
}
