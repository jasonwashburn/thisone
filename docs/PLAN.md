# MVP Implementation Plan

This document outlines the concrete steps to deliver the minimum viable product for the local-only Roku control API that restarts the current YouTube video.

## 1. Project Foundations

### 1.1 Repository Hygiene **(DONE)**
- Add `.gitignore` suitable for Go projects (binaries, coverage files, etc.).
- Provide a minimal `README.md` describing the project mission.
- Include license if required (optional for MVP).

### 1.2 Application Skeleton **(DONE)**
- Scaffold `cmd/thisone-server/main.go` as the entrypoint.
- Wire configuration loading and HTTP server bootstrap.
- Ensure graceful shutdown handling via `context` and `os/signal`.

### 1.3 Configuration Layer **(DONE)**
- Create `internal/config` package that loads:
  - Roku device static IP and optional port.
  - HTTP server bind address.
  - Request timeout and retry limits.
- Support environment variables and sane defaults.
- Validate configuration and surface clear errors.

### 1.4 Logging Utilities **(Partial)**
- Wrap Go's `log/slog` or standard `log` with request-scoped helpers. *(basic structured logger in place; correlation IDs still pending)*
- Ensure logs include timestamps and correlation IDs when available.

## 2. Roku Control Layer

### 2.1 Roku Client Package **(DONE)**
- Implement `internal/roku` with:
  - `Client` struct holding HTTP client and base URL.
  - Methods `SendKey(ctx, key string)` and `SendSequence(ctx, []Key)`.
  - Command constants for Roku ECP (e.g., `Home`, `Play`, `Rewind`).
- Support configurable HTTP timeouts and retry/backoff for transient failures.

### 2.2 Restart Sequence **(DONE)**
- Provide `RestartYouTube(ctx context.Context)` that executes the key sequence to restart the current video (e.g., `Home`, `Select`, `Home`, etc.).
- Make the sequence configurable via slice for future experimentation.

### 2.3 Testing **(DONE)**
- Unit tests using `httptest.Server` to simulate Roku responses.
- Table-driven tests covering success, timeouts, retries, and error propagation.

## 3. Service Layer

### 3.1 Orchestration Package **(DONE)**
- Create `internal/service` exposing a `Service` struct with dependency-injected Roku client.
- Public method `RestartCurrent(ctx context.Context) (*Result, error)` that:
  - Records start/end timestamps.
  - Calls `roku.Client.RestartYouTube`.
  - Produces structured result with duration and Roku response metadata.

### 3.2 Error Handling **(DONE)**
- Wrap errors with context using `%w`.
- Distinguish between user-facing errors (e.g., Roku unreachable) and internal failures (config, coding errors).

### 3.3 Testing **(DONE)**
- Define a mock interface for Roku client to unit test service logic.
- Cover timeout propagation, retries, and result struct formatting.

## 4. HTTP API Layer

### 4.1 Handler Package **(DONE)**
- Implement `internal/httpapi` (or `internal/server`) with:
  - Router setup using standard `net/http` and `http.ServeMux` (swap later if needed).
  - Middleware for request logging, panic recovery, and optional LAN origin check.
  - Health endpoint `GET /healthz` returning simple status.

### 4.2 "This One" Endpoint **(DONE)**
- `POST /api/v1/thisone` handler responsibilities:
  - Parse context timeout (default few seconds).
  - Invoke service `RestartCurrent`.
  - Return JSON response containing status, duration, and message.
  - Use appropriate HTTP status codes (200 success, 502 for Roku failure, 500 for server errors).

### 4.3 Testing **(DONE)**
- Use `httptest.NewServer` and dependency injection to test handlers without real Roku.
- Cover success path, service errors, invalid methods, and panic handling.

## 5. Tooling and Quality Gates

### 5.1 Makefile / Task Runner
- Add `Makefile` targets:
  - `make run` (runs server with default config). **(DONE)**
  - `make test` (runs `go test ./...`). **(DONE)**
  - `make fmt`/`make lint` (runs `go fmt` and `go vet`). **(DONE)**

### 5.2 Linting & Formatting **(DONE)**
- Enforce `go fmt` before commits.
- Run `go vet ./...` as part of CI later; optional `golangci-lint` future addition. *(Local Makefile lint target now runs `go vet` and `golangci-lint`.)*

### 5.3 Testing Strategy **(Ongoing)**
- Maintain high coverage for `internal/roku`, `internal/service`, and handlers.
- Use table-driven tests and mocks; avoid direct network calls.

## 6. Documentation & Future Work

### 6.1 Documentation
- Update `README.md` with setup instructions, config options, and curl examples.
- Expand `AGENTS.md` when new workflows or constraints emerge (e.g., CLI client specifics).
- Document Roku-specific quirks (required delays between key presses, etc.) once confirmed.
- Provide manual test helper notes (e.g., `scripts/test-roku-sequence.sh --count 160 --delay 0.05`). **(DONE)**
- Capture findings from `/query/media-player` (YouTube returns plugin and position) and track smart rewind strategy defaults. **(Documented in README defaults and smart rewind table)**

### 6.2 Future Enhancements
- Web button client and CLI helper calling the same API endpoint.
- Authentication or LAN allowlist if needed.
- Roku discovery or multi-device support.
- Metrics/observability (Prometheus or structured logs).
- Retry policies per command sequence.

## Execution Order Overview

1. Project scaffolding + config/logging utilities.
2. Roku client with tested restart sequence.
3. Service orchestrator + tests.
4. HTTP API handlers + tests.
5. Makefile/tooling + documentation updates.
6. Manual LAN testing and polish.

This plan should guide the MVP implementation while leaving flexibility for future clients and enhancements.
