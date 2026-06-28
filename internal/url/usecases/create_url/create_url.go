package create_url

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/handrolled/canary/internal/url/domain"
	"github.com/handrolled/canary/pkg/result"
)

const (
	defaultInterval                = 30
	defaultResponseTimeThresholdMs = 3000
	defaultPingTimeoutMs           = 10000
)

type URLRepository interface {
	ExistsByAddress(address string) (bool, error)
}

// TxRepository is the interface the transaction exposes for the atomic URL + schedule creation.
type TxRepository interface {
	Save(u domain.URL) (domain.URL, error)
	CreateSchedule(urlID string, interval, thresholdValue, responseTimeThresholdMs, pingTimeoutMs int) error
}

type TxManager interface {
	WithTx(fn func(TxRepository) error) error
}

type UseCase struct {
	repo      URLRepository
	txManager TxManager
}

func New(repo URLRepository, txManager TxManager) *UseCase {
	return &UseCase{repo: repo, txManager: txManager}
}

func (uc *UseCase) Execute(dto CreateURLDto) result.Result[CreateURLOutput] {
	address, err := normalize(dto.Address)
	if err != nil {
		return result.Result[CreateURLOutput]{Err: ErrInvalidAddress}
	}

	interval := dto.Interval
	if interval == 0 {
		interval = defaultInterval
	}
	if interval < 10 {
		return result.Result[CreateURLOutput]{Err: ErrIntervalTooLow}
	}

	if dto.ThresholdValue < 1 {
		return result.Result[CreateURLOutput]{Err: ErrInvalidThresholdValue}
	}

	responseTimeMs := dto.ResponseTimeThresholdMs
	if responseTimeMs == 0 {
		responseTimeMs = defaultResponseTimeThresholdMs
	}

	pingTimeoutMs := dto.PingTimeoutMs
	if pingTimeoutMs == 0 {
		pingTimeoutMs = defaultPingTimeoutMs
	}

	exists, err := uc.repo.ExistsByAddress(address)
	if err != nil {
		return result.Result[CreateURLOutput]{Err: fmt.Errorf("%w: %s", ErrPersistenceFailed, err)}
	}
	if exists {
		return result.Result[CreateURLOutput]{Err: ErrDuplicateAddress}
	}

	var saved domain.URL
	if err := uc.txManager.WithTx(func(tx TxRepository) error {
		var txErr error
		saved, txErr = tx.Save(domain.NewURL(address, interval, dto.ThresholdValue))
		if txErr != nil {
			return txErr
		}
		return tx.CreateSchedule(saved.ID, interval, dto.ThresholdValue, responseTimeMs, pingTimeoutMs)
	}); err != nil {
		return result.Result[CreateURLOutput]{Err: fmt.Errorf("%w: %s", ErrPersistenceFailed, err)}
	}

	return result.Result[CreateURLOutput]{
		Value: CreateURLOutput{
			ID:             saved.ID,
			Address:        saved.Address,
			Interval:       saved.Interval,
			ThresholdValue: saved.ThresholdValue,
			Status:         string(*saved.CurrentStatus),
		},
	}
}

func normalize(raw string) (string, error) {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || parsed.Host == "" {
		return "", ErrInvalidAddress
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", ErrInvalidAddress
	}
	parsed.Host = strings.ToLower(parsed.Host)
	return parsed.String(), nil
}
