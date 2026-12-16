package repository

import "maps"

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

// GetGauge returns the stored gauge value for name and whether it exists.
func (s *MemStorage) GetGauge(name string) (float64, bool) {
	val, ok := s.gauges[name]
	return val, ok
}

// GetCounter returns the stored counter value for name and whether it exists.
func (s *MemStorage) GetCounter(name string) (int64, bool) {
	val, ok := s.counters[name]
	return val, ok
}

// GetAll returns copies of all stored gauges and counters.
func (s *MemStorage) GetAll() (map[string]float64, map[string]int64) {
	return maps.Clone(s.gauges), maps.Clone(s.counters)
}
