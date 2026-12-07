package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"repo-stat/contracts/events"
	"repo-stat/processor/internal/domain"
	"repo-stat/processor/internal/usecase"
)

type Results struct {
	stats *usecase.Stats
}

func NewResults(stats *usecase.Stats) *Results {
	return &Results{stats: stats}
}

func (h *Results) Handle(ctx context.Context, value []byte) error {
	var result events.CollectResult
	if err := json.Unmarshal(value, &result); err != nil {
		return fmt.Errorf("decode collect result: %w", err)
	}
	repos := make([]domain.Repo, 0, len(result.Repositories))
	for _, repo := range result.Repositories {
		repos = append(repos, domain.Repo{
			Name:        repo.Name,
			Description: repo.Description,
			Stars:       repo.Stars,
			Forks:       repo.Forks,
			CreatedAt:   repo.CreatedAt,
		})
	}
	return h.stats.Replace(ctx, repos)
}
