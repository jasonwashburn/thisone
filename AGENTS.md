# Agent Guidelines for `thisone`

This file provides best practices and critical technical info for AI coding agents and code assistants operating in this repository.

## Project Overview

- **Mission**: Build a local-only Go API to control a Roku TV, providing instant restart of the current YouTube video (the “This One” command). Web and CLI clients will use this API as their backend.
- **Main Language**: Go (≥1.20)
- **Module Path**: `github.com/jasonwashburn/thisone`
- **API Trust Scope**: Home network only—never expose endpoints/credentials publicly.
- **Roku Discovery**: Use static IP for now (see `RokuBaseURL` config).
- **Config Introspection**: Access full config at `GET /api/v1/config`.
- **Auth**: None (trusted LAN). Explicitly document any future security changes.

## Current Repo State

- Packages in `internal/` and `cmd/`, testable and idiomatic Go structure.
- No Cursor or Copilot custom rule files exist—no need to search for or honor them.

## Build, Lint, & Test Commands

**These commands work from the repo root.**

### Build
```bash
# Build everything
go build ./...
# Build a specific package
go build ./internal/service
# Install binaries
go install ./...
```

### Test
```bash
# Run all tests
go test ./...
# Verbose, all packages
go test -v ./...
# Single function in one file
go test -run '^TestMyFunc$' ./internal/service
# Tests matching a pattern
go test -run 'SmartRewind' ./...
# Show/rank coverage for all tests
go test -cover ./...
# Save/inspect coverage for later
(go test -coverprofile=coverage.out ./...) && go tool cover -html=coverage.out
# Race detector
 go test -race ./...
```

### Lint & Format
```bash
# Format all code (REQUIRED before commit)
go fmt ./...
# Organize/cleanup imports (if available)
goimports -w .
# Static analysis
go vet ./...
# Keep go.mod/go.sum tidy
go mod tidy
go mod verify
```

### Running
```bash
# Run the main server from root
go run ./cmd/thisone-server/main.go
# Or if main.go in root:
go run .
```

## Code Style Guidelines

### File Layout & Imports
- One package per directory.
- Put tests in `*_test.go` files near code.
- CLI/entry: keep in `cmd/`, shared/business logic in `internal/`.
- Prefer `goimports`—group imports as:
  1. Standard lib
  2. Third-party
  3. This repo/internal
- Example:
```go
import (
	"context"
	"time"

	"github.com/jasonwashburn/thisone/internal/service"
)
```

### Formatting
- Always use tabs (NEVER spaces for indent!)
- Before commit: run `go fmt`.
- Line length can exceed 80, but stay readable (100 max is best).

### Naming Conventions
- Packages: lower-case, NEVER underscores (e.g., `roku`, `service`).
- Files: lower-case, use underscores if needed for separation.
- Types: PascalCase; variables/functions: camelCase (unless exported: then PascalCase). Constants: prefer camelCase. Only use ALL_CAPS for legacy/env.
- Interfaces: end with -er (e.g., `Reader`, `Provider`), unless domain-specific.
- Acronyms: preserve full caps (`HTTPServer`, not `HttpServer`).

### Types, Structures, and Primitives
- Use clear custom types for domain concepts (don’t overuse plain strings/ints).
- Example:
```go
type ChannelID string
```

### Error Handling
- Always check errors—never ignore!
- Return errors as final value in multi-return.
- Use `%w` in `fmt.Errorf` for wrap/trace.
- Use custom error types for persistent error scenarios.
- Example:
```go
if err != nil {
	return nil, fmt.Errorf("roku send error: %w", err)
}
```

### Comments and Documentation
- Doc comments required for all exported symbols (types, funcs, vars), start with type/fun name.
- Full sentences, actionable explanation.
- Example:
```go
// RestartCurrent restarts the current video on the Roku.
func (s *Service) RestartCurrent(ctx context.Context) (*Result, error) {
	...
}
```

### Test Writing
- Use table-driven tests for all non-trivial logic.
- Test files: `foo_test.go` next to `foo.go`.
- Test function format: `TestThing`, `TestThing_Scenario`.
- Use subtests (`t.Run`) for scenario/naming clarity.
- Assert via `t.Errorf`, not panic/fatal except for required aborts.
- Example:
```go
func TestCalc(t *testing.T) {
	cases := []struct{
		name string
		a,b int
		want int
	}{ ... }
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := myAdd(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
```

### Context Use
- Always accept context as 1st arg if func may block/cancel.
- Never store context in a struct.
- Pass ctx chain for API/net functions.
- Example:
```go
func DoThing(ctx context.Context, arg int) error
```

### Concurrency
- Use channels for safe goroutine comms.
- Use sync primitives (`sync.Mutex`, `sync.WaitGroup`), never custom locking.
- Always clean up goroutines. Use context cancelation for lifecycle.

### Misc/Design Patterns
- Functions: prefer single responsibility.
- Favor composition (embedding/interfaces) over inheritance.
- Use dependency injection (pass config, no globals!).
- After changes: run `go mod tidy`.
- Tests must never leave state or change config.

## If You’re an Agent: Checklist Before Commit
- Code is tested (run `go test ./...`).
- Code is formatted (run `go fmt ./...`).
- Imports are clean with `goimports`.
- Errors are wrapped and never ignored.
- All exported API is commented clearly.

# End of AGENTS.md
