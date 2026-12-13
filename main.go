package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type config struct {
	jobsPath    string
	concurrency int
	timeout     time.Duration
	reportURL   string
	command     []string
}

func parseArgs(args []string) (config, error) {
	cfg := config{concurrency: 4, timeout: 30 * time.Second}
	if len(args) == 0 {
		return cfg, errors.New("usage: batchrun jobs.jsonl [flags] -- command")
	}
	cfg.jobsPath = args[0]
	i := 1
	for i < len(args) {
		switch args[i] {
		case "--concurrency":
			i++
			if i >= len(args) {
				return cfg, errors.New("--concurrency needs a value")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 {
				return cfg, errors.New("--concurrency must be a positive integer")
			}
			cfg.concurrency = n
		case "--timeout":
			i++
			if i >= len(args) {
				return cfg, errors.New("--timeout needs a value")
			}
			d, err := time.ParseDuration(args[i])
			if err != nil || d <= 0 {
				return cfg, errors.New("--timeout must be a positive duration")
			}
			cfg.timeout = d
		case "--report-url":
			i++
			if i >= len(args) {
				return cfg, errors.New("--report-url needs a value")
			}
			cfg.reportURL = args[i]
		case "--":
			i++
			if i >= len(args) {
				return cfg, errors.New("missing command after --")
			}
			cfg.command = args[i:]
			if strings.TrimSpace(cfg.command[0]) == "" {
				return cfg, errors.New("command cannot be empty")
			}
			return cfg, nil
		default:
			return cfg, fmt.Errorf("unknown flag %q", args[i])
		}
		i++
	}
	return cfg, errors.New("missing -- before command")
}

func main() {
	cfg, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "batchrun:", err)
		os.Exit(2)
	}
	jobs, err := readJobs(cfg.jobsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "batchrun:", err)
		os.Exit(1)
	}
	start := time.Now()
	results := runBatch(context.Background(), jobs, cfg.command, cfg.concurrency, cfg.timeout)
	failed := 0
	for _, result := range results {
		if result.Err != nil {
			failed++
			fmt.Printf("%d\tfail\t%s\n", result.Job.Number, result.Err)
			continue
		}
		fmt.Printf("%d\tok\t%s\n", result.Job.Number, strings.TrimSpace(result.Output))
	}
	summary := Summary{Total: len(results), Failed: failed, Elapsed: time.Since(start).Round(time.Millisecond).String()}
	if cfg.reportURL != "" {
		if err := postSummary(context.Background(), cfg.reportURL, summary); err != nil {
			fmt.Fprintln(os.Stderr, "batchrun: report:", err)
			os.Exit(1)
		}
	}
	fmt.Printf("done: %d jobs, %d failed, %s\n", summary.Total, summary.Failed, summary.Elapsed)
	if failed > 0 {
		os.Exit(1)
	}
}
