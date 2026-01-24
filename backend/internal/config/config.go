package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	LogLevel      string
	EnableMetrics bool
	EnableOTEL    bool
	RedisHost     string
	RedisPort     string
}

func Load() *Config {
	// Load .env file if it exists
	if err := godotenv.Load("../.env"); err != nil {
		// Try loading from current directory (for production/different execution contexts)
		_ = godotenv.Load()
	}

	redisHost := getEnv("REDIS_HOST", "")
	redisPort := getEnv("REDIS_PORT", "")

	if redisHost == "" || redisPort == "" {
		log.Fatal("REDIS_HOST and REDIS_PORT must be set in .env")
	}

	return &Config{
		Port:          getEnv("PORT", "8080"),
		LogLevel:      getEnv("LOG_LEVEL", "INFO"),
		EnableMetrics: getEnv("ENABLE_METRICS", "false") == "true",
		EnableOTEL:    getEnv("ENABLE_OTEL", "false") == "true",
		RedisHost:     redisHost,
		RedisPort:     redisPort,
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return strings.TrimSpace(value)
	}
	return fallback
}
