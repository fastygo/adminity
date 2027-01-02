// Package testutil provides helpers for tests.
package testutil

import (
	"net/http"
	"net/http/httptest"
	"time"
)

type deadlineRecorder struct {
	*httptest.ResponseRecorder
}

// SetReadDeadline allows in-memory tests to call handlers that enforce request
// body read deadlines. Real connections are passed through unchanged.
func (deadlineRecorder) SetReadDeadline(time.Time) error { return nil }

// Serve records a response from h.
func Serve(h http.Handler, w http.ResponseWriter, r *http.Request) {
	if rec, ok := w.(*httptest.ResponseRecorder); ok {
		h.ServeHTTP(deadlineRecorder{rec}, r)
		return
	}
	h.ServeHTTP(w, r)
}
