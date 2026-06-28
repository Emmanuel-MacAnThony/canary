package engine

import (
	"context"

	"github.com/handrolled/canary/internal/monitor/domain"
)

type Pinger interface {
	Ping(schedule domain.URLSchedule) domain.PingResult
}

type WorkerPool struct {
	numWorkers int
	pinger     Pinger
}

func NewWorkerPool(numWorkers int, pinger Pinger) *WorkerPool {
	return &WorkerPool{numWorkers: numWorkers, pinger: pinger}
}

func (wp *WorkerPool) Start(ctx context.Context, jobs <-chan domain.URLSchedule, results chan<- domain.PingResult) {
	for range wp.numWorkers {
		go wp.work(ctx, jobs, results)
	}
}

func (wp *WorkerPool) work(ctx context.Context, jobs <-chan domain.URLSchedule, results chan<- domain.PingResult) {
	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}
			result := wp.pinger.Ping(job)
			select {
			case results <- result:
			case <-ctx.Done():
				return
			}
		}
	}
}
