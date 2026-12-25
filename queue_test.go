package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestQueueOrdersByPriority(t *testing.T) {
	q := NewQueue()
	q.Add("low.ini", 1)
	q.Add("high.ini", 9)
	q.Add("mid.ini", 5)
	for _, want := range []string{"high.ini", "mid.ini", "low.ini"} {
		job, err := q.Pop()
		if err != nil {
			t.Fatalf("pop: %v", err)
		}
		if job.Cases != want {
			t.Fatalf("got %s, want %s", job.Cases, want)
		}
	}
	if _, err := q.Pop(); err != ErrEmpty {
		t.Fatalf("want ErrEmpty, got %v", err)
	}
}

func TestEqualPriorityKeepsOrder(t *testing.T) {
	q := NewQueue()
	first := q.Add("first.ini", 4)
	second := q.Add("second.ini", 4)
	if first.ID >= second.ID {
		t.Fatalf("ids out of order: %s %s", first.ID, second.ID)
	}
	job, err := q.Pop()
	if err != nil {
		t.Fatalf("pop: %v", err)
	}
	if job.Cases != "first.ini" {
		t.Fatalf("got %s, want first.ini", job.Cases)
	}
}

func TestPriorityClamp(t *testing.T) {
	q := NewQueue()
	if job := q.Add("a.ini", 42); job.Priority != 9 {
		t.Fatalf("priority = %d, want 9", job.Priority)
	}
	if job := q.Add("b.ini", -3); job.Priority != 0 {
		t.Fatalf("priority = %d, want 0", job.Priority)
	}
}

func TestSnapshotDoesNotDrain(t *testing.T) {
	q := NewQueue()
	q.Add("a.ini", 2)
	q.Add("b.ini", 7)
	jobs := q.Snapshot()
	if len(jobs) != 2 || jobs[0].Cases != "b.ini" {
		t.Fatalf("unexpected snapshot: %+v", jobs)
	}
	if q.Len() != 2 {
		t.Fatalf("queue drained to %d", q.Len())
	}
}

func TestStatsAverageWait(t *testing.T) {
	q := NewQueue()
	q.Add("a.ini", 3)
	job, err := q.Pop()
	if err != nil {
		t.Fatalf("pop: %v", err)
	}
	job.Submitted = time.Now().Add(-10 * time.Minute)
	job.Started = job.Submitted.Add(10 * time.Minute)
	q.Finish(job)
	s := q.Stats()
	if s.Done != 1 || s.Queued != 0 {
		t.Fatalf("counters = %+v", s)
	}
	if s.AvgWaitSeconds < 590 || s.AvgWaitSeconds > 610 {
		t.Fatalf("avg wait = %.2f", s.AvgWaitSeconds)
	}
}

func TestStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	q := NewQueue()
	q.Add("a.ini", 7)
	q.Add("b.ini", 2)
	if err := SaveQueue(path, q); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := LoadQueue(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Len() != 2 {
		t.Fatalf("len = %d", loaded.Len())
	}
	job, err := loaded.Pop()
	if err != nil {
		t.Fatalf("pop: %v", err)
	}
	if job.Cases != "a.ini" {
		t.Fatalf("cases = %s", job.Cases)
	}
}

func TestRunStatsOnMissingState(t *testing.T) {
	var out bytes.Buffer
	path := filepath.Join(t.TempDir(), "state.json")
	if err := run([]string{"stats", "--state", path}, &out, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "queued=0") {
		t.Fatalf("output = %q", out.String())
	}
}
