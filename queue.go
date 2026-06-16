package main

import (
	"container/heap"
	"errors"
	"fmt"
	"sort"
	"time"
)

// ErrEmpty is returned when a job is requested from an empty queue.
var ErrEmpty = errors.New("queue is empty")

// Job is one evaluation run waiting for a worker.
type Job struct {
	ID        string    `json:"id"`
	Cases     string    `json:"cases"`
	Priority  int       `json:"priority"`
	Status    string    `json:"status"`
	Submitted time.Time `json:"submitted"`
	Started   time.Time `json:"started,omitempty"`
	Finished  time.Time `json:"finished,omitempty"`
}

// jobHeap orders jobs by priority, then submission time, then id.
type jobHeap []*Job

func (h jobHeap) Len() int { return len(h) }

func (h jobHeap) Less(i, j int) bool {
	if h[i].Priority != h[j].Priority {
		return h[i].Priority > h[j].Priority
	}
	if !h[i].Submitted.Equal(h[j].Submitted) {
		return h[i].Submitted.Before(h[j].Submitted)
	}
	return h[i].ID < h[j].ID
}

func (h jobHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *jobHeap) Push(x any) { *h = append(*h, x.(*Job)) }

func (h *jobHeap) Pop() any {
	old := *h
	n := len(old)
	job := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	return job
}

// Queue keeps pending jobs plus a bounded history of finished ones.
type Queue struct {
	pending jobHeap
	done    []*Job
	seq     int
	history int
}

// NewQueue returns an empty queue with the default history window.
func NewQueue() *Queue {
	q := &Queue{history: 256}
	heap.Init(&q.pending)
	return q
}

// Add enqueues a cases file at the given priority, clamping it to 0..9.
func (q *Queue) Add(cases string, prio int) *Job {
	if prio < 0 {
		prio = 0
	}
	if prio > 9 {
		prio = 9
	}
	q.seq++
	job := &Job{
		ID:        fmt.Sprintf("job-%04d", q.seq),
		Cases:     cases,
		Priority:  prio,
		Status:    "queued",
		Submitted: time.Now().UTC(),
	}
	heap.Push(&q.pending, job)
	return job
}

// Pop removes the next job in dispatch order and marks it running.
func (q *Queue) Pop() (*Job, error) {
	if len(q.pending) == 0 {
		return nil, ErrEmpty
	}
	job := heap.Pop(&q.pending).(*Job)
	job.Status = "running"
	job.Started = time.Now().UTC()
	return job, nil
}

// Finish records completion and trims the oldest history entries.
func (q *Queue) Finish(job *Job) {
	job.Status = "done"
	job.Finished = time.Now().UTC()
	q.done = append(q.done, job)
	if len(q.done) > q.history {
		q.done = q.done[len(q.done)-q.history:]
	}
}

// Len reports how many jobs are still queued.
func (q *Queue) Len() int { return len(q.pending) }

// Snapshot copies the pending jobs in dispatch order without draining them.
func (q *Queue) Snapshot() []Job {
	items := make([]*Job, len(q.pending))
	copy(items, q.pending)
	sort.Slice(items, func(i, j int) bool {
		if items[i].Priority != items[j].Priority {
			return items[i].Priority > items[j].Priority
		}
		if !items[i].Submitted.Equal(items[j].Submitted) {
			return items[i].Submitted.Before(items[j].Submitted)
		}
		return items[i].ID < items[j].ID
	})
	out := make([]Job, len(items))
	for i, item := range items {
		out[i] = *item
	}
	return out
}

// Stats summarises queue depth and throughput over the stored history.
type Stats struct {
	Queued            int     `json:"queued"`
	Done              int     `json:"done"`
	ThroughputPerHour float64 `json:"throughput_per_hour"`
	AvgWaitSeconds    float64 `json:"avg_wait_seconds"`
}

// Stats computes the current counters from the queue contents.
func (q *Queue) Stats() Stats {
	s := Stats{Queued: len(q.pending), Done: len(q.done)}
	if len(q.done) == 0 {
		return s
	}
	var wait time.Duration
	for _, job := range q.done {
		wait += job.Started.Sub(job.Submitted)
	}
	s.AvgWaitSeconds = wait.Seconds() / float64(len(q.done))
	first, last := q.done[0], q.done[len(q.done)-1]
	if span := last.Finished.Sub(first.Finished); span > 0 {
		s.ThroughputPerHour = float64(len(q.done)) / span.Hours()
	}
	return s
}
