VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build test install

build:
	go build -ldflags "-s -w -X main.version=$(VERSION)" -o bin/img-cli ./cmd/img-cli

test:
	go vet ./...
	go test ./...

install:
	go install -ldflags "-s -w -X main.version=$(VERSION)" ./cmd/img-cli
