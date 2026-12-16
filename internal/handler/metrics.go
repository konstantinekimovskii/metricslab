package handler

import (
	"fmt"
	"html"
	"io"
	"maps"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	models "github.com/konstantinekimovskii/metricslab/internal/model"
)

// MetricStorage is the consumer-defined storage contract for metric updates and reads.
type MetricStorage interface {
	UpdateGauge(name string, value float64)
	UpdateCounter(name string, delta int64)
	GetGauge(name string) (float64, bool)
	GetCounter(name string) (int64, bool)
	GetAll() (gauges map[string]float64, counters map[string]int64)
}

// Metrics handles HTTP endpoints for runtime metrics.
type Metrics struct {
	storage MetricStorage
}

// NewMetrics creates a Metrics handler bound to storage.
func NewMetrics(storage MetricStorage) *Metrics {
	return &Metrics{storage: storage}
}

// Router builds and returns the chi HTTP router for metrics endpoints.
func (h *Metrics) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Get("/value/{type}/{name}", h.Value)
	r.Post("/update/{type}/{name}/{value}", h.Update)
	return r
}

// Update handles POST /update/<type>/<name>/<value> requests.
func (h *Metrics) Update(w http.ResponseWriter, r *http.Request) {
	metricType := chi.URLParam(r, "type")
	name := chi.URLParam(r, "name")
	rawValue := chi.URLParam(r, "value")

	if name == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	switch metricType {
	case models.Gauge:
		val, err := strconv.ParseFloat(rawValue, 64)
		if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		h.storage.UpdateGauge(name, val)

	case models.Counter:
		val, err := strconv.ParseInt(rawValue, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		h.storage.UpdateCounter(name, val)

	default:
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
}

// Value handles GET /value/{type}/{name} requests.
func (h *Metrics) Value(w http.ResponseWriter, r *http.Request) {
	metricType := chi.URLParam(r, "type")
	name := chi.URLParam(r, "name")

	if name == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	var body string

	switch metricType {
	case models.Gauge:
		val, ok := h.storage.GetGauge(name)
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body = strconv.FormatFloat(val, 'f', -1, 64)

	case models.Counter:
		val, ok := h.storage.GetCounter(name)
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body = strconv.FormatInt(val, 10)

	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, body)
}

// List handles GET / requests and renders an HTML list of all metrics.
func (h *Metrics) List(w http.ResponseWriter, r *http.Request) {
	gauges, counters := h.storage.GetAll()

	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html><body><ul>")

	for _, name := range slices.Sorted(maps.Keys(gauges)) {
		fmt.Fprintf(&b, "<li>%s: %s</li>", html.EscapeString(name), strconv.FormatFloat(gauges[name], 'f', -1, 64))
	}
	for _, name := range slices.Sorted(maps.Keys(counters)) {
		fmt.Fprintf(&b, "<li>%s: %d</li>", html.EscapeString(name), counters[name])
	}

	b.WriteString("</ul></body></html>")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, b.String())
}
