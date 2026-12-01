package http

import (
	"context"
	"log/slog"
	"net/http"
	"repo-stat/api/config"
	"repo-stat/api/internal/adapter/cache"
	"repo-stat/api/internal/adapter/processor"
	"repo-stat/api/internal/adapter/subscribe"
	"repo-stat/api/internal/adapter/subscriber"
	"repo-stat/api/internal/usecase"

	_ "repo-stat/api/docs"
)

func NewHandler(ctx context.Context, log *slog.Logger, cfg config.Config) (http.Handler, error) {
	subscriberClient, err := subscriber.NewClient(cfg.Services.Subscriber, log)
	if err != nil {
		log.Error("cannot init subscriber adapter", "error", err)
		return nil, err
	}
	processorClient, err := processor.NewClient(cfg.Services.Processor, log)
	if err != nil {
		log.Error("cannot init processor adapter", "error", err)
		return nil, err
	}
	subscribeClient, err := subscribe.NewClient(cfg.Services.Subscribe, log)
	if err != nil {
		log.Error("cannot init subscribe adapter", "error", err)
		return nil, err
	}
	redisCache := cache.NewClient(log, cfg.Services.Redis, cfg.Cache)
	go func() {
		<-ctx.Done()
		if err := redisCache.Close(); err != nil {
			log.Error("failed to close redis client", "error", err)
		}
	}()
	pingUseCase := usecase.NewPing(subscriberClient, processorClient)
	fetchUseCase := usecase.NewFetch(processorClient, redisCache)
	retrieveUseCase := usecase.NewRetrieverUseCase(subscribeClient, redisCache)
	mux := http.NewServeMux()
	AddRoutes(mux, log, pingUseCase, fetchUseCase, retrieveUseCase)

	var handler http.Handler = mux
	return handler, nil
}
