package agent

import (
	"maps"
	"math/rand/v2"
	"runtime"
)

// Snapshot holds a point-in-time copy of collected metrics ready for reporting.
type Snapshot struct {
	Gauges   map[string]float64
	Counters map[string]int64
}

// Collector reads Go runtime metrics and maintains local gauge and counter state.
type Collector struct {
	gauges   map[string]float64
	counters map[string]int64
}

// NewCollector initializes and returns an empty Collector.
func NewCollector() *Collector {
	return &Collector{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}

// Poll refreshes runtime gauge metrics, RandomValue, and increments PollCount.
func (c *Collector) Poll() {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	c.gauges["Alloc"] = float64(ms.Alloc)
	c.gauges["BuckHashSys"] = float64(ms.BuckHashSys)
	c.gauges["Frees"] = float64(ms.Frees)
	c.gauges["GCCPUFraction"] = ms.GCCPUFraction
	c.gauges["GCSys"] = float64(ms.GCSys)
	c.gauges["HeapAlloc"] = float64(ms.HeapAlloc)
	c.gauges["HeapIdle"] = float64(ms.HeapIdle)
	c.gauges["HeapInuse"] = float64(ms.HeapInuse)
	c.gauges["HeapObjects"] = float64(ms.HeapObjects)
	c.gauges["HeapReleased"] = float64(ms.HeapReleased)
	c.gauges["HeapSys"] = float64(ms.HeapSys)
	c.gauges["LastGC"] = float64(ms.LastGC)
	c.gauges["Lookups"] = float64(ms.Lookups)
	c.gauges["MCacheInuse"] = float64(ms.MCacheInuse)
	c.gauges["MCacheSys"] = float64(ms.MCacheSys)
	c.gauges["MSpanInuse"] = float64(ms.MSpanInuse)
	c.gauges["MSpanSys"] = float64(ms.MSpanSys)
	c.gauges["Mallocs"] = float64(ms.Mallocs)
	c.gauges["NextGC"] = float64(ms.NextGC)
	c.gauges["NumForcedGC"] = float64(ms.NumForcedGC)
	c.gauges["NumGC"] = float64(ms.NumGC)
	c.gauges["OtherSys"] = float64(ms.OtherSys)
	c.gauges["PauseTotalNs"] = float64(ms.PauseTotalNs)
	c.gauges["StackInuse"] = float64(ms.StackInuse)
	c.gauges["StackSys"] = float64(ms.StackSys)
	c.gauges["Sys"] = float64(ms.Sys)
	c.gauges["TotalAlloc"] = float64(ms.TotalAlloc)
	c.gauges["RandomValue"] = rand.Float64()
	c.counters["PollCount"]++
}

// Snapshot returns a copy of the currently collected gauges and counters.
func (c *Collector) Snapshot() Snapshot {
	return Snapshot{
		Gauges:   maps.Clone(c.gauges),
		Counters: maps.Clone(c.counters),
	}
}

// ResetPollCount resets the PollCount counter back to zero after a successful report.
func (c *Collector) ResetPollCount() {
	c.counters["PollCount"] = 0
}
