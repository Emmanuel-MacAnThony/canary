package engine

import (
	"context"
	"log/slog"
	"time"

	"github.com/handrolled/canary/internal/monitor/domain"
	"github.com/handrolled/canary/pkg/result"
)

type DueURLsFetcher interface {
	Execute() result.Result[[]domain.URLSchedule]
}

type Scheduler struct {
	fetcher      DueURLsFetcher
	pollInterval time.Duration
}

func NewScheduler(fetcher DueURLsFetcher, pollInterval time.Duration) *Scheduler {
	return &Scheduler{fetcher: fetcher, pollInterval: pollInterval}
}

func (s *Scheduler) Run(ctx context.Context, jobs chan<- domain.URLSchedule) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.poll(jobs)
		}
	}
}

func (s *Scheduler) poll(jobs chan<- domain.URLSchedule) {
	res := s.fetcher.Execute()
	if res.Err != nil {
		slog.Error("scheduler: failed to fetch due URLs", "err", res.Err)
		return
	}

	for _, schedule := range res.Value {
		select {
		case jobs <- schedule:
		default:
			slog.Warn("scheduler: jobs channel full, dropping URL", "url_id", schedule.URLID)
		}
	}
}
