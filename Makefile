# Developer conveniences for thisone

GO ?= go

.PHONY: run
run:
	@echo "Starting server (ensure env vars are exported or .env sourced beforehand)"
	$(GO) run ./cmd/thisone-server

.PHONY: test
test:
	$(GO) test ./...

.PHONY: fmt
fmt:
	$(GO) fmt ./...

.PHONY: lint
lint:
	$(GO) vet ./...
	golangci-lint run ./...
