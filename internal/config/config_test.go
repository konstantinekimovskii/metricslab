// AI-log: Unit tests for ParseServer and ParseAgent CLI flag parsing in iter4.
package config

import (
	"testing"
	"time"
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
			got, err := ParseServer(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseServer(%v) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if !tt.wantErr && got.Addr != tt.wantAddr {
				t.Errorf("Addr = %q, want %q", got.Addr, tt.wantAddr)
			}
		})
	}
}

func TestParseAgent(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Agent
		wantErr bool
	}{
		{
			name: "defaults when no flags provided",
			args: nil,
			want: Agent{
				ServerURL:      "http://localhost:8080",
				PollInterval:   2 * time.Second,
				ReportInterval: 10 * time.Second,
			},
		},
		{
			name: "all flags overridden",
			args: []string{"-a=localhost:9090", "-p=3", "-r=15"},
			want: Agent{
				ServerURL:      "http://localhost:9090",
				PollInterval:   3 * time.Second,
				ReportInterval: 15 * time.Second,
			},
		},
		{
			name: "port-only address normalized to localhost",
			args: []string{"-a=:8081"},
			want: Agent{
				ServerURL:      "http://localhost:8081",
				PollInterval:   2 * time.Second,
				ReportInterval: 10 * time.Second,
			},
		},
		{
			name: "address with http scheme and trailing slash normalized",
			args: []string{"-a=http://127.0.0.1:8082/"},
			want: Agent{
				ServerURL:      "http://127.0.0.1:8082",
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
		{
			name:    "scheme without host rejected",
			args:    []string{"-a=http://"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAgent(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseAgent(%v) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseAgent(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}
