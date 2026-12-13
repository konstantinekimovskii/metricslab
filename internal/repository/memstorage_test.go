package repository

import "testing"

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
			s := NewMemStorage()
			for _, v := range tt.writes {
				s.UpdateGauge("alloc", v)
			}

			got, ok := s.gauges["alloc"]
			if !ok {
				t.Fatalf("gauge %q not stored", "alloc")
			}
			if got != tt.want {
				t.Errorf("gauges[%q] = %g, want %g", "alloc", got, tt.want)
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
			s := NewMemStorage()
			for _, d := range tt.deltas {
				s.UpdateCounter("pollCount", d)
			}

			got, ok := s.counters["pollCount"]
			if !ok {
				t.Fatalf("counter %q not stored", "pollCount")
			}
			if got != tt.want {
				t.Errorf("counters[%q] = %d, want %d", "pollCount", got, tt.want)
			}
		})
	}
}
