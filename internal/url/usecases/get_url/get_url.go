package get_url

import (
	"errors"

	"github.com/handrolled/canary/internal/url/domain"
	"github.com/handrolled/canary/pkg/result"
)

var ErrNotFound = errors.New("url not found")

type URLRepository interface {
	GetByID(id string) (domain.URLSummary, error)
}

type UseCase struct {
	repo URLRepository
}

func New(repo URLRepository) *UseCase {
	return &UseCase{repo: repo}
}

func (uc *UseCase) Execute(id string) result.Result[domain.URLSummary] {
	url, err := uc.repo.GetByID(id)
	if err != nil {
		return result.Result[domain.URLSummary]{Err: ErrNotFound}
	}
	return result.Result[domain.URLSummary]{Value: url}
}
