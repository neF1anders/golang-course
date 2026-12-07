package main

import (
	"context"
	"flag"

	"repo-stat/api/config"
	"repo-stat/api/internal/adapter/cache"
	"repo-stat/api/internal/adapter/processor"
	"repo-stat/api/internal/adapter/ratelimit"
	"repo-stat/api/internal/adapter/redisclient"
	"repo-stat/api/internal/adapter/subscribe"
	httpcontroller "repo-stat/api/internal/controller/http"
	"repo-stat/api/internal/usecase"
	"repo-stat/platform/app"
	"repo-stat/platform/httpserver"
	"repo-stat/platform/logger"
)

// @title       Repo Stat API
// @version     2.0
// @description GitHub repository statistics behind an API gateway with caching and rate limiting.
// @BasePath    /
func main() {
	app.Run(run)
}

func run(ctx context.Context) error {
	configPath := flag.String("config", "api/config/config.yaml", "path to the configuration file")
	flag.Parse()

	cfg := config.MustLoad(*configPath)
	log := logger.MustMakeLogger(cfg.Logger.LogLevel)

	processorClient, err := processor.NewClient(cfg.Services.Processor, cfg.Services.Timeout)
	if err != nil {
		return err
	}
	defer func() { _ = processorClient.Close() }()

	subscribeClient, err := subscribe.NewClient(cfg.Services.Subscribe, cfg.Services.Timeout)
	if err != nil {
		return err
	}
	defer func() { _ = subscribeClient.Close() }()

	redisClient := redisclient.New(cfg.Redis)
	defer func() { _ = redisClient.Close() }()

	redisCache := cache.New(log, redisClient, cfg.Cache)
	limiter := ratelimit.NewFallbackLimiter(
		ratelimit.NewRedisLimiter(redisClient, cfg.RateLimit),
		ratelimit.NewInMemLimiter(cfg.RateLimit),
		log,
	)

	handlers := httpcontroller.NewHandlers(
		log,
		usecase.NewHealth(processorClient, subscribeClient),
		usecase.NewStats(processorClient, redisCache),
		usecase.NewSubscriptions(subscribeClient, redisCache),
	)

	log.Info("api gateway started", "address", cfg.HTTP.Address)
	return httpserver.New(cfg.HTTP, httpcontroller.NewRouter(handlers, limiter, log)).Run(ctx)
}
