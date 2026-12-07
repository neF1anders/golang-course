package config

import (
	"time"

	"repo-stat/platform/env"
	"repo-stat/platform/httpserver"
	"repo-stat/platform/logger"
)

type Services struct {
	Processor string        `yaml:"processor" env:"PROCESSOR_ADDRESS" env-default:"processor:8083"`
	Subscribe string        `yaml:"subscribe" env:"SUBSCRIBE_ADDRESS" env-default:"subscribe:8085"`
	Timeout   time.Duration `yaml:"timeout" env:"SERVICES_TIMEOUT" env-default:"5s"`
}

type Redis struct {
	Addr        string        `yaml:"addr" env:"REDIS_ADDRESS" env-default:"redis:6379"`
	Password    string        `yaml:"password" env:"REDIS_PASSWORD"`
	User        string        `yaml:"user" env:"REDIS_USER"`
	DB          int           `yaml:"db" env:"REDIS_DB" env-default:"0"`
	MaxRetries  int           `yaml:"max_retries" env:"REDIS_MAX_RETRIES" env-default:"1"`
	DialTimeout time.Duration `yaml:"dial_timeout" env:"REDIS_DIAL_TIMEOUT" env-default:"100ms"`
	Timeout     time.Duration `yaml:"timeout" env:"REDIS_TIMEOUT" env-default:"300ms"`
}

type CacheConfig struct {
	TTLSeconds int `yaml:"ttl_seconds" env:"CACHE_TTL_SECONDS" env-default:"60"`
}

type RateLimitConfig struct {
	RequestsPerSecond int `yaml:"requests_per_second" env:"RATE_LIMIT_RPS" env-default:"5"`
	Burst             int `yaml:"burst" env:"RATE_LIMIT_BURST" env-default:"10"`
}

type Config struct {
	HTTP      httpserver.Config `yaml:"http"`
	Logger    logger.Config     `yaml:"logger"`
	Services  Services          `yaml:"services"`
	Redis     Redis             `yaml:"redis"`
	Cache     CacheConfig       `yaml:"cache"`
	RateLimit RateLimitConfig   `yaml:"rate_limit"`
}

func MustLoad(path string) Config {
	var cfg Config
	env.MustLoad(path, &cfg)
	return cfg
}
