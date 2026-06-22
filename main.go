package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

const defaultState = "evalq-state.json"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "evalq:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: evalq <add|list|run|stats> [flags]")
	}
	switch cmd, rest := args[0], args[1:]; cmd {
	case "add":
		return cmdAdd(rest, stdout, stderr)
	case "list":
		return cmdList(rest, stdout, stderr)
	case "run":
		return cmdRun(rest, stdout, stderr)
	case "stats":
		return cmdStats(rest, stdout, stderr)
	default:
		return fmt.Errorf("unknown subcommand %q", cmd)
	}
}

func cmdAdd(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(stderr)
	prio := fs.Int("prio", 0, "priority 0..9, higher runs first")
	state := fs.String("state", defaultState, "queue state file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("add needs exactly one cases file")
	}
	q, err := LoadQueue(*state)
	if err != nil {
		return err
	}
	job := q.Add(fs.Arg(0), *prio)
	if err := SaveQueue(*state, q); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s queued %s prio=%d\n", job.ID, job.Cases, job.Priority)
	return nil
}

func cmdList(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	state := fs.String("state", defaultState, "queue state file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	q, err := LoadQueue(*state)
	if err != nil {
		return err
	}
	jobs := q.Snapshot()
	if len(jobs) == 0 {
		fmt.Fprintln(stdout, "queue is empty")
		return nil
	}
	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tPRIO\tCASES")
	for _, job := range jobs {
		fmt.Fprintf(tw, "%s\t%d\t%s\n", job.ID, job.Priority, job.Cases)
	}
	return tw.Flush()
}

func cmdRun(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	limit := fs.Int("limit", 1, "number of jobs to dispatch")
	state := fs.String("state", defaultState, "queue state file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *limit < 1 {
		return fmt.Errorf("limit must be at least 1")
	}
	q, err := LoadQueue(*state)
	if err != nil {
		return err
	}
	for i := 0; i < *limit; i++ {
		job, err := q.Pop()
		if err != nil {
			if i == 0 {
				return err
			}
			break
		}
		q.Finish(job)
		fmt.Fprintf(stdout, "%s ran %s\n", job.ID, job.Cases)
	}
	return SaveQueue(*state, q)
}

func cmdStats(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	fs.SetOutput(stderr)
	state := fs.String("state", defaultState, "queue state file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	q, err := LoadQueue(*state)
	if err != nil {
		return err
	}
	s := q.Stats()
	fmt.Fprintf(stdout, "queued=%d done=%d throughput=%.1f jobs/hour avg_wait=%.2fs\n",
		s.Queued, s.Done, s.ThroughputPerHour, s.AvgWaitSeconds)
	return nil
}
