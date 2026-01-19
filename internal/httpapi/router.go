// Package httpapi wires HTTP handlers for the This One API.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jasonwashburn/thisone/internal/config"
	"github.com/jasonwashburn/thisone/internal/service"
)

type restartService interface {
	RestartCurrent(ctx context.Context) (*service.Result, error)
}

// Router wires HTTP handlers for the API.
type Router struct {
	service        restartService
	requestTimeout time.Duration
	config         config.Config
}

type configSnapshot struct {
	RokuBaseURL                string  `json:"rokuBaseURL"`
	ServerAddress              string  `json:"serverAddress"`
	RequestTimeout             string  `json:"requestTimeout"`
	RokuHTTPTimeout            string  `json:"rokuHTTPTimeout"`
	KeypressDelay              string  `json:"keypressDelay"`
	ShutdownTimeout            string  `json:"shutdownTimeout"`
	RokuMaxRetries             int     `json:"rokuMaxRetries"`
	RokuRetryDelay             string  `json:"rokuRetryDelay"`
	RokuBackoffFactor          float64 `json:"rokuBackoffFactor"`
	LeftPressCount             int     `json:"leftPressCount"`
	SmartRewindEnabled         bool    `json:"smartRewindEnabled"`
	SmartRewindSecondsPerPress float64 `json:"smartRewindSecondsPerPress"`
	SmartRewindMinPresses      int     `json:"smartRewindMinPresses"`
	SmartRewindMaxPresses      int     `json:"smartRewindMaxPresses"`
}

type resultRecorder interface {
	RecordResult(*service.Result)
}

// NewRouter constructs a Router.
func NewRouter(svc restartService, requestTimeout time.Duration, cfg config.Config) *Router {
	return &Router{service: svc, requestTimeout: requestTimeout, config: cfg}
}

// Register registers handlers on the provided ServeMux.
func (r *Router) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/thisone", r.handleThisOne)
	mux.HandleFunc("/api/v1/config", r.handleConfig)
}

func (r *Router) handleThisOne(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"status":  "error",
			"message": "method not allowed",
		})
		return
	}

	ctx := req.Context()
	var cancel context.CancelFunc
	if r.requestTimeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, r.requestTimeout)
		defer cancel()
	}

	result, err := r.service.RestartCurrent(ctx)
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			status = http.StatusGatewayTimeout
		} else if errors.Is(err, service.ErrRokuUnavailable) {
			status = http.StatusBadGateway
		}
		writeJSON(w, status, map[string]string{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	if recorder, ok := w.(resultRecorder); ok {
		recorder.RecordResult(result)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"duration": result.Duration.String(),
		"media": map[string]any{
			"position": result.MediaPosition.String(),
			"plugin":   result.MediaPluginName,
		},
	})
}

func (r *Router) handleConfig(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"status":  "error",
			"message": "method not allowed",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"config": r.snapshotConfig(),
	})
}

func (r *Router) snapshotConfig() configSnapshot {
	return configSnapshot{
		RokuBaseURL:                r.config.RokuBaseURL,
		ServerAddress:              r.config.ServerAddress,
		RequestTimeout:             r.config.RequestTimeout.String(),
		RokuHTTPTimeout:            r.config.RokuHTTPTimeout.String(),
		KeypressDelay:              r.config.KeypressDelay.String(),
		ShutdownTimeout:            r.config.ShutdownTimeout.String(),
		RokuMaxRetries:             r.config.RokuMaxRetries,
		RokuRetryDelay:             r.config.RokuRetryDelay.String(),
		RokuBackoffFactor:          r.config.RokuBackoffFactor,
		LeftPressCount:             r.config.LeftPressCount,
		SmartRewindEnabled:         r.config.SmartRewindEnabled,
		SmartRewindSecondsPerPress: r.config.SmartRewindSecondsPerPress,
		SmartRewindMinPresses:      r.config.SmartRewindMinPresses,
		SmartRewindMaxPresses:      r.config.SmartRewindMaxPresses,
	}
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
