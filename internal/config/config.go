package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	RedisURL string
	Port     string
}

func Load() Config {
	_ = godotenv.Load()
	return Config{
		RedisURL: os.Getenv("REDIS_URL"),
		Port:     os.Getenv("SERVER_PORT"),
	}
}
