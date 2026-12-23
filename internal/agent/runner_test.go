package agent_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/konstantinekimovskii/metricslab/internal/agent"
)

type fakeCollector struct {
	polls   int
	pending int64
	resets  int
	onReset func(resets int)
}

func (c *fakeCollector) Poll() {
	c.polls++
	c.pending++
}

func (c *fakeCollector) Snapshot() agent.Snapshot {
	if c.polls == 0 {
		return agent.Snapshot{
			Gauges:   map[string]float64{},
			Counters: map[string]int64{},
		}
	}
	return agent.Snapshot{
		Gauges:   map[string]float64{"Alloc": 42},
		Counters: map[string]int64{"PollCount": c.pending},
	}
}

func (c *fakeCollector) ResetPollCount() {
	c.pending = 0
	c.resets++
	if c.onReset != nil {
		c.onReset(c.resets)
	}
}

type fakeSender struct {
	sendFn func(call int, snap agent.Snapshot) error
	calls  int
	sent   []agent.Snapshot
}

func (s *fakeSender) Send(_ context.Context, snap agent.Snapshot) error {
	s.calls++
	s.sent = append(s.sent, snap)
	if s.sendFn != nil {
		return s.sendFn(s.calls, snap)
	}
	return nil
}

func TestRunner_ResetsPollCountOnlyAfterSuccessfulSend(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var resetsBeforeSecondSend int
	collector := &fakeCollector{
		onReset: func(resets int) {
			if resets == 1 {
				cancel()
			}
		},
	}
	sender := &fakeSender{
		sendFn: func(call int, _ agent.Snapshot) error {
			if call == 1 {
				return errors.New("temporary network failure")
			}
			resetsBeforeSecondSend = collector.resets
			return nil
		},
	}

	runner := agent.NewRunner(5*time.Millisecond, 15*time.Millisecond, collector, sender)
	runner.Run(ctx)

	if sender.calls < 2 {
		t.Fatalf("Send calls = %d, want at least 2", sender.calls)
	}
	if resetsBeforeSecondSend != 0 {
		t.Errorf("resets before second Send = %d, want 0 (failed Send must not reset PollCount)", resetsBeforeSecondSend)
	}
	if collector.resets != 1 {
		t.Errorf("total ResetPollCount calls = %d, want 1", collector.resets)
	}
	if collector.polls == 0 {
		t.Error("expected at least one Poll call before test finished")
	}
	if sender.sent[1].Counters["PollCount"] < sender.sent[0].Counters["PollCount"] {
		t.Errorf("second Send PollCount = %d, want >= first Send %d",
			sender.sent[1].Counters["PollCount"], sender.sent[0].Counters["PollCount"])
	}
}

func TestRunner_ReportsIndependentOfLongPollInterval(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	collector := &fakeCollector{}
	sender := &fakeSender{
		sendFn: func(call int, _ agent.Snapshot) error {
			if call == 2 {
				cancel()
			}
			return nil
		},
	}

	// pollInterval is much longer than reportInterval: reporting must still happen on reportInterval.
	runner := agent.NewRunner(5*time.Second, 10*time.Millisecond, collector, sender)
	runner.Run(ctx)

	if sender.calls != 2 {
		t.Errorf("Send calls = %d, want 2", sender.calls)
	}
	if collector.polls != 1 {
		t.Errorf("Poll calls = %d, want 1 (initial poll before loop)", collector.polls)
	}
	if got := sender.sent[0].Counters["PollCount"]; got != 1 {
		t.Errorf("first Send PollCount = %d, want 1", got)
	}
	if len(sender.sent[0].Gauges) == 0 {
		t.Error("first Send Gauges is empty, want collected metrics")
	}
	if collector.resets != 2 {
		t.Errorf("ResetPollCount calls = %d, want 2", collector.resets)
	}
}

func TestRunner_StopsWhenContextAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	collector := &fakeCollector{}
	sender := &fakeSender{}

	runner := agent.NewRunner(5*time.Millisecond, 10*time.Millisecond, collector, sender)
	runner.Run(ctx)

	if collector.polls != 0 || sender.calls != 0 || collector.resets != 0 {
		t.Errorf("unexpected activity on canceled ctx: polls=%d calls=%d resets=%d",
			collector.polls, sender.calls, collector.resets)
	}
}

func TestRunner_CancelsPromptlyWhileIdle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	collector := &fakeCollector{}
	sender := &fakeSender{}

	start := time.Now()
	runner := agent.NewRunner(time.Second, 2*time.Second, collector, sender)
	runner.Run(ctx)

	if elapsed := time.Since(start); elapsed >= 200*time.Millisecond {
		t.Errorf("Run took %v after 20ms ctx timeout, want prompt exit from select", elapsed)
	}
	if collector.polls != 1 || sender.calls != 0 {
		t.Errorf("unexpected activity before cancel: polls=%d calls=%d, want polls=1 calls=0", collector.polls, sender.calls)
	}
}
