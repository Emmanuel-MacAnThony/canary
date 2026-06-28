package processresult

import (
	urldomain "github.com/handrolled/canary/internal/url/domain"
	"github.com/handrolled/canary/internal/monitor/domain"
)

type ScheduleRepository interface {
	GetByURLID(urlID string) (domain.URLSchedule, error)
}

type URLRepository interface {
	GetCurrentStatus(urlID string) (urldomain.Status, error)
}

type TxRepository interface {
	SavePingResult(result domain.PingResult) error
	UpdateScheduleAfterPing(urlID string, interval, consecutiveFails int) error
	UpdateURLStatus(urlID string, status urldomain.Status) error
	InsertAlert(urlID string, oldStatus, newStatus urldomain.Status) error
}

type TxManager interface {
	WithTx(fn func(TxRepository) error) error
}

type UseCase struct {
	scheduleRepo ScheduleRepository
	urlRepo      URLRepository
	txManager    TxManager
}

func NewUseCase(scheduleRepo ScheduleRepository, urlRepo URLRepository, txManager TxManager) *UseCase {
	return &UseCase{
		scheduleRepo: scheduleRepo,
		urlRepo:      urlRepo,
		txManager:    txManager,
	}
}

func (uc *UseCase) Execute(pingResult domain.PingResult) error {
	schedule, err := uc.scheduleRepo.GetByURLID(pingResult.URLID)
	if err != nil {
		return ErrScheduleNotFound
	}

	currentStatus, err := uc.urlRepo.GetCurrentStatus(pingResult.URLID)
	if err != nil {
		return ErrURLNotFound
	}

	transition := domain.Evaluate(
		pingResult,
		currentStatus,
		schedule.ConsecutiveFailures,
		schedule.ThresholdValue,
		schedule.ResponseTimeThresholdMs,
	)

	err = uc.txManager.WithTx(func(tx TxRepository) error {
		if err := tx.SavePingResult(pingResult); err != nil {
			return err
		}
		if err := tx.UpdateScheduleAfterPing(pingResult.URLID, schedule.Interval, transition.NewConsecutiveFails); err != nil {
			return err
		}
		if err := tx.UpdateURLStatus(pingResult.URLID, transition.NewStatus); err != nil {
			return err
		}
		if transition.ShouldAlert {
			if err := tx.InsertAlert(pingResult.URLID, currentStatus, transition.NewStatus); err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return ErrPersistenceFailed
	}

	return nil
}
