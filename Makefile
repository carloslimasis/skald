# skald — build & developer tooling
# Version metadata is injected into github.com/carloslimasis/skald/internal/version

BINARY      := skald
CMD         := ./cmd/skald
VERSION_PKG := github.com/carloslimasis/skald/internal/version

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -s -w \
	-X $(VERSION_PKG).Version=$(VERSION) \
	-X $(VERSION_PKG).Commit=$(COMMIT) \
	-X $(VERSION_PKG).Date=$(DATE)

GO      ?= go
GOBIN   ?= $(shell $(GO) env GOPATH)/bin

.DEFAULT_GOAL := help

## help: Show this help.
.PHONY: help
help:
	@echo "skald — available targets:"
	@grep -E '^## [a-zA-Z_-]+:' $(MAKEFILE_LIST) | sed 's/## //' | \
		awk -F ':' '{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

## build: Build the binary with version metadata into ./bin.
.PHONY: build
build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o bin/$(BINARY) $(CMD)

## run: Build and run the binary.
.PHONY: run
run:
	$(GO) run -ldflags '$(LDFLAGS)' $(CMD)

## test: Run the test suite with the race detector.
.PHONY: test
test:
	$(GO) test -race ./...

## cover: Run tests with coverage and print a summary.
.PHONY: cover
cover:
	$(GO) test -race -covermode=atomic -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out | tail -n 1

## lint: Run golangci-lint.
.PHONY: lint
lint:
	golangci-lint run ./...

## fmt: Format the code (gofmt + goimports via golangci-lint fmt).
.PHONY: fmt
fmt:
	$(GO) fmt ./...
	golangci-lint fmt ./... 2>/dev/null || true

## vet: Run go vet.
.PHONY: vet
vet:
	$(GO) vet ./...

## tidy: Tidy and verify go.mod / go.sum.
.PHONY: tidy
tidy:
	$(GO) mod tidy
	$(GO) mod verify

## snapshot: Build a local, unpublished release with goreleaser.
.PHONY: snapshot
snapshot:
	goreleaser release --snapshot --clean

## install: Install the binary into GOBIN.
.PHONY: install
install:
	CGO_ENABLED=0 $(GO) install -trimpath -ldflags '$(LDFLAGS)' $(CMD)

## demos: Regenerate the README GIF demos with VHS (requires vhs, ttyd, ffmpeg).
.PHONY: demos
demos: build
	@demo_home=$$(mktemp -d); \
	PATH="$(CURDIR)/bin:$$PATH" SKALD_DEMO_HOME=$$demo_home vhs docs/vhs/demo-cli.tape; \
	PATH="$(CURDIR)/bin:$$PATH" SKALD_DEMO_HOME=$$demo_home vhs docs/vhs/demo-tui.tape; \
	rm -rf $$demo_home

## completions: Generate shell completion scripts into ./completions.
.PHONY: completions
completions:
	@mkdir -p completions
	@for sh in bash zsh fish; do \
		$(GO) run $(CMD) completion $$sh > completions/$(BINARY).$$sh; \
		echo "  wrote completions/$(BINARY).$$sh"; \
	done

## clean: Remove build and coverage artifacts.
.PHONY: clean
clean:
	rm -rf bin/ dist/ completions/ coverage.out coverage.*
	$(GO) clean
