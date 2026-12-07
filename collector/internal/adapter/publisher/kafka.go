package publisher

import (
	"context"
	"encoding/json"
	"fmt"

	"repo-stat/collector/internal/domain"
	"repo-stat/contracts/events"
)

type MessageProducer interface {
	Publish(ctx context.Context, value []byte) error
}

type Publisher struct {
	producer MessageProducer
}

func New(producer MessageProducer) *Publisher {
	return &Publisher{producer: producer}
}

func (p *Publisher) Publish(ctx context.Context, repos []domain.Repo) error {
	result := events.CollectResult{Repositories: make([]events.Repository, 0, len(repos))}
	for _, repo := range repos {
		result.Repositories = append(result.Repositories, events.Repository{
			Name:        repo.Name,
			Description: repo.Description,
			Stars:       repo.Stars,
			Forks:       repo.Forks,
			CreatedAt:   repo.CreatedAt,
		})
	}
	value, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("encode collect result: %w", err)
	}
	return p.producer.Publish(ctx, value)
}
