package main

import "testing"

func TestCompareRunsClassifiesChanges(t *testing.T) {
	base := Run{RunID: "base", Cases: []Case{
		{ID: "ssh-config-parse", Passed: true, Score: 0.90},
		{ID: "ssh-key-permissions", Passed: false, Score: 0.40},
		{ID: "ssh-host-alias", Passed: true, Score: 0.80},
	}}
	next := Run{RunID: "next", Cases: []Case{
		{ID: "ssh-config-parse", Passed: true, Score: 0.87},
		{ID: "ssh-key-permissions", Passed: true, Score: 0.41},
		{ID: "ssh-host-alias", Passed: true, Score: 0.801},
	}}
	report, err := compareRuns(base, next, 0.02)
	if err != nil {
		t.Fatal(err)
	}
	if report.Summary.Regressions != 1 || report.Summary.Improvements != 1 {
		t.Fatalf("unexpected summary: %+v", report.Summary)
	}
	if len(report.Changes) != 2 {
		t.Fatalf("expected 2 changes, got %d", len(report.Changes))
	}
	if report.Changes[0].ID != "ssh-config-parse" || report.Changes[0].Kind != "regression" {
		t.Fatalf("unexpected first change: %+v", report.Changes[0])
	}
}

func TestCompareRunsRejectsMismatchedSets(t *testing.T) {
	base := Run{RunID: "base", Cases: []Case{{ID: "ssh-config-parse", Passed: true, Score: 0.9}}}
	next := Run{RunID: "next", Cases: []Case{{ID: "ssh-key-permissions", Passed: true, Score: 0.8}}}
	if _, err := compareRuns(base, next, 0.02); err == nil {
		t.Fatal("expected mismatched case error")
	}
}

func TestCompareRunsRejectsNegativeThreshold(t *testing.T) {
	run := Run{RunID: "base", Cases: []Case{{ID: "ssh-config-parse", Passed: true, Score: 0.9}}}
	if _, err := compareRuns(run, run, -0.1); err == nil {
		t.Fatal("expected threshold error")
	}
}
