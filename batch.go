package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Job struct {
	Number int
	Raw    string
}

func readJobs(path string) ([]Job, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	jobs := make([]Job, 0)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !json.Valid([]byte(line)) {
			return nil, fmt.Errorf("%s:%d: invalid JSON", path, lineNumber)
		}
		jobs = append(jobs, Job{Number: len(jobs) + 1, Raw: line})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return jobs, nil
}
