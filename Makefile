WAILS ?= $(shell command -v wails || echo $(shell go env GOBIN)/wails)

.PHONY: dev build test fmt

dev:  ## run the desktop app in dev mode (hot reload)
	$(WAILS) dev

build:
	$(WAILS) build

test:
	go test ./...

fmt:
	gofmt -w .
