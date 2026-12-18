package handler_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/konstantinekimovskii/metricslab/internal/handler"
)

type spyStorage struct {
	gauges   map[string]float64
	counters map[string]int64
}

func newSpyStorage() *spyStorage {
	return &spyStorage{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}

func (s *spyStorage) UpdateGauge(name string, value float64) {
	s.gauges[name] = value
}

func (s *spyStorage) UpdateCounter(name string, delta int64) {
	s.counters[name] += delta
}

func (s *spyStorage) GetGauge(name string) (float64, bool) {
	v, ok := s.gauges[name]
	return v, ok
}

func (s *spyStorage) GetCounter(name string) (int64, bool) {
	v, ok := s.counters[name]
	return v, ok
}

func (s *spyStorage) GetAll() (map[string]float64, map[string]int64) {
	return s.gauges, s.counters
}

func TestMetrics_Update(t *testing.T) {
	tests := []struct {
		name            string
		method          string
		path            string
		wantCode        int
		wantContentType string
		wantGauge       map[string]float64
		wantCounter     map[string]int64
	}{
		{
			name:            "valid counter",
			method:          http.MethodPost,
			path:            "/update/counter/someMetric/527",
			wantCode:        http.StatusOK,
			wantContentType: "text/plain; charset=utf-8",
			wantCounter:     map[string]int64{"someMetric": 527},
		},
		{
			name:            "valid gauge",
			method:          http.MethodPost,
			path:            "/update/gauge/alloc/12.34",
			wantCode:        http.StatusOK,
			wantContentType: "text/plain; charset=utf-8",
			wantGauge:       map[string]float64{"alloc": 12.34},
		},
		{
			name:            "negative gauge",
			method:          http.MethodPost,
			path:            "/update/gauge/temp/-42.5",
			wantCode:        http.StatusOK,
			wantContentType: "text/plain; charset=utf-8",
			wantGauge:       map[string]float64{"temp": -42.5},
		},
		{
			name:     "GET method rejected",
			method:   http.MethodGet,
			path:     "/update/counter/someMetric/527",
			wantCode: http.StatusMethodNotAllowed,
		},
		{
			name:     "PUT method rejected",
			method:   http.MethodPut,
			path:     "/update/gauge/alloc/1.0",
			wantCode: http.StatusMethodNotAllowed,
		},
		{
			name:     "missing metric name trailing slash",
			method:   http.MethodPost,
			path:     "/update/counter/",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "empty metric name double slash",
			method:   http.MethodPost,
			path:     "/update/counter//527",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "missing value",
			method:   http.MethodPost,
			path:     "/update/counter/someMetric",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "empty value trailing slash",
			method:   http.MethodPost,
			path:     "/update/counter/someMetric/",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "extra path segment",
			method:   http.MethodPost,
			path:     "/update/counter/someMetric/527/extra",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "wrong prefix",
			method:   http.MethodPost,
			path:     "/other/counter/someMetric/527",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "GET unknown path returns 404 not 405",
			method:   http.MethodGet,
			path:     "/unknown",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "unknown metric type",
			method:   http.MethodPost,
			path:     "/update/histogram/foo/1",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "uppercase metric type rejected",
			method:   http.MethodPost,
			path:     "/update/GAUGE/foo/1",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "counter with float value",
			method:   http.MethodPost,
			path:     "/update/counter/foo/1.5",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "counter with non-numeric value",
			method:   http.MethodPost,
			path:     "/update/counter/foo/abc",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "gauge with non-numeric value",
			method:   http.MethodPost,
			path:     "/update/gauge/foo/abc",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "gauge with NaN",
			method:   http.MethodPost,
			path:     "/update/gauge/foo/NaN",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "gauge with Inf",
			method:   http.MethodPost,
			path:     "/update/gauge/foo/Inf",
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newSpyStorage()
			h := handler.NewMetrics(store)

			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			h.Router().ServeHTTP(w, req)

			res := w.Result()
			defer func() { _ = res.Body.Close() }()

			if res.StatusCode != tt.wantCode {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantCode)
			}
			if tt.wantContentType != "" {
				if gotCT := res.Header.Get("Content-Type"); gotCT != tt.wantContentType {
					t.Errorf("Content-Type = %q, want %q", gotCT, tt.wantContentType)
				}
			}

			if len(store.gauges) != len(tt.wantGauge) {
				t.Errorf("stored gauges = %v, want %v", store.gauges, tt.wantGauge)
			}
			for k, want := range tt.wantGauge {
				if got, ok := store.gauges[k]; !ok || got != want {
					t.Errorf("gauges[%q] = %g (ok=%v), want %g", k, got, ok, want)
				}
			}

			if len(store.counters) != len(tt.wantCounter) {
				t.Errorf("stored counters = %v, want %v", store.counters, tt.wantCounter)
			}
			for k, want := range tt.wantCounter {
				if got, ok := store.counters[k]; !ok || got != want {
					t.Errorf("counters[%q] = %d (ok=%v), want %d", k, got, ok, want)
				}
			}
		})
	}
}

func TestMetrics_Value(t *testing.T) {
	store := newSpyStorage()
	store.UpdateGauge("alloc", 12.34)
	store.UpdateGauge("zeroGauge", 0)
	store.UpdateGauge("bigGauge", 1000000.5)
	store.UpdateCounter("pollCount", 42)
	store.UpdateCounter("zeroCounter", 0)

	router := handler.NewMetrics(store).Router()

	tests := []struct {
		name            string
		method          string
		path            string
		wantCode        int
		wantBody        string
		wantContentType string
	}{
		{
			name:            "existing gauge",
			method:          http.MethodGet,
			path:            "/value/gauge/alloc",
			wantCode:        http.StatusOK,
			wantBody:        "12.34",
			wantContentType: "text/plain; charset=utf-8",
		},
		{
			name:            "zero gauge",
			method:          http.MethodGet,
			path:            "/value/gauge/zeroGauge",
			wantCode:        http.StatusOK,
			wantBody:        "0",
			wantContentType: "text/plain; charset=utf-8",
		},
		{
			name:            "large gauge without scientific notation",
			method:          http.MethodGet,
			path:            "/value/gauge/bigGauge",
			wantCode:        http.StatusOK,
			wantBody:        "1000000.5",
			wantContentType: "text/plain; charset=utf-8",
		},
		{
			name:            "existing counter",
			method:          http.MethodGet,
			path:            "/value/counter/pollCount",
			wantCode:        http.StatusOK,
			wantBody:        "42",
			wantContentType: "text/plain; charset=utf-8",
		},
		{
			name:            "zero counter",
			method:          http.MethodGet,
			path:            "/value/counter/zeroCounter",
			wantCode:        http.StatusOK,
			wantBody:        "0",
			wantContentType: "text/plain; charset=utf-8",
		},
		{
			name:     "missing gauge",
			method:   http.MethodGet,
			path:     "/value/gauge/unknown",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "missing counter",
			method:   http.MethodGet,
			path:     "/value/counter/unknown",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "unknown metric type",
			method:   http.MethodGet,
			path:     "/value/histogram/alloc",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "POST method rejected",
			method:   http.MethodPost,
			path:     "/value/gauge/alloc",
			wantCode: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			res := w.Result()
			defer func() { _ = res.Body.Close() }()

			if res.StatusCode != tt.wantCode {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantCode)
			}
			if tt.wantContentType != "" {
				if gotCT := res.Header.Get("Content-Type"); gotCT != tt.wantContentType {
					t.Errorf("Content-Type = %q, want %q", gotCT, tt.wantContentType)
				}
			}
			if tt.wantBody != "" {
				raw, err := io.ReadAll(res.Body)
				if err != nil {
					t.Fatalf("read body: %v", err)
				}
				if got := string(raw); got != tt.wantBody {
					t.Errorf("body = %q, want %q", got, tt.wantBody)
				}
			}
		})
	}
}

func TestMetrics_List(t *testing.T) {
	t.Run("empty storage returns valid HTML", func(t *testing.T) {
		router := handler.NewMetrics(newSpyStorage()).Router()

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		res := w.Result()
		defer func() { _ = res.Body.Close() }()

		if res.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
		}
		if gotCT := res.Header.Get("Content-Type"); gotCT != "text/html; charset=utf-8" {
			t.Errorf("Content-Type = %q, want %q", gotCT, "text/html; charset=utf-8")
		}
		raw, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if !strings.Contains(string(raw), "<ul></ul>") {
			t.Errorf("body = %q, want empty list", string(raw))
		}
	})

	t.Run("lists sorted metrics and escapes HTML", func(t *testing.T) {
		store := newSpyStorage()
		store.UpdateGauge("zGauge", 1.5)
		store.UpdateGauge("aGauge", 2.25)
		store.UpdateCounter("pollCount", 10)
		store.UpdateCounter("<script>", 1)

		router := handler.NewMetrics(store).Router()

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		res := w.Result()
		defer func() { _ = res.Body.Close() }()

		if res.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
		}
		raw, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		body := string(raw)

		wantParts := []string{
			"<li>aGauge: 2.25</li>",
			"<li>zGauge: 1.5</li>",
			"<li>pollCount: 10</li>",
			"<li>&lt;script&gt;: 1</li>",
		}
		for _, part := range wantParts {
			if !strings.Contains(body, part) {
				t.Errorf("body %q missing %q", body, part)
			}
		}
		if strings.Index(body, "aGauge") > strings.Index(body, "zGauge") {
			t.Errorf("gauges not sorted in body: %q", body)
		}
	})

	t.Run("POST root rejected", func(t *testing.T) {
		router := handler.NewMetrics(newSpyStorage()).Router()

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("status = %d, want %d", w.Code, http.StatusMethodNotAllowed)
		}
	})
}
