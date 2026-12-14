package handler

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	models "github.com/konstantinekimovskii/metricslab/internal/model"
)

// MetricStorage is the consumer-defined storage contract for metric updates.
type MetricStorage interface {
	UpdateGauge(name string, value float64)
	UpdateCounter(name string, delta int64)
}

// Metrics handles HTTP endpoints for runtime metrics.
type Metrics struct {
	storage MetricStorage
}

// NewMetrics creates a Metrics handler bound to storage.
func NewMetrics(storage MetricStorage) *Metrics {
	return &Metrics{storage: storage}
}

// Update handles POST /update/<type>/<name>/<value> requests.
func (h *Metrics) Update(w http.ResponseWriter, r *http.Request) {
	metricType, name, rawValue, ok := parseUpdatePath(r.URL.Path)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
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

func parseUpdatePath(path string) (metricType, name, rawValue string, ok bool) {
	rest, ok := strings.CutPrefix(path, "/update/")
	if !ok {
		return "", "", "", false
	}

	metricType, rest, ok = strings.Cut(rest, "/")
	if !ok || metricType == "" {
		return "", "", "", false
	}

	name, rawValue, ok = strings.Cut(rest, "/")
	if !ok || name == "" || rawValue == "" || strings.ContainsRune(rawValue, '/') {
		return "", "", "", false
	}

	return metricType, name, rawValue, true
}
