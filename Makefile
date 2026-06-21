# Deployments service — common tasks.
# Run `make` or `make help` to see what's available.

.DEFAULT_GOAL := help
.PHONY: help run dev build test token sqlc migrate-new migrate-lint migrate-status \
        smoke docker-build docker-up docker-down tidy clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

run: ## Run the server (applies migrations + seeds on first boot)
	go run ./cmd/server

dev: ## Run with live reload (requires air: https://github.com/air-verse/air)
	air

build: ## Build the server binary into ./bin
	go build -o bin/server ./cmd/server

test: ## Run the test suite
	go test ./...

token: ## Print a dev JWT for calling the API (uses JWT_SECRET from .env)
	@go run ./cmd/token

sqlc: ## Regenerate the database access code from schema + queries
	sqlc generate

migrate-new: ## Generate a migration from schema changes: make migrate-new name=add_foo
	@test -n "$(name)" || (echo "usage: make migrate-new name=<migration_name>" && exit 1)
	atlas migrate diff $(name) --env local

migrate-lint: ## Lint the latest migration for risky changes
	atlas migrate lint --env local --latest 1

migrate-status: ## Show migration status against the configured database
	atlas migrate status --env local

smoke: ## Build, boot, hit every endpoint, tear down
	bash scripts/smoke.sh

docker-build: ## Build the Docker image
	docker build -t deployments:local .

docker-up: ## Run the service in Docker (reads .env)
	docker compose up --build

docker-down: ## Stop the Docker service
	docker compose down

tidy: ## Tidy go.mod / go.sum
	go mod tidy

clean: ## Remove build artifacts and the local database
	rm -rf bin tmp data/deployments.db data/deployments.db-shm data/deployments.db-wal
