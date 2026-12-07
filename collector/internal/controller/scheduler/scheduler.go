package scheduler

import (
	"context"
	"log/slog"
	"time"

	"repo-stat/collector/internal/usecase"
)

type Scheduler struct {
	log      *slog.Logger
	collect  *usecase.Collect
	interval time.Duration
}

func New(log *slog.Logger, collect *usecase.Collect, interval time.Duration) *Scheduler {
	return &Scheduler{log: log, collect: collect, interval: interval}
}

func (s *Scheduler) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := s.collect.Execute(ctx); err != nil && ctx.Err() == nil {
				s.log.Error("scheduled collection failed", "error", err)
			}
		}
	}
}
