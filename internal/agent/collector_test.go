package agent_test

import (
	"testing"

	"github.com/konstantinekimovskii/metricslab/internal/agent"
)

func TestCollector_Poll(t *testing.T) {
	expectedGauges := []string{
		"Alloc",
		"BuckHashSys",
		"Frees",
		"GCCPUFraction",
		"GCSys",
		"HeapAlloc",
		"HeapIdle",
		"HeapInuse",
		"HeapObjects",
		"HeapReleased",
		"HeapSys",
		"LastGC",
		"Lookups",
		"MCacheInuse",
		"MCacheSys",
		"MSpanInuse",
		"MSpanSys",
		"Mallocs",
		"NextGC",
		"NumForcedGC",
		"NumGC",
		"OtherSys",
		"PauseTotalNs",
		"StackInuse",
		"StackSys",
		"Sys",
		"TotalAlloc",
		"RandomValue",
	}

	c := agent.NewCollector()
	c.Poll()
	c.Poll()

	snap := c.Snapshot()

	if len(snap.Gauges) != len(expectedGauges) {
		t.Fatalf("got %d gauges, want %d", len(snap.Gauges), len(expectedGauges))
	}
	for _, name := range expectedGauges {
		if _, ok := snap.Gauges[name]; !ok {
			t.Errorf("missing expected gauge %q", name)
		}
	}

	if got := snap.Counters["PollCount"]; got != 2 {
		t.Errorf("PollCount = %d, want 2", got)
	}

	// Verify Snapshot returns independent map copies.
	origAlloc := snap.Gauges["Alloc"]
	snap.Gauges["Alloc"] = -1
	snap.Counters["PollCount"] = 999

	nextSnap := c.Snapshot()
	if nextSnap.Gauges["Alloc"] != origAlloc {
		t.Errorf("mutating snapshot affected collector gauges: got %v, want %v", nextSnap.Gauges["Alloc"], origAlloc)
	}
	if nextSnap.Counters["PollCount"] != 2 {
		t.Errorf("mutating snapshot affected collector counters: got %d, want 2", nextSnap.Counters["PollCount"])
	}
}

func TestCollector_ResetPollCount(t *testing.T) {
	c := agent.NewCollector()
	c.Poll()

	if got := c.Snapshot().Counters["PollCount"]; got != 1 {
		t.Fatalf("PollCount before reset = %d, want 1", got)
	}

	c.ResetPollCount()

	if got := c.Snapshot().Counters["PollCount"]; got != 0 {
		t.Errorf("PollCount after reset = %d, want 0", got)
	}
}
