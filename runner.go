package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"
)

type Result struct {
	Job      Job
	Output   string
	Err      error
	Duration time.Duration
}

type Summary struct {
	Total   int    `json:"total"`
	Failed  int    `json:"failed"`
	Elapsed string `json:"elapsed"`
}

func runBatch(ctx context.Context, jobs []Job, command []string, concurrency int, timeout time.Duration) []Result {
	if concurrency < 1 {
		concurrency = 1
	}
	work := make(chan Job)
	results := make(chan Result, len(jobs))
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range work {
				results <- runOne(ctx, job, command, timeout)
			}
		}()
	}
	go func() {
		for _, job := range jobs {
			work <- job
		}
		close(work)
	}()
	go func() {
		wg.Wait()
		close(results)
	}()
	out := make([]Result, 0, len(jobs))
	for result := range results {
		out = append(out, result)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Job.Number < out[j].Job.Number })
	return out
}

func runOne(parent context.Context, job Job, command []string, timeout time.Duration) Result {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	start := time.Now()
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Stdin = strings.NewReader(job.Raw)
	output, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		err = fmt.Errorf("timed out after %s", timeout)
	}
	return Result{Job: job, Output: string(output), Err: err, Duration: time.Since(start)}
}

func postSummary(ctx context.Context, url string, summary Summary) error {
	body, err := json.Marshal(summary)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("report endpoint returned %s", resp.Status)
	}
	return nil
}
