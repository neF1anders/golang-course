package main

import (
	"context"
	"flag"
	"fmt"

	"repo-stat/platform/app"
	"repo-stat/platform/grpcserver"
	"repo-stat/platform/logger"
	"repo-stat/platform/migrations"
	subscribepb "repo-stat/proto/subscribe"
	"repo-stat/subscribe/config"
	"repo-stat/subscribe/internal/adapter/github"
	"repo-stat/subscribe/internal/adapter/postgres"
	grpccontroller "repo-stat/subscribe/internal/controller/grpc"
	"repo-stat/subscribe/internal/usecase"
)

func main() {
	app.Run(run)
}

func run(ctx context.Context) error {
	configPath := flag.String("config", "subscribe/config/config.yaml", "path to the configuration file")
	flag.Parse()

	cfg := config.MustLoad(*configPath)
	log := logger.MustMakeLogger(cfg.Logger.LogLevel)

	if err := migrations.Up("db/migrations", cfg.Database.DSN()); err != nil {
		return err
	}
	repository, err := postgres.New(ctx, cfg.Database.DSN())
	if err != nil {
		return err
	}
	defer repository.Close()

	subscriptions := usecase.NewSubscriptions(repository, github.NewClient())

	srv, err := grpcserver.New(cfg.GRPC.Address)
	if err != nil {
		return fmt.Errorf("create grpc server: %w", err)
	}
	subscribepb.RegisterSubscribeServer(srv.GRPC(), grpccontroller.NewSubscribeServer(log, subscriptions))

	log.Info("subscribe service started", "address", cfg.GRPC.Address)
	return srv.Run(ctx)
}
