package main

import (
	"context"
	"sync"
	"time"
)

type Status struct {
	State    string `json:"state"`
	Attempts int    `json:"attempts"`
}

type Queue struct {
	mu      sync.Mutex
	jobs    map[string]Status
	pending chan string
}

func newQueue(capacity int) *Queue {
	return &Queue{jobs: make(map[string]Status), pending: make(chan string, capacity)}
}

// One parcel has one notification for the lifetime of this process.
// A duplicate can look up its status even when the queue is full.
func (q *Queue) submit(id string) (Status, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if existing, ok := q.jobs[id]; ok {
		return existing, true
	}
	select {
	case q.pending <- id:
		status := Status{State: "queued"}
		q.jobs[id] = status
		return status, true
	default:
		return Status{}, false
	}
}

func (q *Queue) lookup(id string) (Status, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	s, ok := q.jobs[id]
	return s, ok
}

func (q *Queue) update(id, state string, attempts int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs[id] = Status{State: state, Attempts: attempts}
}

// Delivery runs under the worker's context. A scanner can disconnect
// as soon as the queue accepts its request.
func (q *Queue) run(ctx context.Context, send Carrier, backoff time.Duration) {
	for {
		select {
		case <-ctx.Done():
			return
		case id := <-q.pending:
			q.deliver(ctx, id, send, backoff)
		}
	}
}

func (q *Queue) deliver(ctx context.Context, id string, send Carrier, backoff time.Duration) {
	const maxAttempts = 3
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if ctx.Err() != nil {
			return
		}
		q.update(id, "sending", attempt)
		if err := send(ctx, id); err == nil {
			q.update(id, "sent", attempt)
			return
		}
		if attempt == maxAttempts {
			q.update(id, "failed", attempt)
			return
		}
		q.update(id, "retrying", attempt)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
			backoff *= 2
		}
	}
}
