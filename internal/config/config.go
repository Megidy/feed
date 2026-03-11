package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Api struct {
	Environment    string `env:"ENVIRONMENT,required"`
	LogLevel       string `env:"LOG_LEVEL,required"`
	HttpServerPort string `env:"HTTP_SERVER_PORT,required"`
	DbUri          string `env:"DB_URI,required"`
	RMQUri         string `env:"RMQ_URI,required"`
}

type Bot struct {
	BotRate time.Duration `env:"BOT_RATE"`
	RMQUri  string        `env:"RMQ_URI,required"`
}

func NewConfig[Service Api | Bot]() (*Service, error) {
	godotenv.Load()
	cfg := new(Service)
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("failed to create new config: %w", err)
	}

	return cfg, nil
}
