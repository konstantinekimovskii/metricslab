package config

import (
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"
)

const (
	defaultPollIntervalSec   = 2
	defaultReportIntervalSec = 10
)

// Agent holds runtime configuration for the metrics agent.
type Agent struct {
	ServerURL      string
	PollInterval   time.Duration
	ReportInterval time.Duration
}

// ParseAgent parses agent CLI flags (-a, -r, -p) from args.
func ParseAgent(args []string) (Agent, error) {
	var (
		addr      string
		pollSec   int
		reportSec int
	)

	fs := flag.NewFlagSet("agent", flag.ContinueOnError)
	fs.StringVar(&addr, "a", defaultServerAddr, "HTTP server endpoint address")
	fs.IntVar(&pollSec, "p", defaultPollIntervalSec, "poll interval in seconds")
	fs.IntVar(&reportSec, "r", defaultReportIntervalSec, "report interval in seconds")
	if err := fs.Parse(args); err != nil {
		return Agent{}, err
	}
	if fs.NArg() > 0 {
		return Agent{}, fmt.Errorf("unexpected arguments: %v", fs.Args())
	}

	serverURL, err := normalizeServerURL(addr)
	if err != nil {
		return Agent{}, err
	}
	if pollSec <= 0 {
		return Agent{}, errors.New("poll interval must be positive")
	}
	if reportSec <= 0 {
		return Agent{}, errors.New("report interval must be positive")
	}

	return Agent{
		ServerURL:      serverURL,
		PollInterval:   time.Duration(pollSec) * time.Second,
		ReportInterval: time.Duration(reportSec) * time.Second,
	}, nil
}

// normalizeServerURL prepends http:// if no scheme is present and trims trailing slashes.
func normalizeServerURL(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", errors.New("server address is required")
	}
	if !strings.Contains(addr, "://") {
		addr = "http://" + addr
	}
	return strings.TrimRight(addr, "/"), nil
}
