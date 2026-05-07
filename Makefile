.PHONY: help build test lint web web-build web-install fmt clean ci

GO              ?= go
GOFLAGS         ?=
BIN             ?= cairn
WEB_DIR         ?= web
DIST_DIR        ?= build/dist

help: ## Show this help
	@awk 'BEGIN {FS=":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[1m%-12s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

fmt: ## gofmt + templ generate
	$(GO) fmt ./...
	$(GO) run github.com/a-h/templ/cmd/templ@v0.2.778 generate

lint: ## Run golangci-lint
	$(GO) run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.62.0 run ./...

web-install: ## Install web dependencies
	cd $(WEB_DIR) && npm ci

web-build: web-install ## Build web assets into build/dist
	cd $(WEB_DIR) && npm run build

build: web-build ## Build the cairn binary
	$(GO) build $(GOFLAGS) -o $(BIN) ./cmd/cairn

test: ## Run unit and integration tests
	$(GO) test -race ./...

ci: lint test ## Run everything CI runs

clean:
	rm -rf $(BIN) $(DIST_DIR) coverage.txt
