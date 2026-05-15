package config

import (
	"os"
	"strings"
)

type Config struct {
	ServiceName string
	Port        string
	LogLevel    string
}

func Load() *Config {
	return &Config{
		ServiceName: getEnv("SERVICE_NAME", "tasks-svc-s06"),
		Port:        getEnv("PORT", "8216"),
		LogLevel:    parseLogLevel(getEnv("LOG_LEVEL", "info")),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseLogLevel(value string) string {
	switch strings.ToLower(value) {
	case "debug":
		return "debug"
	case "warn", "warning":
		return "warn"
	case "error":
		return "error"
	default:
		return "info"
	}
}
