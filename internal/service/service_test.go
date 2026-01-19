package service

import (
	"context"
	"errors"
	"testing"

	"github.com/jasonwashburn/thisone/internal/roku"
)

type fakeRoku struct {
	err         error
	sequence    []string
	mediaStatus *roku.MediaPlayerStatus
}

func (f *fakeRoku) SendSequence(ctx context.Context, keys []string) error {
	f.sequence = append([]string(nil), keys...)
	return f.err
}

func (f *fakeRoku) MediaPlayer(ctx context.Context) (*roku.MediaPlayerStatus, error) {
	if f.mediaStatus == nil {
		return nil, roku.ErrMediaPlayerUnsupported
	}
	return f.mediaStatus, nil
}

func TestRestartCurrentSuccess(t *testing.T) {
	client := &fakeRoku{}
	svc := New(client, StrategyConfig{LeftPressCount: 3, SmartRewindEnabled: false})

	result, err := svc.RestartCurrent(context.Background())
	if err != nil {
		t.Fatalf("RestartCurrent() error = %v", err)
	}

	if result.LeftPresses != 3 {
		t.Fatalf("expected 3 left presses, got %d", result.LeftPresses)
	}
	if len(client.sequence) != 4 || client.sequence[3] != "Select" {
		t.Fatalf("expected Left*3 + Select, got %v", client.sequence)
	}
}

func TestRestartCurrentError(t *testing.T) {
	client := &fakeRoku{err: errors.New("boom")}
	svc := New(client, StrategyConfig{LeftPressCount: 2})

	if _, err := svc.RestartCurrent(context.Background()); err == nil {
		t.Fatalf("expected error when Roku client fails")
	}
}

func TestSmartRewindUsesMediaPosition(t *testing.T) {
	client := &fakeRoku{
		mediaStatus: &roku.MediaPlayerStatus{
			Plugin:         roku.PluginInfo{Name: "YouTube"},
			PositionMillis: 60000,
		},
	}
	svc := New(client, StrategyConfig{
		SmartRewindEnabled:         true,
		SmartRewindSecondsPerPress: 10,
		SmartRewindMinPresses:      2,
		SmartRewindMaxPresses:      20,
	})

	result, err := svc.RestartCurrent(context.Background())
	if err != nil {
		t.Fatalf("RestartCurrent() error = %v", err)
	}

	if !result.SmartRewindUsed {
		t.Fatalf("expected smart rewind to be used")
	}
	if result.LeftPresses != 6 {
		t.Fatalf("expected 6 left presses, got %d", result.LeftPresses)
	}
}

func TestSmartRewindFallsBack(t *testing.T) {
	client := &fakeRoku{mediaStatus: nil}
	svc := New(client, StrategyConfig{LeftPressCount: 4, SmartRewindEnabled: true})

	result, err := svc.RestartCurrent(context.Background())
	if err != nil {
		t.Fatalf("RestartCurrent() error = %v", err)
	}

	if result.Strategy != "fixed-left" {
		t.Fatalf("expected fixed-left strategy fallback, got %s", result.Strategy)
	}
	if len(client.sequence) != 5 {
		t.Fatalf("expected left sequence length 5, got %d", len(client.sequence))
	}
}

func TestRestartCurrentRequiresClient(t *testing.T) {
	svc := New(nil, StrategyConfig{})
	if _, err := svc.RestartCurrent(context.Background()); err == nil {
		t.Fatalf("expected error when Roku client missing")
	}
}
