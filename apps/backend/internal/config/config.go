package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Port            string
	RequestTimeout  time.Duration
	FrontendDir     string
	GreenAPIBaseURL string
}

func Load() (Config, error) {
	port := envOrDefault("PORT", "8080")
	frontendDir := envOrDefault("FRONTEND_DIR", "../frontend")
	baseURL := envOrDefault("GREEN_API_BASE_URL", "https://api.green-api.com")

	timeoutValue := envOrDefault("REQUEST_TIMEOUT", "15s")
	timeout, err := time.ParseDuration(timeoutValue)
	if err != nil {
		return Config{}, fmt.Errorf("parse REQUEST_TIMEOUT: %w", err)
	}

	return Config{
		Port:            port,
		RequestTimeout:  timeout,
		FrontendDir:     frontendDir,
		GreenAPIBaseURL: baseURL,
	}, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
