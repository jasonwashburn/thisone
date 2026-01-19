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

func TestMediaPlayerParsesResponse(t *testing.T) {
	reply := `<?xml version="1.0" encoding="UTF-8" ?>
<player state="play" error="false">
	<plugin id="837" name="YouTube" bandwidth="5000000 bps" />
	<format audio="aac" video="vp9" captions="none" drm="none" />
	<position>213302 ms</position>
	<duration>900000 ms</duration>
</player>`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/query/media-player" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(reply))
	}))
	defer server.Close()

	client, err := NewClient(ClientConfig{BaseURL: server.URL})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	status, err := client.MediaPlayer(context.Background())
	if err != nil {
		t.Fatalf("MediaPlayer() error = %v", err)
	}

	if status.Plugin.Name != "YouTube" {
		t.Fatalf("expected YouTube plugin, got %s", status.Plugin.Name)
	}
	if status.PositionMillis != 213302 {
		t.Fatalf("expected position 213302, got %d", status.PositionMillis)
	}
}
