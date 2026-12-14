package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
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
			name:     "GET root returns 404 not 405",
			method:   http.MethodGet,
			path:     "/",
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
			h := NewMetrics(store)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			h.Update(w, req)

			res := w.Result()
			defer res.Body.Close()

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
