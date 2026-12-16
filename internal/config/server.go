package config

import (
	"errors"
	"flag"
	"fmt"
	"strings"
)

const defaultServerAddr = "localhost:8080"

// Server holds runtime configuration for the metrics HTTP server.
type Server struct {
	Addr string
}

// ParseServer parses server CLI flags from args.
func ParseServer(args []string) (Server, error) {
	var cfg Server

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.StringVar(&cfg.Addr, "a", defaultServerAddr, "HTTP server endpoint")
	if err := fs.Parse(args); err != nil {
		return Server{}, err
	}
	if fs.NArg() > 0 {
		return Server{}, fmt.Errorf("unexpected arguments: %v", fs.Args())
	}

	cfg.Addr = strings.TrimSpace(cfg.Addr)
	if cfg.Addr == "" {
		return Server{}, errors.New("server address is required")
	}

	return cfg, nil
}
