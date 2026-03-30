.PHONY: all build build-console build-probe build-go lint lint-go lint-js test test-go test-js clean dev install-tools help

all: lint test build

# ── Build ──────────────────────────────────────────────

build: build-console build-probe build-go ## Build everything

build-console: ## Build Console
	pnpm --filter console build

build-probe: ## Build Probe
	pnpm --filter reef-probe build

build-go: ## Build Go binary (embeds Console + Probe dist)
	CGO_ENABLED=0 go build -o bin/reef ./cmd/reef

# ── Lint ───────────────────────────────────────────────

lint: lint-go lint-js ## Lint all

lint-go: ## Lint Go
	golangci-lint run ./...

lint-js: ## Lint JS/TS packages
	pnpm turbo lint

# ── Test ───────────────────────────────────────────────

test: test-go test-js ## Test all

test-go: ## Test Go
	go test ./... -v -race -count=1

test-js: ## Test JS/TS packages
	pnpm turbo test

# ── Dev ────────────────────────────────────────────────

MOCK_DIR ?= /tmp/reef-mock-openclaw

dev: ## Run mock OC + Reef server (hot reload) + Console dev (HMR)
	@mkdir -p $(MOCK_DIR)
	@printf 'server:\n  port: 9520\nmodules:\n  observer:\n    openclaw:\n      stateDir: "$(MOCK_DIR)"\n    scan:\n      intervalSeconds: 5\n' > /tmp/reef-dev.yaml
	@npx concurrently -k -n mock,reef,console -c yellow,green,blue \
		"go run ./cmd/reef mock --dir $(MOCK_DIR) --sessions 5 --interval 3s" \
		"sleep 2 && air" \
		"sleep 3 && cd console && pnpm dev"

# ── Util ───────────────────────────────────────────────

clean: ## Clean build artifacts
	rm -rf bin/ console/dist/ probe/dist/ .turbo/

install-tools: ## Install dev tools
	./scripts/install-tools.sh

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'
