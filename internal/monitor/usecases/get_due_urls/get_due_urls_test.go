package getdueurls_test

import (
	"errors"
	"testing"
	"time"

	"github.com/handrolled/canary/internal/monitor/domain"
	getdueurls "github.com/handrolled/canary/internal/monitor/usecases/get_due_urls"
)

type stubRepo struct {
	schedules []domain.URLSchedule
	err       error
}

func (s *stubRepo) FetchAndMarkInFlight(stuckThreshold time.Duration) ([]domain.URLSchedule, error) {
	return s.schedules, s.err
}

func TestGetDueURLs(t *testing.T) {
	t.Run("returns schedules from repository", func(t *testing.T) {
		schedules := []domain.URLSchedule{
			{URLID: "abc"},
			{URLID: "def"},
		}
		uc := getdueurls.NewUseCase(&stubRepo{schedules: schedules}, 2*time.Minute)

		result := uc.Execute()

		if result.Err != nil {
			t.Fatalf("expected no error got %v", result.Err)
		}
		if len(result.Value) != 2 {
			t.Errorf("expected 2 schedules got %d", len(result.Value))
		}
	})

	t.Run("returns error when repository fails", func(t *testing.T) {
		uc := getdueurls.NewUseCase(&stubRepo{err: errors.New("db error")}, 2*time.Minute)

		result := uc.Execute()

		if result.Err == nil {
			t.Error("expected error got nil")
		}
	})
}
