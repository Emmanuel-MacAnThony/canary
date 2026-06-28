package engine

import (
	"context"

	"github.com/handrolled/canary/internal/monitor/domain"
)

type Engine struct {
	scheduler       *Scheduler
	workerPool      *WorkerPool
	resultProcessor *ResultProcessor
	jobs            chan domain.URLSchedule
	results         chan domain.PingResult
}

func NewEngine(scheduler *Scheduler, workerPool *WorkerPool, resultProcessor *ResultProcessor) *Engine {
	return &Engine{
		scheduler:       scheduler,
		workerPool:      workerPool,
		resultProcessor: resultProcessor,
		jobs:            make(chan domain.URLSchedule, 500),
		results:         make(chan domain.PingResult, 100),
	}
}

func (e *Engine) Start(ctx context.Context) {
	go e.scheduler.Run(ctx, e.jobs)
	e.workerPool.Start(ctx, e.jobs, e.results)
	go e.resultProcessor.Run(ctx, e.results)
}
