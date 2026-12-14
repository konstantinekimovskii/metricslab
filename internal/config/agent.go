package config

import "time"

const (
	defaultServerURL      = "http://localhost:8080"
	defaultPollInterval   = 2 * time.Second
	defaultReportInterval = 10 * time.Second
)

// Agent holds runtime configuration for the metrics agent.
type Agent struct {
	ServerURL      string
	PollInterval   time.Duration
	ReportInterval time.Duration
}

// NewAgent returns the default Agent configuration.
func NewAgent() Agent {
	return Agent{
		ServerURL:      defaultServerURL,
		PollInterval:   defaultPollInterval,
		ReportInterval: defaultReportInterval,
	}
}
