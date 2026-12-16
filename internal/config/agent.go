package config

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"strings"
	"time"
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
	fs.IntVar(&pollSec, "p", 2, "poll interval in seconds")
	fs.IntVar(&reportSec, "r", 10, "report interval in seconds")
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

// normalizeServerURL ensures addr has an HTTP scheme and no trailing slash.
func normalizeServerURL(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", errors.New("server address is required")
	}
	if strings.HasPrefix(addr, ":") {
		addr = "http://localhost" + addr
	} else if !strings.HasPrefix(addr, "http://") && !strings.HasPrefix(addr, "https://") {
		addr = "http://" + addr
	}
	u, err := url.Parse(addr)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid server address %q", addr)
	}
	return strings.TrimRight(addr, "/"), nil
}
