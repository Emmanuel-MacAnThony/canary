package list_urls

import (
	"github.com/handrolled/canary/internal/url/domain"
	"github.com/handrolled/canary/pkg/result"
)

type URLRepository interface {
	ListAll() ([]domain.URLSummary, error)
}

type UseCase struct {
	repo URLRepository
}

func New(repo URLRepository) *UseCase {
	return &UseCase{repo: repo}
}

func (uc *UseCase) Execute() result.Result[[]domain.URLSummary] {
	urls, err := uc.repo.ListAll()
	if err != nil {
		return result.Result[[]domain.URLSummary]{Err: err}
	}
	return result.Result[[]domain.URLSummary]{Value: urls}
}
