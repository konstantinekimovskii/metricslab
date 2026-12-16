package agent

import (
	"log"
	"time"

	"github.com/konstantinekimovskii/metricslab/internal/config"
)

// Runner orchestrates periodic metric collection and reporting.
type Runner struct {
	pollInterval   time.Duration
	reportInterval time.Duration
	collector      *Collector
	sender         *Sender
}

// NewRunner constructs a Runner from configuration, collector, and sender.
func NewRunner(cfg config.Agent, collector *Collector, sender *Sender) *Runner {
	return &Runner{
		pollInterval:   cfg.PollInterval,
		reportInterval: cfg.ReportInterval,
		collector:      collector,
		sender:         sender,
	}
}

// Run executes the poll/report loop using time.Sleep.
func (r *Runner) Run() {
	lastReport := time.Now()
	for {
		r.collector.Poll()
		time.Sleep(r.pollInterval)
		if time.Since(lastReport) >= r.reportInterval {
			snap := r.collector.Snapshot()
			if err := r.sender.Send(snap); err != nil {
				log.Printf("failed to send metrics: %v", err)
			} else {
				r.collector.ResetPollCount()
			}
			lastReport = time.Now()
		}
	}
}
