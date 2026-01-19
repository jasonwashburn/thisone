package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("THISONE_ROKU_BASE_URL", "")
	t.Setenv("THISONE_SERVER_ADDR", "")
	t.Setenv("THISONE_REQUEST_TIMEOUT", "")
	t.Setenv("THISONE_ROKU_HTTP_TIMEOUT", "")
	t.Setenv("THISONE_KEYPRESS_DELAY", "")
	t.Setenv("THISONE_SHUTDOWN_TIMEOUT", "")
	t.Setenv("THISONE_ROKU_MAX_RETRIES", "")
	t.Setenv("THISONE_ROKU_RETRY_DELAY", "")
	t.Setenv("THISONE_ROKU_BACKOFF_FACTOR", "")
	t.Setenv("THISONE_LEFT_PRESS_COUNT", "")
	t.Setenv("THISONE_SMART_REWIND_ENABLED", "")
	t.Setenv("THISONE_SMART_REWIND_SECONDS_PER_LEFT", "")
	t.Setenv("THISONE_SMART_REWIND_MIN_PRESSES", "")
	t.Setenv("THISONE_SMART_REWIND_MAX_PRESSES", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.RokuBaseURL != "http://192.168.1.100:8060" {
		t.Fatalf("unexpected RokuBaseURL: %s", cfg.RokuBaseURL)
	}
	if cfg.ServerAddress != ":8080" {
		t.Fatalf("unexpected ServerAddress: %s", cfg.ServerAddress)
	}
	if cfg.RequestTimeout != 30*time.Second {
		t.Fatalf("unexpected RequestTimeout: %s", cfg.RequestTimeout)
	}
	if cfg.RokuHTTPTimeout != 2*time.Second {
		t.Fatalf("unexpected RokuHTTPTimeout: %s", cfg.RokuHTTPTimeout)
	}
	if cfg.KeypressDelay != 100*time.Millisecond {
		t.Fatalf("unexpected KeypressDelay: %s", cfg.KeypressDelay)
	}
	if cfg.ShutdownTimeout != 5*time.Second {
		t.Fatalf("unexpected ShutdownTimeout: %s", cfg.ShutdownTimeout)
	}
	if cfg.RokuMaxRetries != 2 {
		t.Fatalf("unexpected RokuMaxRetries: %d", cfg.RokuMaxRetries)
	}
	if cfg.RokuRetryDelay != 200*time.Millisecond {
		t.Fatalf("unexpected RokuRetryDelay: %s", cfg.RokuRetryDelay)
	}
	if cfg.RokuBackoffFactor != 1.5 {
		t.Fatalf("unexpected RokuBackoffFactor: %v", cfg.RokuBackoffFactor)
	}
	if cfg.LeftPressCount != 160 {
		t.Fatalf("unexpected LeftPressCount: %d", cfg.LeftPressCount)
	}
	if cfg.SmartRewindEnabled != true {
		t.Fatalf("unexpected SmartRewindEnabled: %v", cfg.SmartRewindEnabled)
	}
	if cfg.SmartRewindSecondsPerPress != 10 {
		t.Fatalf("unexpected SmartRewindSecondsPerPress: %v", cfg.SmartRewindSecondsPerPress)
	}
	if cfg.SmartRewindMinPresses != 5 {
		t.Fatalf("unexpected SmartRewindMinPresses: %d", cfg.SmartRewindMinPresses)
	}
	if cfg.SmartRewindMaxPresses != 220 {
		t.Fatalf("unexpected SmartRewindMaxPresses: %d", cfg.SmartRewindMaxPresses)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("THISONE_ROKU_BASE_URL", "http://10.0.0.5:8060")
	t.Setenv("THISONE_SERVER_ADDR", ":9090")
	t.Setenv("THISONE_REQUEST_TIMEOUT", "7s")
	t.Setenv("THISONE_ROKU_HTTP_TIMEOUT", "4s")
	t.Setenv("THISONE_KEYPRESS_DELAY", "100ms")
	t.Setenv("THISONE_SHUTDOWN_TIMEOUT", "8s")
	t.Setenv("THISONE_ROKU_MAX_RETRIES", "5")
	t.Setenv("THISONE_ROKU_RETRY_DELAY", "500ms")
	t.Setenv("THISONE_ROKU_BACKOFF_FACTOR", "2.0")
	t.Setenv("THISONE_LEFT_PRESS_COUNT", "42")
	t.Setenv("THISONE_SMART_REWIND_ENABLED", "false")
	t.Setenv("THISONE_SMART_REWIND_SECONDS_PER_LEFT", "7.5")
	t.Setenv("THISONE_SMART_REWIND_MIN_PRESSES", "10")
	t.Setenv("THISONE_SMART_REWIND_MAX_PRESSES", "120")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.RokuBaseURL != "http://10.0.0.5:8060" {
		t.Errorf("RokuBaseURL = %s", cfg.RokuBaseURL)
	}
	if cfg.ServerAddress != ":9090" {
		t.Errorf("ServerAddress = %s", cfg.ServerAddress)
	}
	if cfg.RequestTimeout != 7*time.Second {
		t.Errorf("RequestTimeout = %s", cfg.RequestTimeout)
	}
	if cfg.RokuHTTPTimeout != 4*time.Second {
		t.Errorf("RokuHTTPTimeout = %s", cfg.RokuHTTPTimeout)
	}
	if cfg.KeypressDelay != 100*time.Millisecond {
		t.Errorf("KeypressDelay = %s", cfg.KeypressDelay)
	}
	if cfg.ShutdownTimeout != 8*time.Second {
		t.Errorf("ShutdownTimeout = %s", cfg.ShutdownTimeout)
	}
	if cfg.RokuMaxRetries != 5 {
		t.Errorf("RokuMaxRetries = %d", cfg.RokuMaxRetries)
	}
	if cfg.RokuRetryDelay != 500*time.Millisecond {
		t.Errorf("RokuRetryDelay = %s", cfg.RokuRetryDelay)
	}
	if cfg.RokuBackoffFactor != 2.0 {
		t.Errorf("RokuBackoffFactor = %v", cfg.RokuBackoffFactor)
	}
	if cfg.LeftPressCount != 42 {
		t.Errorf("LeftPressCount = %d", cfg.LeftPressCount)
	}
	if cfg.SmartRewindEnabled {
		t.Errorf("expected SmartRewindEnabled false")
	}
	if cfg.SmartRewindSecondsPerPress != 7.5 {
		t.Errorf("SmartRewindSecondsPerPress = %v", cfg.SmartRewindSecondsPerPress)
	}
	if cfg.SmartRewindMinPresses != 10 {
		t.Errorf("SmartRewindMinPresses = %d", cfg.SmartRewindMinPresses)
	}
	if cfg.SmartRewindMaxPresses != 120 {
		t.Errorf("SmartRewindMaxPresses = %d", cfg.SmartRewindMaxPresses)
	}
}

func TestLoadInvalidDurationFallsBack(t *testing.T) {
	t.Setenv("THISONE_ROKU_HTTP_TIMEOUT", "invalid")
	t.Setenv("THISONE_ROKU_BASE_URL", "")
	t.Setenv("THISONE_ROKU_MAX_RETRIES", "invalid")
	t.Setenv("THISONE_ROKU_RETRY_DELAY", "invalid")
	t.Setenv("THISONE_ROKU_BACKOFF_FACTOR", "invalid")
	t.Setenv("THISONE_SMART_REWIND_SECONDS_PER_LEFT", "invalid")
	t.Setenv("THISONE_SMART_REWIND_MIN_PRESSES", "-5")
	t.Setenv("THISONE_SMART_REWIND_MAX_PRESSES", "-10")
	t.Setenv("THISONE_LEFT_PRESS_COUNT", "-1")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.RokuHTTPTimeout != 2*time.Second {
		t.Fatalf("expected fallback timeout, got %s", cfg.RokuHTTPTimeout)
	}
	if cfg.RokuMaxRetries != 2 {
		t.Fatalf("expected fallback retries, got %d", cfg.RokuMaxRetries)
	}
	if cfg.RokuRetryDelay != 200*time.Millisecond {
		t.Fatalf("expected fallback retry delay, got %s", cfg.RokuRetryDelay)
	}
	if cfg.RokuBackoffFactor != 1.5 {
		t.Fatalf("expected fallback backoff factor, got %v", cfg.RokuBackoffFactor)
	}
	if cfg.SmartRewindSecondsPerPress != 10 {
		t.Fatalf("expected fallback SmartRewindSecondsPerPress, got %v", cfg.SmartRewindSecondsPerPress)
	}
	if cfg.SmartRewindMinPresses != 0 {
		t.Fatalf("expected non-negative SmartRewindMinPresses, got %d", cfg.SmartRewindMinPresses)
	}
	if cfg.SmartRewindMaxPresses != cfg.SmartRewindMinPresses {
		t.Fatalf("expected SmartRewindMaxPresses equal to min when invalid, got %d", cfg.SmartRewindMaxPresses)
	}
	if cfg.LeftPressCount != 0 {
		t.Fatalf("expected non-negative LeftPressCount, got %d", cfg.LeftPressCount)
	}
}

func TestLoadRequiresBaseURL(t *testing.T) {
	t.Setenv("THISONE_ROKU_BASE_URL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.RokuBaseURL != "http://192.168.1.100:8060" {
		t.Fatalf("expected default Roku base URL, got %s", cfg.RokuBaseURL)
	}
}
