.DEFAULT_GOAL := help

BINARY  := bin/api
PKG     := ./cmd/api
GOFMT_DIRS := cmd internal pkg
COMPOSE ?= docker compose

.PHONY: help env run dev build test cover vet fmt fmt-check check deps tidy clean \
	db-up db-down db-logs db-psql db-reset \
	docker-build docker-up docker-down docker-logs docker-ps

##@ General

help: ## Show this help message
	@echo 'Usage: make <target>'
	@awk 'BEGIN {FS = ":.*## "} /^##@/ { printf "\n%s\n", substr($$0, 5) } /^[a-zA-Z0-9_-]+:.*## / { printf "  %-14s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

env: ## Create .env from .env.example if it does not exist yet
	@if [ -f .env ]; then echo ".env already exists, leaving it unchanged"; else cp .env.example .env && echo "Created .env - replace every CHANGE_ME value before starting anything"; fi

##@ Build and run

run: ## Run the API on the host (needs a reachable database, see db-up)
	go run $(PKG)

dev: db-up run ## Start Postgres in Docker, wait until healthy, then run the API on the host

build: ## Build the API binary into bin/
	go build -o $(BINARY) $(PKG)

clean: ## Remove build artifacts
	rm -rf bin/

##@ Quality

test: ## Run all tests
	go test -v ./...

cover: ## Run all tests with a coverage summary
	go test -cover ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format Go code with gofmt
	gofmt -w $(GOFMT_DIRS)

fmt-check: ## Fail if any Go file is not gofmt-formatted
	@out=$$(gofmt -l $(GOFMT_DIRS)); if [ -n "$$out" ]; then echo "Not gofmt-formatted:"; echo "$$out"; exit 1; fi

check: fmt-check vet test ## Run the format check, vet and tests

##@ Dependencies

deps: ## Download Go modules
	go mod download

tidy: ## Tidy go.mod and go.sum (can modify both files)
	go mod tidy

##@ Database (Postgres only, via Docker Compose)

db-up: ## Start only Postgres and wait until it is healthy
	$(COMPOSE) up -d --wait postgres

db-down: ## Stop Postgres (data is kept)
	$(COMPOSE) stop postgres

db-logs: ## Tail the Postgres logs
	$(COMPOSE) logs -f postgres

db-psql: ## Open a psql shell inside the Postgres container
	$(COMPOSE) exec postgres sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

db-reset: ## DELETE all Compose containers and volumes, including the database data
	@printf "This deletes the Postgres data volume. Continue? [y/N] " && read ans && [ "$${ans:-N}" = y ]
	$(COMPOSE) down -v

##@ Docker (full stack: API + Postgres)

docker-build: ## Build the Docker images
	$(COMPOSE) build

docker-up: ## Start the API and Postgres (detached)
	$(COMPOSE) up -d

docker-down: ## Stop and remove the containers (data volume is kept)
	$(COMPOSE) down

docker-logs: ## Tail the logs of all services
	$(COMPOSE) logs -f

docker-ps: ## Show container status
	$(COMPOSE) ps