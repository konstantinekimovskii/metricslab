package agent_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/konstantinekimovskii/metricslab/internal/agent"
)

func TestSender_Send(t *testing.T) {
	t.Run("sends gauges and counters", func(t *testing.T) {
		var mu sync.Mutex
		received := make(map[string]int)

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			if ct := r.Header.Get("Content-Type"); ct != "text/plain" {
				t.Errorf("Content-Type = %q, want %q", ct, "text/plain")
			}
			mu.Lock()
			received[r.URL.Path]++
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		sender := agent.NewSender(srv.URL, srv.Client())
		snap := agent.Snapshot{
			Gauges: map[string]float64{
				"Alloc":       123.5,
				"RandomValue": 0.25,
			},
			Counters: map[string]int64{
				"PollCount": 5,
			},
		}

		if err := sender.Send(t.Context(), snap); err != nil {
			t.Fatalf("Send() returned unexpected error: %v", err)
		}

		wantPaths := []string{
			"/update/gauge/Alloc/123.5",
			"/update/gauge/RandomValue/0.25",
			"/update/counter/PollCount/5",
		}
		mu.Lock()
		defer mu.Unlock()
		if len(received) != len(wantPaths) {
			t.Fatalf("received %d distinct paths (%v), want %d", len(received), received, len(wantPaths))
		}
		for _, path := range wantPaths {
			if received[path] != 1 {
				t.Errorf("path %q received %d times, want 1", path, received[path])
			}
		}
	})

	t.Run("works with default http client when nil is passed", func(t *testing.T) {
		var called atomic.Bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			called.Store(true)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		sender := agent.NewSender(srv.URL, nil)
		snap := agent.Snapshot{
			Counters: map[string]int64{"PollCount": 1},
		}

		if err := sender.Send(t.Context(), snap); err != nil {
			t.Fatalf("Send() with default client returned unexpected error: %v", err)
		}
		if !called.Load() {
			t.Fatal("expected request to reach test server")
		}
	})

	t.Run("returns error on non-200 status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		sender := agent.NewSender(srv.URL, srv.Client())
		snap := agent.Snapshot{
			Gauges: map[string]float64{"Alloc": 1},
		}

		if err := sender.Send(t.Context(), snap); err == nil {
			t.Fatal("expected error for HTTP 500 response, got nil")
		}
	})

	t.Run("returns error when server is unreachable", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
		closedURL := srv.URL
		client := srv.Client()
		srv.Close()

		sender := agent.NewSender(closedURL, client)
		snap := agent.Snapshot{
			Counters: map[string]int64{"PollCount": 1},
		}

		if err := sender.Send(t.Context(), snap); err == nil {
			t.Fatal("expected error for closed server, got nil")
		}
	})

	t.Run("returns error on invalid server URL", func(t *testing.T) {
		sender := agent.NewSender("://bad", nil)
		snap := agent.Snapshot{
			Counters: map[string]int64{"PollCount": 1},
		}

		if err := sender.Send(t.Context(), snap); err == nil {
			t.Fatal("expected error for invalid server URL, got nil")
		}
	})
}
