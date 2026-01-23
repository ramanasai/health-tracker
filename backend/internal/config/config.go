package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	LogLevel      string
	EnableMetrics bool
	EnableOTEL    bool
}

func Load() *Config {
	// Load .env file if it exists
	if err := godotenv.Load("../.env"); err != nil {
		// Try loading from current directory (for production/different execution contexts)
		_ = godotenv.Load()
	}

	return &Config{
		Port:          getEnv("PORT", "8080"),
		LogLevel:      getEnv("LOG_LEVEL", "INFO"),
		EnableMetrics: getEnv("ENABLE_METRICS", "false") == "true",
		EnableOTEL:    getEnv("ENABLE_OTEL", "false") == "true",
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return strings.TrimSpace(value)
	}
	return fallback
}
