package engine_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/handrolled/canary/internal/monitor/domain"
	"github.com/handrolled/canary/internal/monitor/engine"
)

type stubProcessor struct {
	calls atomic.Int32
	err   error
}

func (p *stubProcessor) Execute(result domain.PingResult) error {
	p.calls.Add(1)
	return p.err
}

func TestResultProcessor_ExecutesOnResult(t *testing.T) {
	processor := &stubProcessor{}
	results := make(chan domain.PingResult, 1)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rp := engine.NewResultProcessor(processor)
	go rp.Run(ctx, results)

	results <- domain.PingResult{URLID: "url-1"}

	time.Sleep(10 * time.Millisecond)

	if processor.calls.Load() == 0 {
		t.Error("expected Execute to be called at least once")
	}
}

func TestResultProcessor_ProcessesMultipleResults(t *testing.T) {
	processor := &stubProcessor{err: errors.New("db down")}
	results := make(chan domain.PingResult, 10)

	ctx, cancel := context.WithCancel(context.Background())

	rp := engine.NewResultProcessor(processor)

	done := make(chan struct{})
	go func() {
		rp.Run(ctx, results)
		close(done)
	}()

	results <- domain.PingResult{URLID: "url-1"}
	results <- domain.PingResult{URLID: "url-2"}

	time.Sleep(10 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("result processor did not stop after context cancellation")
	}

	if processor.calls.Load() < 2 {
		t.Errorf("expected at least 2 Execute calls despite errors, got %d", processor.calls.Load())
	}
}

func TestResultProcessor_StopsOnContextCancellation(t *testing.T) {
	processor := &stubProcessor{}
	results := make(chan domain.PingResult)

	ctx, cancel := context.WithCancel(context.Background())

	rp := engine.NewResultProcessor(processor)

	done := make(chan struct{})
	go func() {
		rp.Run(ctx, results)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("result processor did not stop after context cancellation")
	}
}
