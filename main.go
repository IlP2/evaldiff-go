package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usage = "usage: evaldiff base.json new.json [--threshold 0.02]"

var errHelp = errors.New("help requested")

type options struct {
	basePath  string
	newPath   string
	threshold float64
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, usage)
		return 2
	}
	base, err := loadRun(opts.basePath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	next, err := loadRun(opts.newPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	report, err := compareRuns(base, next, opts.threshold)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	writeReport(stdout, report)
	if report.Summary.Regressions > 0 {
		return 1
	}
	return 0
}

func parseArgs(args []string) (options, error) {
	opts := options{threshold: 0.02}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return opts, errHelp
		case arg == "--threshold" || arg == "-threshold":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("missing value for %s", arg)
			}
			i++
			v, err := strconv.ParseFloat(args[i], 64)
			if err != nil {
				return opts, fmt.Errorf("invalid threshold %q: %w", args[i], err)
			}
			opts.threshold = v
		case strings.HasPrefix(arg, "--threshold="):
			raw := strings.TrimPrefix(arg, "--threshold=")
			v, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return opts, fmt.Errorf("invalid threshold %q: %w", raw, err)
			}
			opts.threshold = v
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 2 {
		return opts, fmt.Errorf("expected base and new run paths")
	}
	opts.basePath = positional[0]
	opts.newPath = positional[1]
	if opts.threshold < 0 {
		return opts, fmt.Errorf("threshold must be non-negative")
	}
	return opts, nil
}

func writeReport(w io.Writer, report Report) {
	fmt.Fprintf(w, "base=%s new=%s threshold=%.4f", report.BaseRun, report.NewRun, report.Threshold)
	fmt.Fprintln(w)
	for _, c := range report.Changes {
		fmt.Fprintf(w, "%s %s base=%.4f new=%.4f delta=%+.4f passed=%t->%t",
			strings.ToUpper(c.Kind), c.ID, c.BaseScore, c.NewScore, c.Delta, c.BasePassed, c.NewPassed)
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "compared=%d regressions=%d improvements=%d unchanged=%d",
		report.Summary.Compared, report.Summary.Regressions, report.Summary.Improvements, report.Summary.Unchanged)
	fmt.Fprintln(w)
}
