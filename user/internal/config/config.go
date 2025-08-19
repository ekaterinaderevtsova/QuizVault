package config

import (
	"fmt"

	"github.com/caarlos0/env/v9"
	"github.com/joho/godotenv"
)

type EnvType string

const Dev EnvType = "dev"
const Prod EnvType = "prod"

type Config struct {
	DBSource         string `env:"DB_SOURCE,required"`
	HTTPServerPort   string `env:"SERVER_PORT,required"`
	TelegramBotToken string `env:"TELEGRAM_BOT_TOKEN,required"`
	JWTAccessSecret  string `env:"JWT_ACCESS_SECRET,required"`
	EnvType          string `env:"ENV_TYPE,required"`
	AllowOrigins     string `env:"ALLOW_ORIGINS,required"`
	GRPCServerHost   string `env:"GRPC_SERVER_HOST,required"`
	GRPCServerPort   string `env:"GRPC_SERVER_PORT,required"`
}

func NewConfig() (*Config, error) {
	_ = godotenv.Load()
	// if err != nil {
	// 	return nil, fmt.Errorf("error loading .env file: %w", err)
	// }

	cfg := new(Config)
	err := env.Parse(cfg)
	if err != nil {
		return nil, fmt.Errorf("error parsing environment variables: %w", err)
	}

	return cfg, nil
}
