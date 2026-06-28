package getdueurls

import (
	"time"

	"github.com/handrolled/canary/internal/monitor/domain"
	"github.com/handrolled/canary/pkg/result"
)

type ScheduleRepository interface {
	FetchAndMarkInFlight(stuckThreshold time.Duration) ([]domain.URLSchedule, error)
}

type UseCase struct {
	repo           ScheduleRepository
	stuckThreshold time.Duration
}

func NewUseCase(repo ScheduleRepository, stuckThreshold time.Duration) *UseCase {
	return &UseCase{repo: repo, stuckThreshold: stuckThreshold}
}

func (uc *UseCase) Execute() result.Result[[]domain.URLSchedule] {
	schedules, err := uc.repo.FetchAndMarkInFlight(uc.stuckThreshold)
	if err != nil {
		return result.Result[[]domain.URLSchedule]{Err: err}
	}
	return result.Result[[]domain.URLSchedule]{Value: schedules}
}
