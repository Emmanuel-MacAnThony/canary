package processresult_test

import (
	"errors"
	"testing"

	"github.com/handrolled/canary/internal/monitor/domain"
	processresult "github.com/handrolled/canary/internal/monitor/usecases/process_result"
	urldomain "github.com/handrolled/canary/internal/url/domain"
)

// --- stubs ---

type stubScheduleRepo struct {
	schedule domain.URLSchedule
	err      error
}

func (s *stubScheduleRepo) GetByURLID(urlID string) (domain.URLSchedule, error) {
	return s.schedule, s.err
}

type stubURLRepo struct {
	status urldomain.Status
	err    error
}

func (s *stubURLRepo) GetCurrentStatus(urlID string) (urldomain.Status, error) {
	return s.status, s.err
}

type stubTxRepo struct {
	alertInserted bool
	failWith      error
}

func (s *stubTxRepo) SavePingResult(result domain.PingResult) error        { return s.failWith }
func (s *stubTxRepo) UpdateScheduleAfterPing(urlID string, interval, consecutiveFails int) error {
	return s.failWith
}
func (s *stubTxRepo) UpdateURLStatus(urlID string, status urldomain.Status) error { return s.failWith }
func (s *stubTxRepo) InsertAlert(urlID string, oldStatus, newStatus urldomain.Status) error {
	s.alertInserted = true
	return s.failWith
}

type stubTxManager struct {
	txRepo *stubTxRepo
	err    error
}

func (s *stubTxManager) WithTx(fn func(processresult.TxRepository) error) error {
	if s.err != nil {
		return s.err
	}
	return fn(s.txRepo)
}

// --- helpers ---

func defaultSchedule() domain.URLSchedule {
	return domain.URLSchedule{
		URLID:                   "url-1",
		ConsecutiveFailures:     0,
		ThresholdValue:          3,
		ResponseTimeThresholdMs: 500,
		Interval:                30,
	}
}

func successResult() domain.PingResult {
	return domain.PingResult{
		URLID:          "url-1",
		Reachable:      true,
		StatusCode:     200,
		ResponseTimeMs: 100,
	}
}

// --- tests ---

func TestProcessResult(t *testing.T) {
	t.Run("persists ping result and updates schedule and status", func(t *testing.T) {
		txRepo := &stubTxRepo{}
		uc := processresult.NewUseCase(
			&stubScheduleRepo{schedule: defaultSchedule()},
			&stubURLRepo{status: urldomain.StatusUp},
			&stubTxManager{txRepo: txRepo},
		)

		err := uc.Execute(successResult())

		if err != nil {
			t.Fatalf("expected no error got %v", err)
		}
	})

	t.Run("inserts alert when status changes", func(t *testing.T) {
		txRepo := &stubTxRepo{}
		schedule := defaultSchedule()
		schedule.ConsecutiveFailures = 2

		uc := processresult.NewUseCase(
			&stubScheduleRepo{schedule: schedule},
			&stubURLRepo{status: urldomain.StatusUp},
			&stubTxManager{txRepo: txRepo},
		)

		err := uc.Execute(domain.PingResult{
			URLID:     "url-1",
			Reachable: false,
		})

		if err != nil {
			t.Fatalf("expected no error got %v", err)
		}
		if !txRepo.alertInserted {
			t.Error("expected alert to be inserted on status change")
		}
	})

	t.Run("does not insert alert when status does not change", func(t *testing.T) {
		txRepo := &stubTxRepo{}
		uc := processresult.NewUseCase(
			&stubScheduleRepo{schedule: defaultSchedule()},
			&stubURLRepo{status: urldomain.StatusUp},
			&stubTxManager{txRepo: txRepo},
		)

		err := uc.Execute(successResult())

		if err != nil {
			t.Fatalf("expected no error got %v", err)
		}
		if txRepo.alertInserted {
			t.Error("expected no alert when status unchanged")
		}
	})

	t.Run("returns ErrScheduleNotFound when schedule missing", func(t *testing.T) {
		uc := processresult.NewUseCase(
			&stubScheduleRepo{err: processresult.ErrScheduleNotFound},
			&stubURLRepo{status: urldomain.StatusUp},
			&stubTxManager{txRepo: &stubTxRepo{}},
		)

		err := uc.Execute(successResult())

		if !errors.Is(err, processresult.ErrScheduleNotFound) {
			t.Errorf("expected ErrScheduleNotFound got %v", err)
		}
	})

	t.Run("returns ErrURLNotFound when url missing", func(t *testing.T) {
		uc := processresult.NewUseCase(
			&stubScheduleRepo{schedule: defaultSchedule()},
			&stubURLRepo{err: processresult.ErrURLNotFound},
			&stubTxManager{txRepo: &stubTxRepo{}},
		)

		err := uc.Execute(successResult())

		if !errors.Is(err, processresult.ErrURLNotFound) {
			t.Errorf("expected ErrURLNotFound got %v", err)
		}
	})

	t.Run("returns ErrPersistenceFailed when transaction fails", func(t *testing.T) {
		uc := processresult.NewUseCase(
			&stubScheduleRepo{schedule: defaultSchedule()},
			&stubURLRepo{status: urldomain.StatusUp},
			&stubTxManager{err: errors.New("db error")},
		)

		err := uc.Execute(successResult())

		if !errors.Is(err, processresult.ErrPersistenceFailed) {
			t.Errorf("expected ErrPersistenceFailed got %v", err)
		}
	})
}
