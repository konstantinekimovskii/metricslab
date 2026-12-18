package repository_test

import (
	"maps"
	"sync"
	"testing"

	"github.com/konstantinekimovskii/metricslab/internal/repository"
)

func TestMemStorage_UpdateGauge(t *testing.T) {
	tests := []struct {
		name   string
		writes []float64
		want   float64
	}{
		{
			name:   "set initial value",
			writes: []float64{12.5},
			want:   12.5,
		},
		{
			name:   "overwrite previous value",
			writes: []float64{12.5, -3.14, 0},
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := repository.NewMemStorage()
			for _, v := range tt.writes {
				s.UpdateGauge("alloc", v)
			}

			got, ok := s.GetGauge("alloc")
			if !ok {
				t.Fatalf("gauge %q not stored", "alloc")
			}
			if got != tt.want {
				t.Errorf("GetGauge(%q) = %g, want %g", "alloc", got, tt.want)
			}
		})
	}
}

func TestMemStorage_UpdateCounter(t *testing.T) {
	tests := []struct {
		name   string
		deltas []int64
		want   int64
	}{
		{
			name:   "initial delta",
			deltas: []int64{10},
			want:   10,
		},
		{
			name:   "accumulate multiple deltas",
			deltas: []int64{10, 5, -2},
			want:   13,
		},
		{
			name:   "zero delta",
			deltas: []int64{0},
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := repository.NewMemStorage()
			for _, d := range tt.deltas {
				s.UpdateCounter("pollCount", d)
			}

			got, ok := s.GetCounter("pollCount")
			if !ok {
				t.Fatalf("counter %q not stored", "pollCount")
			}
			if got != tt.want {
				t.Errorf("GetCounter(%q) = %d, want %d", "pollCount", got, tt.want)
			}
		})
	}
}

func TestMemStorage_GetGauge(t *testing.T) {
	s := repository.NewMemStorage()
	s.UpdateGauge("alloc", 12.5)
	s.UpdateGauge("zero", 0)

	tests := []struct {
		name   string
		key    string
		want   float64
		wantOK bool
	}{
		{name: "existing positive", key: "alloc", want: 12.5, wantOK: true},
		{name: "existing zero", key: "zero", want: 0, wantOK: true},
		{name: "missing key", key: "unknown", want: 0, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := s.GetGauge(tt.key)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("GetGauge(%q) = (%g, %v), want (%g, %v)", tt.key, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestMemStorage_GetCounter(t *testing.T) {
	s := repository.NewMemStorage()
	s.UpdateCounter("pollCount", 5)
	s.UpdateCounter("zero", 0)

	tests := []struct {
		name   string
		key    string
		want   int64
		wantOK bool
	}{
		{name: "existing positive", key: "pollCount", want: 5, wantOK: true},
		{name: "existing zero", key: "zero", want: 0, wantOK: true},
		{name: "missing key", key: "unknown", want: 0, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := s.GetCounter(tt.key)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("GetCounter(%q) = (%d, %v), want (%d, %v)", tt.key, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestMemStorage_GetAll(t *testing.T) {
	s := repository.NewMemStorage()
	s.UpdateGauge("alloc", 42.5)
	s.UpdateCounter("pollCount", 7)

	gauges, counters := s.GetAll()

	wantGauges := map[string]float64{"alloc": 42.5}
	wantCounters := map[string]int64{"pollCount": 7}
	if !maps.Equal(gauges, wantGauges) {
		t.Errorf("gauges = %v, want %v", gauges, wantGauges)
	}
	if !maps.Equal(counters, wantCounters) {
		t.Errorf("counters = %v, want %v", counters, wantCounters)
	}

	// Mutating returned snapshots must not affect MemStorage internal state.
	gauges["alloc"] = 999
	counters["pollCount"] = 999
	if got, _ := s.GetGauge("alloc"); got != 42.5 {
		t.Errorf("internal gauge mutated: got %g, want 42.5", got)
	}
	if got, _ := s.GetCounter("pollCount"); got != 7 {
		t.Errorf("internal counter mutated: got %d, want 7", got)
	}
}

func TestMemStorage_ConcurrentAccess(t *testing.T) {
	const (
		workers    = 16
		iterations = 200
	)

	s := repository.NewMemStorage()
	var wg sync.WaitGroup

	for range workers {
		wg.Go(func() {
			for i := range iterations {
				s.UpdateGauge("alloc", float64(i))
				s.UpdateCounter("pollCount", 1)
				_, _ = s.GetGauge("alloc")
				_, _ = s.GetCounter("pollCount")
				_, _ = s.GetAll()
			}
		})
	}
	wg.Wait()

	wantCounter := int64(workers * iterations)
	got, ok := s.GetCounter("pollCount")
	if !ok || got != wantCounter {
		t.Errorf("GetCounter(%q) = (%d, %v), want (%d, true)", "pollCount", got, ok, wantCounter)
	}
}
