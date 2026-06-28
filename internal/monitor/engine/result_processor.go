package engine

import (
	"context"
	"log/slog"

	"github.com/handrolled/canary/internal/monitor/domain"
)

type PingResultProcessor interface {
	Execute(result domain.PingResult) error
}

type ResultProcessor struct {
	processor PingResultProcessor
}

func NewResultProcessor(processor PingResultProcessor) *ResultProcessor {
	return &ResultProcessor{processor: processor}
}

func (rp *ResultProcessor) Run(ctx context.Context, results <-chan domain.PingResult) {
	for {
		select {
		case <-ctx.Done():
			return
		case result, ok := <-results:
			if !ok {
				return
			}
			if err := rp.processor.Execute(result); err != nil {
				slog.Error("result processor: failed to process ping result", "url_id", result.URLID, "err", err)
			}
		}
	}
}
