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
	TelegramBotToken     string `env:"TELEGRAM_BOT_TOKEN,required"`
	ServerPort           string `env:"SERVER_PORT,required"`
	JWTAccessSecret      string `env:"JWT_ACCESS_SECRET,required"`
	WebAppURL            string `env:"WEB_APP_URL,required"`
	DBSource             string `env:"DB_SOURCE,required"`
	EnvType              string `env:"ENV_TYPE,required"`
	AllowOrigins         string `env:"ALLOW_ORIGINS,required"`
	GRPCServerHost       string `env:"GRPC_SERVER_HOST,required"`
	GRPCServerPort       string `env:"GRPC_SERVER_PORT,required"`
	UserServiceHost      string `env:"USER_SERVICE_HOST,required"`
	UserServicePort      string `env:"USER_SERVICE_PORT,required"`
	ClassroomServiceHost string `env:"CLASSROOM_SERVICE_HOST,required"`
	ClassroomServicePort string `env:"CLASSROOM_SERVICE_PORT,required"`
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
