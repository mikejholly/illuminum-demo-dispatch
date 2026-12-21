package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func call(h http.Handler, method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func TestScannerCanPollAfterDisconnect(t *testing.T) {
	q := newQueue(1)
	h := routes(q)
	const path = "/parcels/RP-42/notify"
	w := call(h, "POST", path)
	location := w.Header().Get("Location")
	if w.Code != 202 || location != "/parcels/RP-42/notification" {
		t.Fatal(w.Code, location)
	}
	var s Status
	check := func(w *httptest.ResponseRecorder, want Status) {
		t.Helper()
		if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil || s != want {
			t.Fatalf("got %v, want %v", w.Body, want)
		}
	}
	check(w, Status{"queued", 0})
	// Start the worker after the request is over.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		q.run(ctx, func(_ context.Context, id string) error {
			if id != "RP-42" {
				t.Errorf("wrong parcel %q", id)
			}
			cancel()
			return nil
		}, 0)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker stalled")
	}
	check(call(h, "GET", location), Status{"sent", 1})
	duplicate := call(h, "POST", path)
	if duplicate.Code != 200 || len(q.pending) != 0 {
		t.Fatal("sent twice")
	}
	check(duplicate, Status{"sent", 1})
}

func TestSimultaneousScans(t *testing.T) {
	q := newQueue(32)
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, ok := q.submit("RP-42"); !ok {
				t.Error("scan rejected")
			}
		}()
	}
	wg.Wait()
	if len(q.pending) != 1 {
		t.Fatal("expected one queued notification")
	}
}

func TestFullQueueDoesNotReserveRejectedID(t *testing.T) {
	q := newQueue(1)
	h := routes(q)
	q.submit("A")
	if w := call(h, "POST", "/parcels/B/notify"); w.Code != 503 || w.Header().Get("Retry-After") != "1" {
		t.Fatal(w.Code)
	}
	if w := call(h, "GET", "/parcels/B/notification"); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := call(h, "POST", "/parcels/A/notify"); w.Code != 202 {
		t.Fatal(w.Code)
	}
	<-q.pending
	if w := call(h, "POST", "/parcels/B/notify"); w.Code != 202 {
		t.Fatal(w.Code)
	}
}

func TestRetryBudget(t *testing.T) {
	for _, tc := range []struct {
		failures int
		want     Status
	}{
		{0, Status{"sent", 1}},
		{2, Status{"sent", 3}},
		{3, Status{"failed", 3}},
	} {
		q := newQueue(1)
		attempts := 0
		q.deliver(context.Background(), "RP-42", func(context.Context, string) error {
			attempts++
			if attempts <= tc.failures {
				return errors.New("offline")
			}
			return nil
		}, 0)
		if got, _ := q.lookup("RP-42"); got != tc.want || attempts != tc.want.Attempts {
			t.Fatalf("got %v after %d calls", got, attempts)
		}
	}
}
