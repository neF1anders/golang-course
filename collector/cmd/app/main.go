package main

import (
	"context"
	"flag"

	"golang.org/x/sync/errgroup"

	"repo-stat/collector/config"
	"repo-stat/collector/internal/adapter/github"
	"repo-stat/collector/internal/adapter/publisher"
	"repo-stat/collector/internal/adapter/subscribe"
	"repo-stat/collector/internal/controller/consumer"
	"repo-stat/collector/internal/controller/scheduler"
	"repo-stat/collector/internal/usecase"
	"repo-stat/platform/app"
	"repo-stat/platform/kafka"
	"repo-stat/platform/logger"
)

func main() {
	app.Run(run)
}

func run(ctx context.Context) error {
	configPath := flag.String("config", "collector/config/config.yaml", "path to the configuration file")
	flag.Parse()

	cfg := config.MustLoad(*configPath)
	log := logger.MustMakeLogger(cfg.Logger.LogLevel)

	subscribeClient, err := subscribe.NewClient(cfg.Subscribe.Address, cfg.Subscribe.Timeout)
	if err != nil {
		return err
	}
	defer func() { _ = subscribeClient.Close() }()

	producer := kafka.NewProducer(cfg.Kafka, cfg.Topics.Results)
	defer func() { _ = producer.Close() }()

	collect := usecase.NewCollect(subscribeClient, github.NewClient(), publisher.New(producer))
	commands := consumer.NewCommands(collect)

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		return kafka.NewConsumer(log, cfg.Kafka, cfg.Topics.Group, cfg.Topics.Commands, commands.Handle).Run(ctx)
	})
	group.Go(func() error {
		return scheduler.New(log, collect, cfg.CollectInterval).Run(ctx)
	})

	log.Info("collector service started", "interval", cfg.CollectInterval)
	return group.Wait()
}
