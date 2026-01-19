package service

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrRokuUnavailable signals the Roku device could not be reached.
var ErrRokuUnavailable = errors.New("roku unavailable")

// RokuClient abstracts Roku interactions for testability.
type RokuClient interface {
	RestartYouTube(ctx context.Context) error
}

// Service coordinates Roku operations for higher-level APIs.
type Service struct {
	rokuClient RokuClient
}

// Result describes execution metrics for the restart action.
type Result struct {
	StartedAt time.Time
	EndedAt   time.Time
	Duration  time.Duration
}

// New creates a new Service with dependencies.
func New(client RokuClient) *Service {
	return &Service{rokuClient: client}
}

// RestartCurrent restarts the currently playing video.
func (s *Service) RestartCurrent(ctx context.Context) (*Result, error) {
	if s.rokuClient == nil {
		return nil, fmt.Errorf("roku client not configured")
	}

	start := time.Now()
	if err := s.rokuClient.RestartYouTube(ctx); err != nil {
		return nil, fmt.Errorf("restart youtube: %w", err)
	}

	end := time.Now()

	return &Result{
		StartedAt: start,
		EndedAt:   end,
		Duration:  end.Sub(start),
	}, nil
}
