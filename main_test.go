package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgsAllowsTrailingThreshold(t *testing.T) {
	opts, err := parseArgs([]string{"base.json", "new.json", "--threshold", "0.05"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.threshold != 0.05 || opts.basePath != "base.json" || opts.newPath != "new.json" {
		t.Fatalf("unexpected options: %+v", opts)
	}
}

func TestRunReturnsOneOnRegression(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "base.json")
	newPath := filepath.Join(dir, "new.json")
	base := `{"run_id":"b","cases":[{"id":"ssh-config-parse","passed":true,"score":0.9}]}`
	next := `{"run_id":"n","cases":[{"id":"ssh-config-parse","passed":false,"score":0.1}]}`
	if err := os.WriteFile(basePath, []byte(base), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newPath, []byte(next), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{basePath, newPath, "--threshold", "0.02"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "REGRESSION ssh-config-parse") {
		t.Fatalf("missing regression line: %s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "regressions=1") {
		t.Fatalf("missing summary: %s", stdout.String())
	}
}
