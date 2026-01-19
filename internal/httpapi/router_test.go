package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jasonwashburn/thisone/internal/service"
)

type fakeService struct {
	result *service.Result
	err    error
}

func (f *fakeService) RestartCurrent(ctx context.Context) (*service.Result, error) {
	return f.result, f.err
}

func TestHandleThisOneSuccess(t *testing.T) {
	svc := &fakeService{result: &service.Result{Duration: 150 * time.Millisecond}}
	router := NewRouter(svc, time.Second)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
}

func TestHandleThisOneMethodNotAllowed(t *testing.T) {
	router := NewRouter(&fakeService{}, time.Second)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Code)
	}
}

func TestHandleThisOneTimeout(t *testing.T) {
	svc := &fakeService{err: context.DeadlineExceeded}
	router := NewRouter(svc, 10*time.Millisecond)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected 504, got %d", rr.Code)
	}
}

func TestHandleThisOneServiceError(t *testing.T) {
	svc := &fakeService{err: errors.New("roku failure")}
	router := NewRouter(svc, time.Second)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rr.Code)
	}
}

func TestHandleThisOneRokuUnavailable(t *testing.T) {
	svc := &fakeService{err: service.ErrRokuUnavailable}
	router := NewRouter(svc, time.Second)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 for Roku unavailable, got %d", rr.Code)
	}
}
