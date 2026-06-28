package get_ping_results

import (
	"errors"

	"github.com/handrolled/canary/internal/monitor/domain"
	"github.com/handrolled/canary/pkg/result"
)

const defaultLimit = 50

var ErrFetchFailed = errors.New("failed to fetch ping results")

type PingResultRepository interface {
	GetRecent(urlID string, limit int) ([]domain.PingResult, error)
}

type UseCase struct {
	repo PingResultRepository
}

func New(repo PingResultRepository) *UseCase {
	return &UseCase{repo: repo}
}

func (uc *UseCase) Execute(urlID string, limit int) result.Result[[]domain.PingResult] {
	if limit <= 0 {
		limit = defaultLimit
	}
	results, err := uc.repo.GetRecent(urlID, limit)
	if err != nil {
		return result.Result[[]domain.PingResult]{Err: ErrFetchFailed}
	}
	return result.Result[[]domain.PingResult]{Value: results}
}
