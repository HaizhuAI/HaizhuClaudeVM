VERSION := $(shell cat VERSION | tr -d '\r\n')
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo unknown)
LDFLAGS := -s -w \
	-X github.com/HaizhuAI/HaizhuClaudeVM/internal/version.Version=$(VERSION) \
	-X github.com/HaizhuAI/HaizhuClaudeVM/internal/version.Commit=$(COMMIT) \
	-X github.com/HaizhuAI/HaizhuClaudeVM/internal/version.BuildDate=$(DATE)

.PHONY: all ui build test lint clean dev release

all: build

ui:
	cd web && npm ci && npm run build

build: ui
	go build -ldflags "$(LDFLAGS)" -o bin/haizhu-claude-vm ./cmd/haizhu-claude-vm

build-go:
	go build -ldflags "$(LDFLAGS)" -o bin/haizhu-claude-vm ./cmd/haizhu-claude-vm

test:
	go test -v -race ./...
	cd web && npm run build

dev:
	go run ./cmd/haizhu-claude-vm serve --addr 127.0.0.1:18420

clean:
	rm -rf bin dist web/dist/*
	touch web/dist/.gitkeep

release: ui
	mkdir -p dist
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/haizhu-claude-vm-$(VERSION)-windows-amd64.exe ./cmd/haizhu-claude-vm
	GOOS=linux   GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/haizhu-claude-vm-$(VERSION)-linux-amd64 ./cmd/haizhu-claude-vm
	GOOS=linux   GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/haizhu-claude-vm-$(VERSION)-linux-arm64 ./cmd/haizhu-claude-vm
	GOOS=darwin  GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/haizhu-claude-vm-$(VERSION)-darwin-amd64 ./cmd/haizhu-claude-vm
	GOOS=darwin  GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/haizhu-claude-vm-$(VERSION)-darwin-arm64 ./cmd/haizhu-claude-vm
