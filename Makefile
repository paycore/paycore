# paycore — monorepo tasks.
#
# Bazel is the build orchestrator; these targets are the short names for the
# commands you run most. `make help` lists everything.

SHELL := /bin/bash
.DEFAULT_GOAL := help

BAZEL ?= bazel
BACKEND := apps/backend-go
# Disposable database for the integration tests; they truncate it.
TEST_DB ?= paycore_test
GO ?= go

# Load .env for the go-run targets so they see the same configuration the
# containers do.
#
# Sourced by the shell rather than pulled in with make's `include`: make keeps
# everything up to a `#` as part of the value, including the whitespace before
# it, so `APP_ENV=development   # a note` would set APP_ENV to
# "development   ". The shell strips the comment properly and also honours
# quoting.
DOTENV := set -a; if [ -f .env ]; then . ./.env; fi; set +a;

.PHONY: help
help: ## List the available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'

# ---------------------------------------------------------------------------
# Setup
# ---------------------------------------------------------------------------
.PHONY: setup
setup: ## Create .env and start the local datastores
	@test -f .env || (cp .env.example .env && echo "created .env from .env.example")
	docker compose up -d
	@echo "waiting for postgres..."
	@until docker compose exec -T postgres pg_isready -U paycore -d paycore >/dev/null 2>&1; do sleep 1; done
	$(MAKE) migrate
	@echo ""
	@echo "ready. in three terminals:"
	@echo "  make run-stub     the local payment provider"
	@echo "  make run-api      http://localhost:8080"
	@echo "  make run-worker   renewals, retries, reconciliation"

.PHONY: up
up: ## Start the local datastores
	docker compose up -d

.PHONY: down
down: ## Stop the local datastores (keeps volumes)
	docker compose down

.PHONY: reset
reset: ## Stop the stack and delete its data
	docker compose down -v

# ---------------------------------------------------------------------------
# Build and test — Bazel is the source of truth
# ---------------------------------------------------------------------------
.PHONY: build
build: ## Build everything with Bazel
	$(BAZEL) build //...

.PHONY: test
test: ## Run the unit tests with Bazel
	$(BAZEL) test //...

.PHONY: go-build
go-build: ## Build the Go module with the go tool
	cd $(BACKEND) && $(GO) build ./...

.PHONY: go-test
go-test: ## Run the Go unit tests with the go tool
	cd $(BACKEND) && $(GO) test ./...

.PHONY: test-integration
test-integration: up test-db ## Run the integration tests against the local stack
	$(DOTENV) cd $(BACKEND) && $(GO) test -tags integration -count=1 ./tests/...

.PHONY: test-db
test-db: ## Create the disposable database the integration tests truncate
	@docker compose exec -T postgres psql -U paycore -d paycore -tAc \
		"SELECT 1 FROM pg_database WHERE datname='$(TEST_DB)'" | grep -q 1 || \
		docker compose exec -T postgres createdb -U paycore $(TEST_DB)

.PHONY: cover
cover: ## Report Go test coverage
	cd $(BACKEND) && $(GO) test -coverprofile=coverage.out ./... && \
		$(GO) tool cover -func=coverage.out | tail -1

# ---------------------------------------------------------------------------
# Run
# ---------------------------------------------------------------------------
.PHONY: run-api
run-api: ## Run the API on the host
	$(DOTENV) cd $(BACKEND) && $(GO) run ./cmd/api

.PHONY: run-worker
run-worker: ## Run the background worker on the host
	$(DOTENV) cd $(BACKEND) && $(GO) run ./cmd/worker

.PHONY: run-stub
run-stub: ## Run the local Lipila stub so payments complete without credentials
	$(DOTENV) cd $(BACKEND) && $(GO) run ./cmd/lipila-stub

.PHONY: migrate
migrate: ## Apply pending database migrations
	$(DOTENV) cd $(BACKEND) && $(GO) run ./cmd/migrate up

.PHONY: migrate-down
migrate-down: ## Reverse the most recent migration
	$(DOTENV) cd $(BACKEND) && $(GO) run ./cmd/migrate down

.PHONY: migrate-status
migrate-status: ## Show which migrations have been applied
	$(DOTENV) cd $(BACKEND) && $(GO) run ./cmd/migrate status

# ---------------------------------------------------------------------------
# Code generation and hygiene
# ---------------------------------------------------------------------------
.PHONY: gazelle
gazelle: ## Regenerate Bazel BUILD files from the Go sources
	$(BAZEL) run //:gazelle

.PHONY: deps
deps: ## Sync Go module changes into Bazel
	cd $(BACKEND) && $(GO) mod tidy
	cd $(shell pwd) && $(GO) work sync
	$(BAZEL) mod tidy
	$(MAKE) gazelle

.PHONY: proto
proto: ## Build the protobuf contracts
	$(BAZEL) build //shared/proto/...

.PHONY: fmt
fmt: ## Format Go and Bazel sources
	cd $(BACKEND) && gofmt -w .
	$(BAZEL) run //:buildifier

.PHONY: lint
lint: ## Check formatting and run go vet
	@test -z "$$(cd $(BACKEND) && gofmt -l .)" || \
		(echo "gofmt found unformatted files:"; cd $(BACKEND) && gofmt -l .; exit 1)
	cd $(BACKEND) && $(GO) vet ./...
	$(BAZEL) run //:buildifier.check

.PHONY: clean
clean: ## Remove build outputs
	$(BAZEL) clean
	rm -f $(BACKEND)/coverage.out
