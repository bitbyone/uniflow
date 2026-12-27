GOLANGCI_LINT ?= golangci-lint
PREFIX        ?= $(HOME)/.local
VERSION       ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
DEV           := .dev

.PHONY: help install check lint test test-integration test-browser web web-check build dev kroki-up kroki-down clean

help: ## list targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-18s %s\n", $$1, $$2}'

install: build ## install uniflow and uniworker into $(PREFIX)/bin
	install -d $(PREFIX)/bin
	install -m 0755 bin/uniflow bin/uniworker $(PREFIX)/bin/
	@echo "Installed into $(PREFIX)/bin. Next: uniflow start"

check: lint test web-check ## everything CI checks

lint: ## golangci-lint
	$(GOLANGCI_LINT) run ./...

test: ## fast tests: domain, adapters, end to end in one process
	go test ./...

test-integration: ## integration tests on real PostgreSQL (testcontainers, needs Docker)
	go test -tags integration ./...

test-browser: web ## the web UI in browsers, on a server in memory (once: cd web && pnpm exec playwright install chromium webkit)
	go test -tags browser -count 1 -run TestTheWebUI ./internal/e2e

web/node_modules: web/package.json web/pnpm-lock.yaml
	cd web && pnpm install --frozen-lockfile
	@touch $@

web: web/node_modules ## build the SPA into web/dist
	cd web && pnpm build
	@touch web/dist/.keep

web-check: web/node_modules ## type-check the SPA
	cd web && pnpm check

build: web ## build bin/uniflow and bin/uniworker
	go build -o bin/ -ldflags "-X main.version=$(VERSION)" ./cmd/...

dev: build ## control plane and a worker from this checkout, configured under .dev/ → http://localhost:8080
	@trap 'kill 0' INT TERM EXIT; \
	./bin/uniflow start --config $(DEV)/uniflow & \
	until curl -sf http://127.0.0.1:8080/api/health >/dev/null; do sleep 1; done; \
	[ -f $(DEV)/worker/worker.yaml ] || ./bin/uniworker register http://127.0.0.1:8080 --name local --config $(DEV)/worker; \
	./bin/uniworker start --config $(DEV)/worker & \
	wait

kroki-up: ## run Kroki locally (http://127.0.0.1:8000), to set in Settings
	docker compose -f deploy/compose.yaml up -d

kroki-down:
	docker compose -f deploy/compose.yaml down

clean:
	rm -rf bin web/dist web/.svelte-kit && mkdir -p web/dist && touch web/dist/.keep
