BIN_DIR := bin
BIN_NAME := url2doc$(shell go env GOEXE)
BIN_PATH := $(BIN_DIR)/$(BIN_NAME)

# On Windows, cmd.exe uses 2>nul; on Unix/Git Bash, use 2>/dev/null.
# echo without quotes avoids cmd.exe adding literal "..." to VERSION.
ifeq ($(OS),Windows_NT)
VERSION ?= $(shell git describe --tags --exact-match 2>nul || git describe --tags --always --dirty 2>nul || echo dev)
else
VERSION ?= $(shell git describe --tags --exact-match 2>/dev/null || git describe --tags --always --dirty 2>/dev/null || echo dev)
endif

LDFLAGS := -X git.lemtech.ru/rusernam/url2doc/internal/version.Version=$(VERSION)

setup:
	powershell -ExecutionPolicy Bypass -File scripts/bootstrap_render.ps1

run-render:
	powershell -ExecutionPolicy Bypass -File scripts/run_render.ps1

fmt:
	go fmt ./...

test:
	go test ./...

vet:
	go vet ./...

build:
	go build -ldflags="$(LDFLAGS)" -o $(BIN_PATH) ./cmd/url2doc

smoke:
	go run ./cmd/url2doc --start https://example.com/docs

smoke-render-camoufox:
	powershell -ExecutionPolicy Bypass -File scripts/smoke_render_camoufox.ps1
