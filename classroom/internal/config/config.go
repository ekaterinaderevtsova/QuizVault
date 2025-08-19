package config

import (
	"fmt"

	"github.com/caarlos0/env/v9"
	"github.com/joho/godotenv"
)

type Config struct {
	DBSource               string `env:"DB_SOURCE,required"`
	ServerPort             string `env:"SERVER_PORT,required"`
	JWTAccessSecret        string `env:"JWT_ACCESS_SECRET,required"`
	GroqAPIKey             string `env:"GROQ_API_KEY,required"`
	AllowOrigins           string `env:"ALLOW_ORIGINS,required"`
	GRPCServerHost         string `env:"GRPC_SERVER_HOST,required"`
	GRPCServerPort         string `env:"GRPC_SERVER_PORT,required"`
	UserServiceHost        string `env:"USER_SERVICE_HOST,required"`
	UserServicePort        string `env:"USER_SERVICE_PORT,required"`
	TelegramBotServiceHost string `env:"TELEGRAM_BOT_SERVICE_HOST,required"`
	TelegramBotServicePort string `env:"TELEGRAM_BOT_SERVICE_PORT,required"`
}

func NewConfig() (*Config, error) {
	_ = godotenv.Load()
	// if err != nil {
	// 	return nil, fmt.Errorf("error loading .env file: %w", err)
	// }

	cfg := new(Config)
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("error parsing main config env vars: %w", err)
	}

	return cfg, nil
}
