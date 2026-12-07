package config

import (
	"repo-stat/platform/env"
	"repo-stat/platform/grpcserver"
	"repo-stat/platform/kafka"
	"repo-stat/platform/logger"
	"repo-stat/platform/postgres"
)

type Topics struct {
	Group    string `yaml:"group" env:"KAFKA_GROUP" env-default:"processor"`
	Commands string `yaml:"commands" env:"KAFKA_COMMANDS_TOPIC" env-default:"collect-commands"`
	Results  string `yaml:"results" env:"KAFKA_RESULTS_TOPIC" env-default:"collect-results"`
}

type Config struct {
	GRPC     grpcserver.Config `yaml:"grpc"`
	Logger   logger.Config     `yaml:"logger"`
	Kafka    kafka.Config      `yaml:"kafka"`
	Topics   Topics            `yaml:"topics"`
	Database postgres.Config   `yaml:"database"`
}

func MustLoad(path string) Config {
	var cfg Config
	env.MustLoad(path, &cfg)
	return cfg
}
