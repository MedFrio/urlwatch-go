package pool

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"urlwatch/internal/domain"
)

type mockChecker struct {
	delay      time.Duration
	active     atomic.Int64
	maxActive  atomic.Int64
	blockUntil context.Context
}

func (m *mockChecker) Check(ctx context.Context, rawURL string) domain.CheckResult {
	current := m.active.Add(1)
	for {
		maximum := m.maxActive.Load()
		if current <= maximum || m.maxActive.CompareAndSwap(maximum, current) {
			break
		}
	}
	defer m.active.Add(-1)

	if m.blockUntil != nil {
		<-ctx.Done()
		return domain.CheckResult{URL: rawURL, OK: false, Error: ctx.Err().Error()}
	}

	select {
	case <-ctx.Done():
		return domain.CheckResult{URL: rawURL, OK: false, Error: ctx.Err().Error()}
	case <-time.After(m.delay):
		return domain.CheckResult{URL: rawURL, StatusCode: 200, OK: true, LatencyMS: m.delay.Milliseconds()}
	}
}

func TestRunnerBoundsConcurrency(t *testing.T) {
	checker := &mockChecker{delay: 20 * time.Millisecond}
	runner := Runner{
		Checker: checker,
		NewID:   func() string { return "b_test" },
	}

	urls := []string{
		"https://a.example",
		"https://b.example",
		"https://c.example",
		"https://d.example",
		"https://e.example",
	}

	batch, err := runner.Run(context.Background(), urls, domain.Options{Concurrency: 2, TimeoutMS: 1000})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if batch.ID != "b_test" || batch.Summary.Total != len(urls) || batch.Summary.Up != len(urls) {
		t.Fatalf("unexpected batch: %+v", batch)
	}
	if got := checker.maxActive.Load(); got > 2 {
		t.Fatalf("max concurrency = %d, want <= 2", got)
	}
}

func TestRunnerPerURLTimeout(t *testing.T) {
	checker := &mockChecker{blockUntil: context.Background()}
	runner := Runner{Checker: checker}

	batch, err := runner.Run(
		context.Background(),
		[]string{"https://slow.example"},
		domain.Options{Concurrency: 1, TimeoutMS: 100},
	)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if batch.Summary.Down != 1 || batch.Results[0].Error == "" {
		t.Fatalf("expected timed out result, got %+v", batch)
	}
}
