package config

import (
	"os"
)

type Config struct {
	Port        string
	Environment string
	LogLevel    string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8169"
	}

	return &Config{
		Port:        port,
		Environment: getEnv("ENVIRONMENT", "development"),
		LogLevel:    getEnv("LOG_LEVEL", "debug"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
