package config

import (
	"os"
)

type Config struct {
	Port     string
	HTTPPort string
	LogLevel string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8254"
	}

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8255"
	}

	return &Config{
		Port:     port,
		HTTPPort: httpPort,
		LogLevel: getEnv("LOG_LEVEL", "debug"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
