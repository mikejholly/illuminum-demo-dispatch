package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
)

func TestCarrierFailure(t *testing.T) {
	h := routes(func(context.Context, string) error { return errors.New("offline") })
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/parcels/RP-42/notify", nil))
	if w.Code != 502 {
		t.Fatalf("status %d", w.Code)
	}
}
