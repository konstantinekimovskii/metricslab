package agent

import (
	"context"
	"log"
	"time"
)

// MetricCollector collects runtime metrics and exposes point-in-time snapshots.
type MetricCollector interface {
	Poll()
	Snapshot() Snapshot
	ResetPollCount()
}

// MetricSender delivers metric snapshots to a remote server.
type MetricSender interface {
	Send(ctx context.Context, snapshot Snapshot) error
}

// Runner orchestrates periodic metric collection and reporting.
type Runner struct {
	pollInterval   time.Duration
	reportInterval time.Duration
	collector      MetricCollector
	sender         MetricSender
}

// NewRunner constructs a Runner with the given poll/report intervals, collector, and sender.
func NewRunner(
	pollInterval time.Duration,
	reportInterval time.Duration,
	collector MetricCollector,
	sender MetricSender,
) *Runner {
	return &Runner{
		pollInterval:   pollInterval,
		reportInterval: reportInterval,
		collector:      collector,
		sender:         sender,
	}
}

// Run executes the poll and report loop until ctx is canceled.
func (r *Runner) Run(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	r.collector.Poll()

	pollTicker := time.NewTicker(r.pollInterval)
	defer pollTicker.Stop()

	reportTicker := time.NewTicker(r.reportInterval)
	defer reportTicker.Stop()

	for {
		if ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-pollTicker.C:
			r.collector.Poll()
		case <-reportTicker.C:
			snap := r.collector.Snapshot()
			if err := r.sender.Send(ctx, snap); err != nil {
				log.Printf("failed to send metrics: %v", err)
				continue
			}
			r.collector.ResetPollCount()
		}
	}
}
