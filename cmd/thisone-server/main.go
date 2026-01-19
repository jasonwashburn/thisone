package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jasonwashburn/thisone/internal/config"
	"github.com/jasonwashburn/thisone/internal/httpapi"
	"github.com/jasonwashburn/thisone/internal/logging"
	"github.com/jasonwashburn/thisone/internal/roku"
	"github.com/jasonwashburn/thisone/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	rokuBase, err := url.Parse(cfg.RokuBaseURL)
	if err != nil {
		log.Fatalf("invalid Roku base URL: %v", err)
	}

	rokuDeviceAddr := rokuBase.Host
	if rokuDeviceAddr == "" {
		rokuDeviceAddr = cfg.RokuBaseURL
	}

	logger := logging.NewLogger()
	logger.Info("configuration loaded", "config", cfg)

	rokuClient, err := roku.NewClient(roku.ClientConfig{
		BaseURL:       cfg.RokuBaseURL,
		HTTPTimeout:   cfg.RokuHTTPTimeout,
		KeyDelay:      cfg.KeypressDelay,
		MaxRetries:    cfg.RokuMaxRetries,
		RetryDelay:    cfg.RokuRetryDelay,
		BackoffFactor: cfg.RokuBackoffFactor,
	})
	if err != nil {
		log.Fatalf("failed to create roku client: %v", err)
	}

	svc := service.New(rokuClient, service.StrategyConfig{
		LeftPressCount:             cfg.LeftPressCount,
		SmartRewindEnabled:         cfg.SmartRewindEnabled,
		SmartRewindSecondsPerPress: cfg.SmartRewindSecondsPerPress,
		SmartRewindMinPresses:      cfg.SmartRewindMinPresses,
		SmartRewindMaxPresses:      cfg.SmartRewindMaxPresses,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	router := httpapi.NewRouter(svc, cfg.RequestTimeout, cfg)
	router.Register(mux)

	wrappedHandler := loggingMiddleware(logger, rokuDeviceAddr, mux)

	srv := &http.Server{
		Addr:         cfg.ServerAddress,
		Handler:      wrappedHandler,
		ReadTimeout:  cfg.RequestTimeout + time.Second,
		WriteTimeout: cfg.RequestTimeout + time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("server started", "addr", cfg.ServerAddress)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	logger.Info("shutting down server")
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}

func loggingMiddleware(logger *slog.Logger, rokuDeviceAddr string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)

		completedAt := time.Now()
		duration := completedAt.Sub(start)
		logger.Info("request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration", duration,
			"clientAddr", clientAddress(r),
			"rokuDeviceAddr", rokuDeviceAddr,
			"mediaPosition", humanMediaPosition(recorder.result),
			"mediaPlugin", mediaPlugin(recorder.result),
		)
	})
}

func humanMediaPosition(res *service.Result) string {
	if res == nil {
		return ""
	}
	pos := res.MediaPosition
	if pos <= 0 {
		return ""
	}
	m := int(pos / time.Minute)
	s := int((pos % time.Minute) / time.Second)
	return fmt.Sprintf("%d:%02d", m, s)
}

func mediaPlugin(res *service.Result) string {
	if res == nil {
		return ""
	}
	return res.MediaPluginName
}

func clientAddress(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		candidate := strings.TrimSpace(parts[0])
		if candidate != "" {
			return candidate
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}

	return r.RemoteAddr
}

// statusRecorder captures HTTP status codes for logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
	result *service.Result
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

// RecordResult allows handlers to pass execution results for logging.
func (sr *statusRecorder) RecordResult(res *service.Result) {
	sr.result = res
}
