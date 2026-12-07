package usecase

import (
	"context"
	"sync"

	"repo-stat/api/internal/domain"
)

type Health struct {
	checkers []HealthChecker
}

func NewHealth(checkers ...HealthChecker) *Health {
	return &Health{checkers: checkers}
}

func (uc *Health) Check(ctx context.Context) []domain.ServiceHealth {
	result := make([]domain.ServiceHealth, len(uc.checkers))
	var wg sync.WaitGroup
	for i, checker := range uc.checkers {
		wg.Go(func() {
			status := domain.HealthUp
			if err := checker.CheckHealth(ctx); err != nil {
				status = domain.HealthDown
			}
			result[i] = domain.ServiceHealth{Name: checker.Name(), Status: status}
		})
	}
	wg.Wait()
	return result
}
