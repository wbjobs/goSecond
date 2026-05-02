package config

import (
	"os"
)

type Config struct {
	Port         string
	JWTSecret      string
	DatabasePath   string
}

func LoadConfig() *Config {
	return &Config{
		Port:         getEnv("PORT", "8080"),
		JWTSecret:      getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		DatabasePath:   getEnv("DATABASE_PATH", "./todo.db"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
