package roku

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClientRequiresBaseURL(t *testing.T) {
	if _, err := NewClient(ClientConfig{}); err == nil {
		t.Fatalf("expected error for missing base URL")
	}
}

func TestSendKeySuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/keypress/Home" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := NewClient(ClientConfig{BaseURL: server.URL})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	ctx := context.Background()
	if err := client.SendKey(ctx, "Home"); err != nil {
		t.Fatalf("SendKey() error = %v", err)
	}
}

func TestSendSequenceStopsOnError(t *testing.T) {
	count := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		if count == 2 {
			if r.Header.Get("X-Retry") == "1" {
				w.WriteHeader(http.StatusOK)
				return
			}
			w.Header().Set("X-Retry", "1")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := NewClient(ClientConfig{BaseURL: server.URL, KeyDelay: 10 * time.Millisecond, MaxRetries: 1})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	ctx := context.Background()
	err = client.SendSequence(ctx, []string{"Home", "Up", "Select"})
	if err != nil {
		t.Fatalf("expected retry to succeed, got %v", err)
	}

	if count < 2 {
		t.Fatalf("expected at least two attempts, got %d", count)
	}
}

func TestRestartYouTubeUsesSequence(t *testing.T) {
	received := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = append(received, r.URL.Path)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := NewClient(ClientConfig{BaseURL: server.URL, KeyDelay: 1 * time.Millisecond})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	if err := client.RestartYouTube(context.Background()); err != nil {
		t.Fatalf("RestartYouTube() error = %v", err)
	}

	if len(received) != len(DefaultRestartSequence) {
		t.Fatalf("expected %d calls, got %d", len(DefaultRestartSequence), len(received))
	}
}
