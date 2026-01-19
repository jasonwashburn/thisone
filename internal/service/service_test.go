package service

import (
	"context"
	"errors"
	"testing"
)

type fakeRoku struct {
	err error
}

func (f *fakeRoku) RestartYouTube(ctx context.Context) error {
	if f.err != nil {
		return f.err
	}
	return nil
}

func TestRestartCurrentSuccess(t *testing.T) {
	svc := &Service{rokuClient: &fakeRoku{}}
	ctx := context.Background()

	result, err := svc.RestartCurrent(ctx)
	if err != nil {
		t.Fatalf("RestartCurrent() error = %v", err)
	}

	if result.Duration <= 0 {
		t.Fatalf("expected positive duration")
	}
}

func TestRestartCurrentError(t *testing.T) {
	svc := &Service{rokuClient: &fakeRoku{err: errors.New("boom")}}
	ctx := context.Background()

	if _, err := svc.RestartCurrent(ctx); err == nil {
		t.Fatalf("expected error when Roku client fails")
	}
}

func TestRestartCurrentRequiresClient(t *testing.T) {
	svc := &Service{}
	if _, err := svc.RestartCurrent(context.Background()); err == nil {
		t.Fatalf("expected error when Roku client missing")
	}
}
