# Agent Guidelines for thisone

This document provides essential information for AI coding agents working in this repository.

## Project Overview

- **Mission**: Build a local-only API that controls a Roku television so the "This One" command instantly restarts the current YouTube video. Future clients include a single-click web button and a CLI helper.
- **Language**: Go 1.25.6
- **Module**: `github.com/jasonwashburn/thisone`
- **Project Type**: Go module

## Current State
- Repository currently contains only `go.mod`; expect to scaffold packages, tests, and tooling from scratch.
- No external dependencies or generated artifacts have been committed yet.
- No CI, lint configs, or documentation beyond this file; establish foundations as features are added.

## Constraints & Roadmap
- API runs on the home network only; do not expose endpoints or credentials beyond the LAN.
- Roku device uses a static IP; surface a configuration option rather than discovery logic for now. Prefer direct IP addresses (router hostnames often return 403) and ensure Settings → System → Advanced system settings → Control by mobile apps → Network access → Default is enabled.
- `/query/media-player` returns plugin metadata and playback position for YouTube on this Roku build; the service can use it to adapt rewind depth. Runtime config is logged at startup and exposed at `GET /api/v1/config` to aid debugging.
- Authentication is deferred because LAN access is considered trusted; document any future changes clearly.
- First milestone is a Roku control service that can restart the active YouTube video on demand, enabling later web-button and CLI clients to call a single endpoint.

## Build, Test, and Lint Commands

### Building
```bash
# Build all packages
go build ./...

# Build specific package
go build ./path/to/package

# Build and install
go install ./...
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run a specific test function
go test -run TestFunctionName ./path/to/package

# Run tests matching a pattern
go test -run "TestPattern" ./...

# Run tests with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run tests with race detector
go test -race ./...
```

### Linting and Formatting
```bash
# Format code (always run before committing)
go fmt ./...

# Run go vet for static analysis
go vet ./...

# Run goimports (if installed)
goimports -w .

# Tidy dependencies
go mod tidy

# Verify dependencies
go mod verify
```

### Running
```bash
# Run main package
go run .

# Run specific file
go run main.go
```

## Code Style Guidelines

### File Organization
- One package per directory
- Test files: `*_test.go` in the same directory as the code they test
- Main package in root or `cmd/` directory for CLI applications
- Internal packages in `internal/` (not importable by external projects)
- Public packages in descriptive directories

### Imports
- Use `goimports` to automatically organize imports
- Import groups (separated by blank lines):
  1. Standard library
  2. External dependencies
  3. Internal packages
- Example:
```go
import (
    "context"
    "fmt"
    
    "github.com/pkg/errors"
    
    "github.com/jasonwashburn/thisone/internal/config"
)
```

### Formatting
- **Always** use `go fmt` before committing
- Use tabs for indentation (Go standard)
- Line length: aim for 80-100 characters (not strict)
- Use `gofmt` or `goimports` for consistent formatting

### Naming Conventions
- **Packages**: lowercase, single word, no underscores (e.g., `http`, `strconv`)
- **Files**: lowercase with underscores if needed (e.g., `user_service.go`)
- **Variables/Functions**: camelCase for unexported, PascalCase for exported
- **Constants**: camelCase or PascalCase (not SCREAMING_CASE unless legacy)
- **Interfaces**: single-method interfaces end in `-er` (e.g., `Reader`, `Writer`)
- **Acronyms**: maintain case (e.g., `HTTPServer`, `IDParser`, not `HttpServer`)

### Types and Declarations
- Prefer explicit type declarations for public APIs
- Use type inference (`:=`) for local variables when clear
- Define custom types for domain concepts (not primitive obsession)
- Example:
```go
type UserID string  // Better than using string directly
type Config struct {
    APIKey string
    Timeout time.Duration
}
```

### Error Handling
- **Always** check errors, never ignore them
- Return errors as the last return value
- Use `fmt.Errorf` with `%w` for error wrapping
- Create custom error types for package-specific errors
- Example:
```go
if err != nil {
    return fmt.Errorf("failed to connect: %w", err)
}
```

### Comments and Documentation
- All exported functions, types, and constants **must** have doc comments
- Doc comments start with the name being documented
- Use complete sentences
- Example:
```go
// UserService handles user-related operations.
type UserService struct {}

// GetUser retrieves a user by ID from the database.
func (s *UserService) GetUser(id UserID) (*User, error) {
    // implementation
}
```

### Testing
- Table-driven tests for multiple test cases
- Test file naming: `foo_test.go` for `foo.go`
- Test function naming: `TestFunctionName` or `TestFunctionName_Scenario`
- Use subtests with `t.Run()` for organized test cases
- Example:
```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name string
        a, b int
        want int
    }{
        {"positive", 1, 2, 3},
        {"negative", -1, -2, -3},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Add(tt.a, tt.b)
            if got != tt.want {
                t.Errorf("Add() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Context Usage
- Pass `context.Context` as the first parameter to functions that need it
- Don't store contexts in structs
- Example: `func DoWork(ctx context.Context, data string) error`

### Concurrency
- Use channels for communication between goroutines
- Use mutexes (`sync.Mutex`) for protecting shared state
- Always handle goroutine lifecycle and cleanup
- Use `sync.WaitGroup` or `errgroup.Group` for goroutine coordination

## Common Patterns

### Constructor Functions
```go
// New creates a new Service with the given config.
func New(cfg Config) *Service {
    return &Service{config: cfg}
}
```

### Options Pattern (for complex configuration)
```go
type Option func(*Service)

func WithTimeout(d time.Duration) Option {
    return func(s *Service) { s.timeout = d }
}

func New(opts ...Option) *Service {
    s := &Service{/* defaults */}
    for _, opt := range opts {
        opt(s)
    }
    return s
}
```

## Additional Notes

- Keep functions small and focused (single responsibility)
- Prefer composition over inheritance (embed types when needed)
- Use interfaces for abstraction, but don't over-abstract
- Run `go mod tidy` after adding/removing dependencies
- Check in `go.sum` for reproducible builds
- Avoid global variables; use dependency injection
