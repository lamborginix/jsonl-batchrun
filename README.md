# jsonl-batchrun

`batchrun` reads a JSONL file and runs one command per non-empty line, with a
fixed concurrency limit. I wrote it for prompt-bundle jobs where each line is a
small request and the command is a local worker script.

## What it does

- Keeps input order in the output even though jobs finish out of order.
- Sends the raw JSON line to the command on stdin, so the worker decides how to parse it.
- Runs at most `--concurrency` commands at once.
- Applies `--timeout` per job, not to the whole batch.
- Skips blank lines; a malformed JSON line fails before any command starts.
- Prints one tab-separated status line per job and a final summary.
- Exits 1 if any job fails, 2 for usage or input errors.
- Can POST the final summary to `--report-url` with `net/http`.

## Usage

```sh
go run . jobs.jsonl --concurrency 4 -- ./job.sh
```

```sh
go run . jobs.jsonl --concurrency 2 --timeout 10s \
  --report-url http://127.0.0.1:8080/hook -- ./job.sh
```

Each line is passed to the worker as stdin:

```json
{"id":"p-01","prompt":"summarize the changelog"}
{"id":"p-02","prompt":"list open questions"}
```

Output is stable and easy to pipe into another script:

```text
1	ok	done p-01
2	fail	exit status 7
done: 2 jobs, 1 failed, 18ms
```

## Known caveats

- The command is executed directly, not through a shell. Use `sh -c '...'` if you need shell syntax.
- Output is buffered per job, so very chatty workers use more memory.
- There is no retry queue. A failed line stays failed for that run.
- The report endpoint must return a 2xx status or the run exits 1.

## Tests

```sh
go test ./...
```
