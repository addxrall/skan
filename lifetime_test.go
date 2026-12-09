package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLifetime(t *testing.T) {
	l := newLifetime()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/bye", l.bye)
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {})
	h := l.track(mux)
	call := func(method, path string) { h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, path, nil)) }

	if l.closed(time.Now().Add(time.Hour)) {
		t.Fatal("closed without bye")
	}
	call("POST", "/api/bye")
	if l.closed(time.Now()) {
		t.Fatal("closed before grace period")
	}
	if !l.closed(time.Now().Add(5 * time.Second)) {
		t.Fatal("not closed after window closed")
	}
	time.Sleep(time.Millisecond)
	call("GET", "/api/state")
	if l.closed(time.Now().Add(5 * time.Second)) {
		t.Fatal("closed although the page reloaded")
	}
}
