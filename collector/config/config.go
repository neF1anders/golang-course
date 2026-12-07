package config

import (
	"time"

	"repo-stat/platform/env"
	"repo-stat/platform/kafka"
	"repo-stat/platform/logger"
)

type Subscribe struct {
	Address string        `yaml:"address" env:"SUBSCRIBE_ADDRESS" env-default:"subscribe:8085"`
	Timeout time.Duration `yaml:"timeout" env:"SUBSCRIBE_TIMEOUT" env-default:"3s"`
}

type Topics struct {
	Group    string `yaml:"group" env:"KAFKA_GROUP" env-default:"collector"`
	Commands string `yaml:"commands" env:"KAFKA_COMMANDS_TOPIC" env-default:"collect-commands"`
	Results  string `yaml:"results" env:"KAFKA_RESULTS_TOPIC" env-default:"collect-results"`
}

type Config struct {
	Logger          logger.Config `yaml:"logger"`
	Kafka           kafka.Config  `yaml:"kafka"`
	Topics          Topics        `yaml:"topics"`
	Subscribe       Subscribe     `yaml:"subscribe"`
	CollectInterval time.Duration `yaml:"collect_interval" env:"COLLECT_INTERVAL" env-default:"15s"`
}

func MustLoad(path string) Config {
	var cfg Config
	env.MustLoad(path, &cfg)
	return cfg
}
