// Package service coordinates Roku restart strategies for higher-level APIs.
package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jasonwashburn/thisone/internal/roku"
)

// ErrRokuUnavailable signals the Roku device could not be reached.
var ErrRokuUnavailable = errors.New("roku unavailable")

// RokuClient abstracts Roku interactions for testability.
type RokuClient interface {
	SendSequence(ctx context.Context, keys []string) error
	MediaPlayer(ctx context.Context) (*roku.MediaPlayerStatus, error)
}

// StrategyConfig describes how the service determines Roku restart sequences.
type StrategyConfig struct {
	LeftPressCount             int
	SmartRewindEnabled         bool
	SmartRewindSecondsPerPress float64
	SmartRewindMinPresses      int
	SmartRewindMaxPresses      int
}

// Service coordinates Roku operations for higher-level APIs.
type Service struct {
	rokuClient RokuClient
	strategy   StrategyConfig
}

// Result describes execution metrics for the restart action.
type Result struct {
	StartedAt       time.Time
	EndedAt         time.Time
	Duration        time.Duration
	Strategy        string
	LeftPresses     int
	SmartRewindUsed bool
	MediaPosition   time.Duration
	MediaPluginName string
}

// New creates a new Service with dependencies.
func New(client RokuClient, cfg StrategyConfig) *Service {
	return &Service{rokuClient: client, strategy: normalizeStrategyConfig(cfg)}
}

// RestartCurrent restarts the currently playing video.
func (s *Service) RestartCurrent(ctx context.Context) (*Result, error) {
	if s.rokuClient == nil {
		return nil, fmt.Errorf("roku client not configured")
	}

	sequence, meta, err := s.planSequence(ctx)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	if err := s.rokuClient.SendSequence(ctx, sequence); err != nil {
		if errors.Is(err, roku.ErrUnavailable) {
			return nil, fmt.Errorf("%w: %v", ErrRokuUnavailable, err)
		}
		return nil, fmt.Errorf("send sequence: %w", err)
	}
	end := time.Now()

	return &Result{
		StartedAt:       start,
		EndedAt:         end,
		Duration:        end.Sub(start),
		Strategy:        meta.Strategy,
		LeftPresses:     meta.LeftPresses,
		SmartRewindUsed: meta.SmartUsed,
		MediaPosition:   meta.MediaPosition,
		MediaPluginName: meta.PluginName,
	}, nil
}

type sequenceMeta struct {
	Strategy      string
	LeftPresses   int
	SmartUsed     bool
	MediaPosition time.Duration
	PluginName    string
}

func (s *Service) planSequence(ctx context.Context) ([]string, sequenceMeta, error) {
	if s.strategy.LeftPressCount <= 0 && !s.strategy.SmartRewindEnabled {
		return roku.DefaultRestartSequence, sequenceMeta{Strategy: "legacy-sequence"}, nil
	}

	if s.strategy.SmartRewindEnabled {
		status, err := s.rokuClient.MediaPlayer(ctx)
		if err == nil && status != nil && isYouTube(status.Plugin.Name) {
			presses := s.calculateSmartPresses(status.PositionMillis)
			if presses > 0 {
				return buildLeftSequence(presses), sequenceMeta{
					Strategy:      "smart-left",
					LeftPresses:   presses,
					SmartUsed:     true,
					MediaPosition: time.Duration(status.PositionMillis) * time.Millisecond,
					PluginName:    status.Plugin.Name,
				}, nil
			}
		}

		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, sequenceMeta{}, err
			}
		}
	}

	if s.strategy.LeftPressCount > 0 {
		return buildLeftSequence(s.strategy.LeftPressCount), sequenceMeta{Strategy: "fixed-left", LeftPresses: s.strategy.LeftPressCount}, nil
	}

	return roku.DefaultRestartSequence, sequenceMeta{Strategy: "legacy-sequence"}, nil
}

func (s *Service) calculateSmartPresses(positionMillis int64) int {
	seconds := float64(positionMillis) / 1000
	perPress := s.strategy.SmartRewindSecondsPerPress
	if perPress <= 0 {
		perPress = 10
	}

	presses := int(math.Ceil(seconds / perPress))
	presses = int(math.Max(float64(presses), float64(s.strategy.SmartRewindMinPresses)))
	presses = int(math.Min(float64(presses), float64(s.strategy.SmartRewindMaxPresses)))

	return presses
}

func normalizeStrategyConfig(cfg StrategyConfig) StrategyConfig {
	if cfg.LeftPressCount < 0 {
		cfg.LeftPressCount = 0
	}
	if cfg.SmartRewindMinPresses < 0 {
		cfg.SmartRewindMinPresses = 0
	}
	if cfg.SmartRewindMaxPresses < cfg.SmartRewindMinPresses {
		cfg.SmartRewindMaxPresses = cfg.SmartRewindMinPresses
	}
	if cfg.SmartRewindMaxPresses > 500 {
		cfg.SmartRewindMaxPresses = 500
	}
	if cfg.SmartRewindSecondsPerPress <= 0 {
		cfg.SmartRewindSecondsPerPress = 10
	}
	return cfg
}

func buildLeftSequence(count int) []string {
	if count < 0 {
		count = 0
	}

	sequence := make([]string, 0, count+1)
	for i := 0; i < count; i++ {
		sequence = append(sequence, "Left")
	}
	sequence = append(sequence, "Select")
	return sequence
}

func isYouTube(name string) bool {
	return strings.EqualFold(name, "YouTube")
}
