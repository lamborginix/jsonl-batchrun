# jsonl-batchrun

Run a command over each line of a JSONL batch with a concurrency limit.

go run . jobs.jsonl --concurrency 4 -- ./job.sh
