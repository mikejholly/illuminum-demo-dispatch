package main

import (
	"context"
	"log"
	"net/http"
	"time"
)

type Carrier func(context.Context, string) error

func routes(send Carrier) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /parcels/{id}/notify", func(w http.ResponseWriter, r *http.Request) {
		if err := send(r.Context(), r.PathValue("id")); err != nil {
			http.Error(w, "carrier unavailable", http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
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
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", routes(notify)))
}
