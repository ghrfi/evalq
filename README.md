# evalq

Evaluation jobs pile up fast when a handful of prompt suites share one box.
This is a small Go CLI that keeps them in a priority queue on disk, so a
crashed shell does not lose the backlog.

## What it does

- `add` puts a cases file in the queue with a priority from 0 to 9; higher runs first.
- Ties break on submission time, then job id, so ordering is reproducible.
- `list` prints pending jobs in dispatch order without draining them.
- `run --limit N` pops N jobs, marks them done, and writes state back atomically.
- `stats` reports depth, completions, average wait, and jobs per hour.

## Edge cases

- Priorities outside 0..9 are clamped instead of rejected.
- `run` on an empty queue exits non-zero; a short queue drains what it has.
- State lives in `evalq-state.json` in the working directory by default.
- Finished-job history is capped at 256 entries to keep the file small.
- Jobs per hour is measured over that history window, not since the first job.

## Usage

    $ evalq add suites/chat.ini --prio 5
    job-0001 queued suites/chat.ini prio=5
    $ evalq add suites/guard.ini --prio 9
    job-0002 queued suites/guard.ini prio=9
    $ evalq list
    ID       PRIO  CASES
    job-0002 9     suites/guard.ini
    job-0001 5     suites/chat.ini
    $ evalq run --limit 1
    job-0002 ran suites/guard.ini
    $ evalq stats
    queued=1 done=1 throughput=12.0 jobs/hour avg_wait=0.02s

Build with `go build -o evalq .`. The source is at
https://github.com/ghrfi/evalq if you want to poke at it.

## Caveats

- No worker pool: one `run` call dispatches jobs in the foreground.
- Throughput is measured over the stored history window, so it goes stale on quiet days.
- The state file is not locked; two concurrent CLIs can overwrite each other.

## Tests

    go test ./...
