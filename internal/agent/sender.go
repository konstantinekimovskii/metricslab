package agent

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	models "github.com/konstantinekimovskii/metricslab/internal/model"
)

const defaultRequestTimeout = 5 * time.Second

// Sender delivers collected metric snapshots to the metrics server over HTTP.
type Sender struct {
	serverURL string
	client    *http.Client
}

// NewSender creates a Sender targeting serverURL with an optional HTTP client.
func NewSender(serverURL string, client *http.Client) *Sender {
	if client == nil {
		client = &http.Client{Timeout: defaultRequestTimeout}
	}
	return &Sender{
		serverURL: serverURL,
		client:    client,
	}
}

// Send reports all gauges and counters in snapshot to the server.
func (s *Sender) Send(ctx context.Context, snapshot Snapshot) error {
	for name, val := range snapshot.Gauges {
		err := s.sendMetric(ctx, models.Gauge, name, strconv.FormatFloat(val, 'f', -1, 64))
		if err != nil {
			return err
		}
	}

	for name, val := range snapshot.Counters {
		err := s.sendMetric(ctx, models.Counter, name, strconv.FormatInt(val, 10))
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Sender) sendMetric(ctx context.Context, metricType, name, value string) error {
	url := fmt.Sprintf("%s/update/%s/%s/%s", s.serverURL, metricType, name, value)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, http.NoBody)
	if err != nil {
		return fmt.Errorf("create request for %s/%s: %w", metricType, name, err)
	}
	req.Header.Set("Content-Type", "text/plain")
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("send metric %s/%s: %w", metricType, name, err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d for %s/%s", resp.StatusCode, metricType, name)
	}
	return nil
}
