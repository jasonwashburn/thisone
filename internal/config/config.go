package config

import (
	"fmt"
	"os"
	"time"
)

// Config holds all runtime settings for the service.
type Config struct {
	RokuBaseURL    string
	ServerAddress  string
	RequestTimeout time.Duration
}

// Load reads configuration from environment variables with defaults.
func Load() (Config, error) {
	cfg := Config{
		RokuBaseURL:    getenvDefault("THISONE_ROKU_BASE_URL", "http://192.168.1.100:8060"),
		ServerAddress:  getenvDefault("THISONE_SERVER_ADDR", ":8080"),
		RequestTimeout: durationEnv("THISONE_REQUEST_TIMEOUT", 3*time.Second),
	}

	if cfg.RokuBaseURL == "" {
		return Config{}, fmt.Errorf("THISONE_ROKU_BASE_URL must be set")
	}

	return cfg, nil
}

func getenvDefault(key, def string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return def
}

func durationEnv(key string, def time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return def
}
