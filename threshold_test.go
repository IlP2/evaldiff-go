package main

import "testing"

func TestCompareRunsZeroThresholdIgnoresScoreOnlyChanges(t *testing.T) {
	base := Run{RunID: "base", Cases: []Case{{ID: "ssh-config-parse", Passed: true, Score: 0.80}}}
	next := Run{RunID: "next", Cases: []Case{{ID: "ssh-config-parse", Passed: true, Score: 0.70}}}
	report, err := compareRuns(base, next, 0)
	if err != nil {
		t.Fatal(err)
	}
	if report.Summary.Regressions != 0 {
		t.Fatalf("expected no regressions, got %d", report.Summary.Regressions)
	}
	if report.Summary.Unchanged != 1 {
		t.Fatalf("expected one unchanged case, got %d", report.Summary.Unchanged)
	}
}
