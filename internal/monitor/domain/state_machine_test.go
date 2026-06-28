package domain_test

import (
	"testing"

	"github.com/handrolled/canary/internal/monitor/domain"
	urldomain "github.com/handrolled/canary/internal/url/domain"
)

func successPing(responseMs int) domain.PingResult {
	return domain.PingResult{
		Reachable:      true,
		StatusCode:     200,
		ResponseTimeMs: responseMs,
		TimedOut:       false,
	}
}

func failedPing() domain.PingResult {
	return domain.PingResult{
		Reachable:      false,
		StatusCode:     0,
		ResponseTimeMs: 0,
		TimedOut:       false,
	}
}

func timedOutPing() domain.PingResult {
	return domain.PingResult{
		Reachable:      true,
		StatusCode:     0,
		ResponseTimeMs: 10000,
		TimedOut:       true,
	}
}

func serverErrorPing() domain.PingResult {
	return domain.PingResult{
		Reachable:      true,
		StatusCode:     500,
		ResponseTimeMs: 120,
		TimedOut:       false,
	}
}

func TestEvaluate(t *testing.T) {
	const threshold = 3
	const responseTimeThresholdMs = 500

	t.Run("successful ping under response time threshold returns UP", func(t *testing.T) {
		result := domain.Evaluate(successPing(200), urldomain.StatusUp, 0, threshold, responseTimeThresholdMs)

		if result.NewStatus != urldomain.StatusUp {
			t.Errorf("expected UP got %v", result.NewStatus)
		}
		if result.NewConsecutiveFails != 0 {
			t.Errorf("expected 0 consecutive fails got %d", result.NewConsecutiveFails)
		}
	})

	t.Run("successful ping over response time threshold returns DEGRADED", func(t *testing.T) {
		result := domain.Evaluate(successPing(800), urldomain.StatusUp, 0, threshold, responseTimeThresholdMs)

		if result.NewStatus != urldomain.StatusDegraded {
			t.Errorf("expected DEGRADED got %v", result.NewStatus)
		}
	})

	t.Run("successful ping resets consecutive failures", func(t *testing.T) {
		result := domain.Evaluate(successPing(200), urldomain.StatusDown, 2, threshold, responseTimeThresholdMs)

		if result.NewConsecutiveFails != 0 {
			t.Errorf("expected 0 consecutive fails got %d", result.NewConsecutiveFails)
		}
	})

	t.Run("failed ping below threshold does not change status", func(t *testing.T) {
		result := domain.Evaluate(failedPing(), urldomain.StatusUp, 1, threshold, responseTimeThresholdMs)

		if result.NewStatus != urldomain.StatusUp {
			t.Errorf("expected status unchanged got %v", result.NewStatus)
		}
		if result.NewConsecutiveFails != 2 {
			t.Errorf("expected 2 consecutive fails got %d", result.NewConsecutiveFails)
		}
		if result.ShouldAlert {
			t.Error("expected no alert before threshold is reached")
		}
	})

	t.Run("failed ping reaching threshold flips to DOWN", func(t *testing.T) {
		result := domain.Evaluate(failedPing(), urldomain.StatusUp, 2, threshold, responseTimeThresholdMs)

		if result.NewStatus != urldomain.StatusDown {
			t.Errorf("expected DOWN got %v", result.NewStatus)
		}
		if result.NewConsecutiveFails != 3 {
			t.Errorf("expected 3 consecutive fails got %d", result.NewConsecutiveFails)
		}
	})

	t.Run("timed out ping counts as failure", func(t *testing.T) {
		result := domain.Evaluate(timedOutPing(), urldomain.StatusUp, 2, threshold, responseTimeThresholdMs)

		if result.NewStatus != urldomain.StatusDown {
			t.Errorf("expected DOWN got %v", result.NewStatus)
		}
	})

	t.Run("5xx response counts as failure", func(t *testing.T) {
		result := domain.Evaluate(serverErrorPing(), urldomain.StatusUp, 2, threshold, responseTimeThresholdMs)

		if result.NewStatus != urldomain.StatusDown {
			t.Errorf("expected DOWN got %v", result.NewStatus)
		}
	})

	t.Run("status change triggers alert", func(t *testing.T) {
		result := domain.Evaluate(failedPing(), urldomain.StatusUp, 2, threshold, responseTimeThresholdMs)

		if !result.ShouldAlert {
			t.Error("expected alert on status change")
		}
	})

	t.Run("same status does not trigger alert", func(t *testing.T) {
		result := domain.Evaluate(failedPing(), urldomain.StatusDown, 3, threshold, responseTimeThresholdMs)

		if result.ShouldAlert {
			t.Error("expected no alert when status unchanged")
		}
	})

	t.Run("recovery from DOWN to UP triggers alert", func(t *testing.T) {
		result := domain.Evaluate(successPing(200), urldomain.StatusDown, 3, threshold, responseTimeThresholdMs)

		if result.NewStatus != urldomain.StatusUp {
			t.Errorf("expected UP got %v", result.NewStatus)
		}
		if !result.ShouldAlert {
			t.Error("expected alert on recovery")
		}
	})
}
