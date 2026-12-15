package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseArgsDefaults(t *testing.T) {
	cfg, err := parseArgs([]string{"jobs.jsonl", "--", "cat"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.concurrency != 4 {
		t.Fatalf("concurrency = %d, want 4", cfg.concurrency)
	}
	if len(cfg.command) != 1 || cfg.command[0] != "cat" {
		t.Fatalf("command = %v", cfg.command)
	}
}

func TestParseArgsFlags(t *testing.T) {
	cfg, err := parseArgs([]string{"jobs.jsonl", "--concurrency", "2", "--timeout", "5s", "--report-url", "http://127.0.0.1:9/hook", "--", "sh", "-c", "cat"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.concurrency != 2 || cfg.timeout != 5*time.Second || cfg.reportURL == "" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if len(cfg.command) != 3 {
		t.Fatalf("command = %v", cfg.command)
	}
}

func TestParseArgsMissingCommand(t *testing.T) {
	if _, err := parseArgs([]string{"jobs.jsonl"}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestReadJobsSkipsBlankLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "jobs.jsonl")
	data := `{"a":1}

{"b":2}
`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	jobs, err := readJobs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("jobs = %d, want 2", len(jobs))
	}
	if jobs[0].Number != 1 || jobs[1].Number != 2 {
		t.Fatalf("unexpected numbering: %+v", jobs)
	}
}

func TestReadJobsRejectsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "jobs.jsonl")
	if err := os.WriteFile(path, []byte("{not-json}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readJobs(path); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRunBatchPreservesOrder(t *testing.T) {
	jobs := []Job{
		{Number: 1, Raw: `{"id":1}`},
		{Number: 2, Raw: `{"id":2}`},
		{Number: 3, Raw: `{"id":3}`},
	}
	results := runBatch(context.Background(), jobs, []string{"sh", "-c", "cat"}, 2, 2*time.Second)
	if len(results) != len(jobs) {
		t.Fatalf("results = %d, want %d", len(results), len(jobs))
	}
	for i, result := range results {
		if result.Err != nil {
			t.Fatalf("job %d: %v", i+1, result.Err)
		}
		if strings.TrimSpace(result.Output) != jobs[i].Raw {
			t.Fatalf("output %q, want %q", result.Output, jobs[i].Raw)
		}
	}
}
