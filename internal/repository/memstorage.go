package repository

// MemStorage stores runtime metrics in memory.
type MemStorage struct {
	gauges   map[string]float64
	counters map[string]int64
}

// NewMemStorage initializes and returns an empty MemStorage.
func NewMemStorage() *MemStorage {
	return &MemStorage{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}

// UpdateGauge replaces the current gauge value for name.
func (s *MemStorage) UpdateGauge(name string, value float64) {
	s.gauges[name] = value
}

// UpdateCounter adds delta to the current counter value for name.
func (s *MemStorage) UpdateCounter(name string, delta int64) {
	s.counters[name] += delta
}
