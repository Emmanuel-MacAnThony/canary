package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	monitorinfra "github.com/handrolled/canary/internal/monitor/infra"
	"github.com/handrolled/canary/internal/monitor/engine"
	getdueurls "github.com/handrolled/canary/internal/monitor/usecases/get_due_urls"
	processresult "github.com/handrolled/canary/internal/monitor/usecases/process_result"
)

const (
	pollInterval   = 5 * time.Second
	stuckThreshold = 2 * time.Minute
	numWorkers     = 10
)

func setupMonitorEngine(ctx context.Context, pool *pgxpool.Pool) *engine.Engine {
	scheduleRepo := monitorinfra.NewPostgresScheduleRepository(ctx, pool)
	urlRepo      := monitorinfra.NewPostgresURLRepository(ctx, pool)
	txManager    := monitorinfra.NewPostgresTxManager(ctx, pool)

	getDueURLs    := getdueurls.NewUseCase(scheduleRepo, stuckThreshold)
	processResult := processresult.NewUseCase(scheduleRepo, urlRepo, txManager)

	scheduler       := engine.NewScheduler(getDueURLs, pollInterval)
	workerPool      := engine.NewWorkerPool(numWorkers, monitorinfra.NewHTTPPinger())
	resultProcessor := engine.NewResultProcessor(processResult)

	return engine.NewEngine(scheduler, workerPool, resultProcessor)
}
