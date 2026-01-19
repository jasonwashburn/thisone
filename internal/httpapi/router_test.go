package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jasonwashburn/thisone/internal/config"
	"github.com/jasonwashburn/thisone/internal/service"
)

func newTestConfig() config.Config {
	return config.Config{
		RokuBaseURL:                "http://192.168.1.100:8060",
		ServerAddress:              ":8080",
		RequestTimeout:             time.Second,
		RokuHTTPTimeout:            500 * time.Millisecond,
		KeypressDelay:              100 * time.Millisecond,
		ShutdownTimeout:            5 * time.Second,
		RokuMaxRetries:             1,
		RokuRetryDelay:             200 * time.Millisecond,
		RokuBackoffFactor:          1.5,
		LeftPressCount:             3,
		SmartRewindEnabled:         true,
		SmartRewindSecondsPerPress: 10,
		SmartRewindMinPresses:      2,
		SmartRewindMaxPresses:      200,
	}
}

type fakeService struct {
	result *service.Result
	err    error
}

func (f *fakeService) RestartCurrent(ctx context.Context) (*service.Result, error) {
	return f.result, f.err
}

func TestHandleThisOneSuccess(t *testing.T) {
	svc := &fakeService{result: &service.Result{Duration: 150 * time.Millisecond}}
	router := NewRouter(svc, time.Second, newTestConfig())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
}

func TestHandleThisOneMethodNotAllowed(t *testing.T) {
	router := NewRouter(&fakeService{}, time.Second, newTestConfig())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Code)
	}
}

func TestHandleThisOneTimeout(t *testing.T) {
	svc := &fakeService{err: context.DeadlineExceeded}
	router := NewRouter(svc, 10*time.Millisecond, newTestConfig())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected 504, got %d", rr.Code)
	}
}

func TestHandleThisOneServiceError(t *testing.T) {
	svc := &fakeService{err: errors.New("roku failure")}
	router := NewRouter(svc, time.Second, newTestConfig())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rr.Code)
	}
}

func TestHandleThisOneRokuUnavailable(t *testing.T) {
	svc := &fakeService{err: service.ErrRokuUnavailable}
	router := NewRouter(svc, time.Second, newTestConfig())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/thisone", nil)
	rr := httptest.NewRecorder()

	router.handleThisOne(rr, req)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 for Roku unavailable, got %d", rr.Code)
	}
}

func TestHandleConfigReturnsSnapshot(t *testing.T) {
	svc := &fakeService{}
	router := NewRouter(svc, time.Second, newTestConfig())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/config", nil)
	rr := httptest.NewRecorder()

	router.handleConfig(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var payload struct {
		Status string         `json:"status"`
		Config configSnapshot `json:"config"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}

	if payload.Status != "ok" {
		t.Fatalf("expected status ok, got %s", payload.Status)
	}
	if payload.Config.ServerAddress != ":8080" {
		t.Fatalf("expected server address :8080, got %s", payload.Config.ServerAddress)
	}
}

func TestHandleConfigMethodNotAllowed(t *testing.T) {
	router := NewRouter(&fakeService{}, time.Second, newTestConfig())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/config", nil)
	rr := httptest.NewRecorder()

	router.handleConfig(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Code)
	}
}
