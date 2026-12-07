package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"repo-stat/api/config"
	"repo-stat/api/internal/controller/http"
	"repo-stat/platform/httpserver"
	"repo-stat/platform/logger"

	"google.golang.org/grpc/resolver"

	_ "repo-stat/api/docs"
)

func run(ctx context.Context) error {
	resolver.SetDefaultScheme("passthrough")

	// config
	var configPath string
	flag.StringVar(&configPath, "config", "api/config/config.yaml", "server configuration file")
	flag.Parse()

	cfg := config.MustLoad(configPath)

	// logger

	log := logger.MustMakeLogger(cfg.Logger.LogLevel)

	log.Info("starting server...")
	log.Debug("debug messages are enabled")

	// handler
	handler, err := http.NewHandler(ctx, log, cfg)
	if err != nil {
		log.Error("Error creating handler", "error", err)
		return err
	}

	// server
	log.Info(fmt.Sprintf("Api http server listening on :%v", cfg.HTTP.Address))
	srv := httpserver.New(cfg.HTTP, handler)
	if err := srv.Run(ctx); err != nil {
		return fmt.Errorf("run http server: %w", err)
	}

	return nil
}

// @title           Repo Stat API
// @version         2.0
// @description     API for repository statistics
// @BasePath        /
func main() {
	ctx := context.Background()
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	if err := run(ctx); err != nil {
		_, err = fmt.Fprintln(os.Stderr, err)
		if err != nil {
			fmt.Printf("launching server error: %s\n", err)
		}
		cancel()
		os.Exit(1)
	}
	cancel()
}
