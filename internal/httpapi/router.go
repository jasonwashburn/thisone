package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jasonwashburn/thisone/internal/service"
)

type restartService interface {
	RestartCurrent(ctx context.Context) (*service.Result, error)
}

// Router wires HTTP handlers for the API.
type Router struct {
	service        restartService
	requestTimeout time.Duration
}

// NewRouter constructs a Router.
func NewRouter(svc restartService, requestTimeout time.Duration) *Router {
	return &Router{service: svc, requestTimeout: requestTimeout}
}

// Register registers handlers on the provided ServeMux.
func (r *Router) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/thisone", r.handleThisOne)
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

	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"duration": result.Duration.String(),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
