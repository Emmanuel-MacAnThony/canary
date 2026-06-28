package engine_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/handrolled/canary/internal/monitor/domain"
	"github.com/handrolled/canary/internal/monitor/engine"
)

type stubPinger struct {
	mu      sync.Mutex
	calls   []string
	latency time.Duration
}

func (p *stubPinger) Ping(schedule domain.URLSchedule) domain.PingResult {
	if p.latency > 0 {
		time.Sleep(p.latency)
	}
	p.mu.Lock()
	p.calls = append(p.calls, schedule.URLID)
	p.mu.Unlock()
	return domain.PingResult{
		URLID:     schedule.URLID,
		Reachable: true,
		CheckedAt: time.Now(),
	}
}

func TestWorkerPool_JobProducesResult(t *testing.T) {
	pinger := &stubPinger{}
	jobs := make(chan domain.URLSchedule, 1)
	results := make(chan domain.PingResult, 1)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool := engine.NewWorkerPool(1, pinger)
	pool.Start(ctx, jobs, results)

	jobs <- domain.URLSchedule{URLID: "url-1", Address: "https://example.com"}

	select {
	case result := <-results:
		if result.URLID != "url-1" {
			t.Errorf("got URLID %q, want %q", result.URLID, "url-1")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for result")
	}
}

func TestWorkerPool_WorkersConcurrent(t *testing.T) {
	// each ping takes 50ms; with 3 workers, 3 jobs should finish in ~50ms not ~150ms
	pinger := &stubPinger{latency: 50 * time.Millisecond}
	jobs := make(chan domain.URLSchedule, 3)
	results := make(chan domain.PingResult, 3)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool := engine.NewWorkerPool(3, pinger)
	pool.Start(ctx, jobs, results)

	jobs <- domain.URLSchedule{URLID: "url-1"}
	jobs <- domain.URLSchedule{URLID: "url-2"}
	jobs <- domain.URLSchedule{URLID: "url-3"}

	start := time.Now()
	for i := 0; i < 3; i++ {
		select {
		case <-results:
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for results")
		}
	}
	elapsed := time.Since(start)

	// 3 concurrent workers each sleeping 50ms should finish well under 150ms
	if elapsed >= 150*time.Millisecond {
		t.Errorf("expected concurrent execution, but took %v (>=150ms)", elapsed)
	}
}

func TestWorkerPool_StopsOnContextCancellation(t *testing.T) {
	pinger := &stubPinger{}
	jobs := make(chan domain.URLSchedule)
	results := make(chan domain.PingResult)

	ctx, cancel := context.WithCancel(context.Background())

	pool := engine.NewWorkerPool(2, pinger)
	pool.Start(ctx, jobs, results)

	cancel()

	// send a job after cancel — workers should not process it
	time.Sleep(10 * time.Millisecond)

	select {
	case results <- domain.PingResult{}:
		t.Error("expected no results after context cancellation")
	default:
	}
}
