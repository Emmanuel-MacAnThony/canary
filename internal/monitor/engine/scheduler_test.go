package engine_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/handrolled/canary/internal/monitor/domain"
	"github.com/handrolled/canary/internal/monitor/engine"
	"github.com/handrolled/canary/pkg/result"
)

type stubFetcher struct {
	schedules []domain.URLSchedule
	err       error
	calls     int
}

func (s *stubFetcher) Execute() result.Result[[]domain.URLSchedule] {
	s.calls++
	if s.err != nil {
		return result.Result[[]domain.URLSchedule]{Err: s.err}
	}
	return result.Result[[]domain.URLSchedule]{Value: s.schedules}
}

func TestScheduler_SendsDueURLsToJobsChannel(t *testing.T) {
	fetcher := &stubFetcher{
		schedules: []domain.URLSchedule{{URLID: "url-1"}, {URLID: "url-2"}},
	}

	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan domain.URLSchedule, 10)

	s := engine.NewScheduler(fetcher, time.Millisecond)
	go s.Run(ctx, jobs)

	time.Sleep(10 * time.Millisecond)
	cancel()

	got := map[string]bool{}
	for len(jobs) > 0 {
		j := <-jobs
		got[j.URLID] = true
	}

	if !got["url-1"] || !got["url-2"] {
		t.Errorf("missing expected URL IDs in jobs channel: %v", got)
	}
}

func TestScheduler_DoesNotBlockWhenChannelFull(t *testing.T) {
	fetcher := &stubFetcher{
		schedules: []domain.URLSchedule{{URLID: "url-1"}, {URLID: "url-2"}, {URLID: "url-3"}},
	}

	ctx, cancel := context.WithCancel(context.Background())

	// unbuffered — no worker reading from the other side
	jobs := make(chan domain.URLSchedule)

	s := engine.NewScheduler(fetcher, time.Millisecond)

	done := make(chan struct{})
	go func() {
		s.Run(ctx, jobs)
		close(done)
	}()

	time.Sleep(10 * time.Millisecond)
	cancel()

	// if the scheduler blocked on jobs <- schedule, Run() never returns,
	// done never closes, and this select hits the timeout
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler blocked on a full channel instead of dropping")
	}
}

func TestScheduler_ContinuesOnFetchError(t *testing.T) {
	fetcher := &stubFetcher{err: errors.New("db down")}

	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan domain.URLSchedule, 10)

	s := engine.NewScheduler(fetcher, time.Millisecond)

	done := make(chan struct{})
	go func() {
		s.Run(ctx, jobs)
		close(done)
	}()

	time.Sleep(10 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop after context cancellation")
	}

	if fetcher.calls < 2 {
		t.Errorf("expected multiple poll attempts after error, got %d", fetcher.calls)
	}
}

func TestScheduler_StopsOnContextCancellation(t *testing.T) {
	fetcher := &stubFetcher{}

	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan domain.URLSchedule, 10)

	s := engine.NewScheduler(fetcher, time.Millisecond)

	done := make(chan struct{})
	go func() {
		s.Run(ctx, jobs)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop after context cancellation")
	}
}
