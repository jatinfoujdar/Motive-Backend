package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT           string
	DatabaseURL    string
	JWTSecret      string
	AppleBundleID  string
	GoogleBundleID string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		PORT:           getEnv("PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		AppleBundleID:  os.Getenv("APPLE_BUNDLE_ID"),
		GoogleBundleID: os.Getenv("GOOGLE_BUNDLE_ID"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is not set")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
