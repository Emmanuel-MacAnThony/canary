package create_url_test

import (
	"errors"
	"testing"

	"github.com/handrolled/canary/internal/url/domain"
	"github.com/handrolled/canary/internal/url/usecases/create_url"
)

type stubURLRepo struct {
	exists bool
}

func (s *stubURLRepo) ExistsByAddress(_ string) (bool, error) {
	return s.exists, nil
}

type stubTxRepo struct {
	saveErr     error
	scheduleErr error
}

func (s *stubTxRepo) Save(u domain.URL) (domain.URL, error) {
	if s.saveErr != nil {
		return domain.URL{}, s.saveErr
	}
	u.ID = "stub-id"
	return u, nil
}

func (s *stubTxRepo) CreateSchedule(_ string, _, _, _, _ int) error {
	return s.scheduleErr
}

type stubTxManager struct {
	txRepo *stubTxRepo
}

func (m *stubTxManager) WithTx(fn func(create_url.TxRepository) error) error {
	return fn(m.txRepo)
}

func newUseCase(urlRepo *stubURLRepo, txRepo *stubTxRepo) *create_url.UseCase {
	return create_url.New(urlRepo, &stubTxManager{txRepo: txRepo})
}

func TestCreateURL_HappyPath(t *testing.T) {
	result := newUseCase(&stubURLRepo{}, &stubTxRepo{}).Execute(create_url.CreateURLDto{
		Address:        "https://example.com",
		Interval:       30,
		ThresholdValue: 3,
	})

	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.Value.ID == "" {
		t.Error("expected ID to be set")
	}
	if result.Value.Address != "https://example.com" {
		t.Errorf("got address %q, want %q", result.Value.Address, "https://example.com")
	}
	if result.Value.Interval != 30 {
		t.Errorf("got interval %d, want 30", result.Value.Interval)
	}
	if result.Value.Status != "PENDING" {
		t.Errorf("got status %q, want PENDING", result.Value.Status)
	}
}

func TestCreateURL_DefaultsInterval(t *testing.T) {
	result := newUseCase(&stubURLRepo{}, &stubTxRepo{}).Execute(create_url.CreateURLDto{
		Address:        "https://example.com",
		ThresholdValue: 3,
	})

	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.Value.Interval != 30 {
		t.Errorf("expected default interval 30, got %d", result.Value.Interval)
	}
}

func TestCreateURL_NormalizesAddress(t *testing.T) {
	result := newUseCase(&stubURLRepo{}, &stubTxRepo{}).Execute(create_url.CreateURLDto{
		Address:        "https://EXAMPLE.COM/path",
		Interval:       30,
		ThresholdValue: 3,
	})

	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.Value.Address != "https://example.com/path" {
		t.Errorf("got %q, want normalized %q", result.Value.Address, "https://example.com/path")
	}
}

func TestCreateURL_InvalidAddress(t *testing.T) {
	cases := []struct {
		name    string
		address string
	}{
		{"empty", ""},
		{"no scheme", "example.com"},
		{"ftp scheme", "ftp://example.com"},
		{"no host", "https://"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := newUseCase(&stubURLRepo{}, &stubTxRepo{}).Execute(create_url.CreateURLDto{
				Address:        tc.address,
				Interval:       30,
				ThresholdValue: 3,
			})
			if !errors.Is(result.Err, create_url.ErrInvalidAddress) {
				t.Errorf("got %v, want ErrInvalidAddress", result.Err)
			}
		})
	}
}

func TestCreateURL_IntervalTooLow(t *testing.T) {
	result := newUseCase(&stubURLRepo{}, &stubTxRepo{}).Execute(create_url.CreateURLDto{
		Address:        "https://example.com",
		Interval:       5,
		ThresholdValue: 3,
	})

	if !errors.Is(result.Err, create_url.ErrIntervalTooLow) {
		t.Errorf("got %v, want ErrIntervalTooLow", result.Err)
	}
}

func TestCreateURL_InvalidThresholdValue(t *testing.T) {
	cases := []struct {
		name      string
		threshold int
	}{
		{"zero", 0},
		{"negative", -1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := newUseCase(&stubURLRepo{}, &stubTxRepo{}).Execute(create_url.CreateURLDto{
				Address:        "https://example.com",
				Interval:       30,
				ThresholdValue: tc.threshold,
			})
			if !errors.Is(result.Err, create_url.ErrInvalidThresholdValue) {
				t.Errorf("got %v, want ErrInvalidThresholdValue", result.Err)
			}
		})
	}
}

func TestCreateURL_DuplicateAddress(t *testing.T) {
	result := newUseCase(&stubURLRepo{exists: true}, &stubTxRepo{}).Execute(create_url.CreateURLDto{
		Address:        "https://example.com",
		Interval:       30,
		ThresholdValue: 3,
	})

	if !errors.Is(result.Err, create_url.ErrDuplicateAddress) {
		t.Errorf("got %v, want ErrDuplicateAddress", result.Err)
	}
}

func TestCreateURL_PersistenceFailed(t *testing.T) {
	result := newUseCase(&stubURLRepo{}, &stubTxRepo{saveErr: errors.New("connection refused")}).Execute(create_url.CreateURLDto{
		Address:        "https://example.com",
		Interval:       30,
		ThresholdValue: 3,
	})

	if !errors.Is(result.Err, create_url.ErrPersistenceFailed) {
		t.Errorf("got %v, want ErrPersistenceFailed", result.Err)
	}
}

func TestCreateURL_ScheduleCreationFailed(t *testing.T) {
	result := newUseCase(&stubURLRepo{}, &stubTxRepo{scheduleErr: errors.New("db error")}).Execute(create_url.CreateURLDto{
		Address:        "https://example.com",
		Interval:       30,
		ThresholdValue: 3,
	})

	if !errors.Is(result.Err, create_url.ErrPersistenceFailed) {
		t.Errorf("got %v, want ErrPersistenceFailed", result.Err)
	}
}
