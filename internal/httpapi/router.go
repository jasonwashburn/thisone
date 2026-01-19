package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/jasonwashburn/thisone/internal/service"
)

// Router wires HTTP handlers for the API.
type Router struct {
	service *service.Service
}

// NewRouter constructs a Router.
func NewRouter(svc *service.Service) *Router {
	return &Router{service: svc}
}

// Register registers handlers on the provided ServeMux.
func (r *Router) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/thisone", r.handleThisOne)
}

func (r *Router) handleThisOne(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	ctx := req.Context()
	result, err := r.service.RestartCurrent(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "ok",
		"duration": result.Duration.String(),
	})
}
