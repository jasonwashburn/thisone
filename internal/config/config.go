package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all runtime settings for the service.
type Config struct {
	RokuBaseURL       string
	ServerAddress     string
	RequestTimeout    time.Duration
	RokuHTTPTimeout   time.Duration
	KeypressDelay     time.Duration
	ShutdownTimeout   time.Duration
	RokuMaxRetries    int
	RokuRetryDelay    time.Duration
	RokuBackoffFactor float64
}

// Load reads configuration from environment variables with defaults.
func Load() (Config, error) {
	cfg := Config{
		RokuBaseURL:       getenvDefault("THISONE_ROKU_BASE_URL", ""),
		ServerAddress:     getenvDefault("THISONE_SERVER_ADDR", ":8080"),
		RequestTimeout:    durationEnv("THISONE_REQUEST_TIMEOUT", 3*time.Second),
		RokuHTTPTimeout:   durationEnv("THISONE_ROKU_HTTP_TIMEOUT", 2*time.Second),
		KeypressDelay:     durationEnv("THISONE_KEYPRESS_DELAY", 250*time.Millisecond),
		ShutdownTimeout:   durationEnv("THISONE_SHUTDOWN_TIMEOUT", 5*time.Second),
		RokuMaxRetries:    intEnv("THISONE_ROKU_MAX_RETRIES", 2),
		RokuRetryDelay:    durationEnv("THISONE_ROKU_RETRY_DELAY", 200*time.Millisecond),
		RokuBackoffFactor: floatEnv("THISONE_ROKU_BACKOFF_FACTOR", 1.5),
	}

	if cfg.RokuBackoffFactor <= 1 {
		cfg.RokuBackoffFactor = 1.5
	}

	if cfg.RokuBaseURL == "" {
		cfg.RokuBaseURL = "http://192.168.1.100:8060"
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

func intEnv(key string, def int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return def
}

func floatEnv(key string, def float64) float64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	}
	return def
}
