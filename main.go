package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"regexp"
	"time"
)

type Carrier func(context.Context, string) error

var parcelID = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

func routes(q *Queue) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /parcels/{id}/notify", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !parcelID.MatchString(id) {
			http.Error(w, "invalid parcel ID", http.StatusBadRequest)
			return
		}
		status, ok := q.submit(id)
		if !ok {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "queue full", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Location", "/parcels/"+id+"/notification")
		code := http.StatusAccepted
		if status.State == "sent" || status.State == "failed" {
			code = http.StatusOK
		}
		writeStatus(w, code, status)
	})
	mux.HandleFunc("GET /parcels/{id}/notification", func(w http.ResponseWriter, r *http.Request) {
		status, ok := q.lookup(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeStatus(w, http.StatusOK, status)
	})
	return mux
}

func writeStatus(w http.ResponseWriter, code int, s Status) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(s)
}

func notify(ctx context.Context, id string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(750 * time.Millisecond):
		log.Printf("notified recipient for parcel %q", id)
		return nil
	}
}

func main() {
	queue := newQueue(32)
	go queue.run(context.Background(), notify, time.Second)
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", routes(queue)))
}
