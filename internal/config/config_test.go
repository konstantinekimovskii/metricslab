package config_test

import (
	"errors"
	"flag"
	"testing"
	"time"

	"github.com/konstantinekimovskii/metricslab/internal/config"
)

func TestParseServer(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantAddr string
		wantErr  bool
	}{
		{
			name:     "defaults when no flags provided",
			args:     nil,
			wantAddr: "localhost:8080",
		},
		{
			name:     "custom address with equals",
			args:     []string{"-a=localhost:9090"},
			wantAddr: "localhost:9090",
		},
		{
			name:     "custom address with space and trim",
			args:     []string{"-a", " :8081 "},
			wantAddr: ":8081",
		},
		{
			name:    "empty address rejected",
			args:    []string{"-a="},
			wantErr: true,
		},
		{
			name:    "whitespace address rejected",
			args:    []string{"-a=   "},
			wantErr: true,
		},
		{
			name:    "unknown flag rejected",
			args:    []string{"-unknown=1"},
			wantErr: true,
		},
		{
			name:    "unexpected positional argument rejected",
			args:    []string{"-a=localhost:8080", "extra"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.ParseServer(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseServer(%v) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if !tt.wantErr && got.Addr != tt.wantAddr {
				t.Errorf("Addr = %q, want %q", got.Addr, tt.wantAddr)
			}
		})
	}

	t.Run("help flag returns flag.ErrHelp", func(t *testing.T) {
		_, err := config.ParseServer([]string{"-h"})
		if !errors.Is(err, flag.ErrHelp) {
			t.Errorf("ParseServer(-h) error = %v, want flag.ErrHelp", err)
		}
	})
}

func TestParseAgent(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    config.Agent
		wantErr bool
	}{
		{
			name: "defaults when no flags provided",
			args: nil,
			want: config.Agent{
				ServerURL:      "http://localhost:8080",
				PollInterval:   2 * time.Second,
				ReportInterval: 10 * time.Second,
			},
		},
		{
			name: "all flags overridden",
			args: []string{"-a=localhost:9090", "-p=3", "-r=15"},
			want: config.Agent{
				ServerURL:      "http://localhost:9090",
				PollInterval:   3 * time.Second,
				ReportInterval: 15 * time.Second,
			},
		},
		{
			name: "address with http scheme and trailing slash trimmed",
			args: []string{"-a=http://127.0.0.1:8082/"},
			want: config.Agent{
				ServerURL:      "http://127.0.0.1:8082",
				PollInterval:   2 * time.Second,
				ReportInterval: 10 * time.Second,
			},
		},
		{
			name: "existing scheme preserved without prepending http",
			args: []string{"-a=https://metrics.local/"},
			want: config.Agent{
				ServerURL:      "https://metrics.local",
				PollInterval:   2 * time.Second,
				ReportInterval: 10 * time.Second,
			},
		},
		{
			name:    "empty address rejected",
			args:    []string{"-a="},
			wantErr: true,
		},
		{
			name:    "zero poll interval rejected",
			args:    []string{"-p=0"},
			wantErr: true,
		},
		{
			name:    "negative report interval rejected",
			args:    []string{"-r=-5"},
			wantErr: true,
		},
		{
			name:    "non-integer interval rejected",
			args:    []string{"-p=2s"},
			wantErr: true,
		},
		{
			name:    "unknown flag rejected",
			args:    []string{"-unknown=1"},
			wantErr: true,
		},
		{
			name:    "unexpected positional argument rejected",
			args:    []string{"-a", "http://localhost:8083", "-r", "4", "true"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.ParseAgent(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseAgent(%v) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseAgent(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}

	t.Run("help flag returns flag.ErrHelp", func(t *testing.T) {
		_, err := config.ParseAgent([]string{"-h"})
		if !errors.Is(err, flag.ErrHelp) {
			t.Errorf("ParseAgent(-h) error = %v, want flag.ErrHelp", err)
		}
	})
}
