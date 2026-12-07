package main

import (
	"context"
	"flag"

	"golang.org/x/sync/errgroup"

	"repo-stat/platform/app"
	"repo-stat/platform/grpcserver"
	"repo-stat/platform/kafka"
	"repo-stat/platform/logger"
	"repo-stat/platform/migrations"
	"repo-stat/processor/config"
	"repo-stat/processor/internal/adapter/postgres"
	"repo-stat/processor/internal/adapter/requester"
	"repo-stat/processor/internal/controller/consumer"
	grpccontroller "repo-stat/processor/internal/controller/grpc"
	"repo-stat/processor/internal/usecase"
	pb "repo-stat/proto/processor"
)

func main() {
	app.Run(run)
}

func run(ctx context.Context) error {
	configPath := flag.String("config", "processor/config/config.yaml", "path to the configuration file")
	flag.Parse()

	cfg := config.MustLoad(*configPath)
	log := logger.MustMakeLogger(cfg.Logger.LogLevel)

	if err := migrations.Up("db/migrations", cfg.Database.DSN()); err != nil {
		return err
	}
	store, err := postgres.New(ctx, cfg.Database.DSN())
	if err != nil {
		return err
	}
	defer store.Close()

	producer := kafka.NewProducer(cfg.Kafka, cfg.Topics.Commands)
	defer func() { _ = producer.Close() }()

	stats := usecase.NewStats(store, requester.New(producer))

	srv, err := grpcserver.New(cfg.GRPC.Address)
	if err != nil {
		return err
	}
	pb.RegisterProcessorServer(srv.GRPC(), grpccontroller.NewProcessorServer(log, stats))

	results := consumer.NewResults(stats)
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		return kafka.NewConsumer(log, cfg.Kafka, cfg.Topics.Group, cfg.Topics.Results, results.Handle).Run(ctx)
	})
	group.Go(func() error {
		return srv.Run(ctx)
	})

	log.Info("processor service started", "address", cfg.GRPC.Address)
	return group.Wait()
}
