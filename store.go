package main

import (
	"container/heap"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
)

// stateFile is the on-disk shape of a queue.
type stateFile struct {
	Seq     int    `json:"seq"`
	Pending []*Job `json:"pending"`
	Done    []*Job `json:"done"`
}

// SaveQueue writes the queue to path through a temporary file rename.
func SaveQueue(path string, q *Queue) error {
	st := stateFile{Seq: q.seq, Pending: make([]*Job, 0, len(q.pending)), Done: q.done}
	for _, job := range q.pending {
		st.Pending = append(st.Pending, job)
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoadQueue restores a queue, starting empty when the state file is absent.
func LoadQueue(path string) (*Queue, error) {
	q := NewQueue()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return q, nil
	}
	if err != nil {
		return nil, err
	}
	var st stateFile
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, err
	}
	q.seq = st.Seq
	q.done = st.Done
	for _, job := range st.Pending {
		job.Status = "queued"
		q.pending = append(q.pending, job)
	}
	heap.Init(&q.pending)
	return q, nil
}
