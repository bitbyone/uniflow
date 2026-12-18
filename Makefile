GOLANGCI_LINT ?= golangci-lint
COMPOSE       := docker compose -f deploy/compose.yaml
VERSION       ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# Local development: PostgreSQL and Kroki from deploy/compose.yaml.
DEV_ENV := UNIFLOW_DATABASE_URL=postgres://uniflow:uniflow@127.0.0.1:5432/uniflow?sslmode=disable \
	UNIFLOW_KROKI_URL=http://127.0.0.1:8000 \
	UNIFLOW_WORKER_TOKEN=dev UNIFLOW_SEED_DEMO=true

.PHONY: help check lint test test-integration web web-check build deps-up deps-down dev dev-memory server worker clean

help: ## list targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-18s %s\n", $$1, $$2}'

check: lint test web-check ## everything CI checks

lint: ## golangci-lint
	$(GOLANGCI_LINT) run ./...

test: ## fast tests: domain, adapters, end to end in one process
	go test ./...

test-integration: ## integration tests on real PostgreSQL (testcontainers, needs Docker)
	go test -tags integration ./...

web/node_modules: web/package.json web/pnpm-lock.yaml
	cd web && pnpm install --frozen-lockfile
	@touch $@

web: web/node_modules ## build the SPA into web/dist
	rm -rf web/dist/assets web/dist/index.html
	cd web && pnpm build

web-check: web/node_modules ## type-check the SPA
	cd web && pnpm check

build: web ## build bin/uniflow-server and bin/uniflow-worker
	go build -o bin/ -ldflags "-X main.version=$(VERSION)" ./cmd/...

deps-up: ## start PostgreSQL and Kroki
	$(COMPOSE) up -d --wait

deps-down: ## stop them
	$(COMPOSE) down

dev: build deps-up ## the whole system locally: server, demo worker, Postgres, Kroki → http://localhost:8080
	@trap 'kill 0' INT TERM EXIT; \
	$(DEV_ENV) ./bin/uniflow-server & \
	sleep 1; UNIFLOW_WORKER_TOKEN=dev UNIFLOW_WORKER_ID=local-demo ./bin/uniflow-worker & \
	wait

dev-memory: build ## the same without Docker: in-memory store, diagrams as source
	@trap 'kill 0' INT TERM EXIT; \
	UNIFLOW_WORKER_TOKEN=dev UNIFLOW_SEED_DEMO=true ./bin/uniflow-server & \
	sleep 1; UNIFLOW_WORKER_TOKEN=dev UNIFLOW_WORKER_ID=local-demo ./bin/uniflow-worker & \
	wait

server: build ## only the server, against deps-up
	$(DEV_ENV) ./bin/uniflow-server

worker: build ## only a demo worker
	UNIFLOW_WORKER_TOKEN=dev ./bin/uniflow-worker

clean:
	rm -rf bin web/dist/assets web/dist/index.html
