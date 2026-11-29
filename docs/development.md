# Development

How to run, test and change the code. For environment variables see [configuration.md](configuration.md); for containers see [docker.md](docker.md).

## Prerequisites

- Go 1.24.7 or newer (see `go.mod`)
- A PostgreSQL database for the application's own data. The Compose file provides one (`postgres:18-alpine`).
- Docker with Compose (optional, for the bundled Postgres or the full stack)
- Make (optional)

## Run on your machine

```bash
make env          # creates .env from .env.example if missing; then replace every CHANGE_ME value
make dev          # starts Postgres in Docker, waits until it is healthy, then runs the API
```

`make dev` is shorthand for `make db-up` followed by `make run`. You can run the two steps separately, for example to restart only the API.

`DATABASE_URL` in `.env` uses `localhost` for this mode. Keep the user and password in it identical to `DB_USER` and `DB_PASSWORD`. Do not start the `api` container at the same time; both use port 8080.

## Make targets

Run `make help` for the same list. Docker targets use `docker compose`; override it with `make COMPOSE=docker-compose <target>` if you need the old standalone command.

| Target | What it does |
|---|---|
| `make env` | Creates `.env` from `.env.example` if it does not exist (never overwrites) |
| `make run` | Runs the API on the host (`go run ./cmd/api`) |
| `make dev` | `db-up`, then `run` |
| `make build` | Builds `bin/api` (the `bin/` directory is git-ignored) |
| `make clean` | Removes `bin/` |
| `make test` | `go test -v ./...` |
| `make cover` | `go test -cover ./...` |
| `make vet` | `go vet ./...` |
| `make fmt` | `gofmt -w` on `cmd`, `internal` and `pkg` |
| `make fmt-check` | Fails and lists files that are not gofmt-formatted |
| `make check` | `fmt-check`, `vet` and `test` |
| `make deps` | `go mod download` |
| `make tidy` | `go mod tidy` (can modify `go.mod` and `go.sum`) |
| `make db-up` | Starts only Postgres and waits until it is healthy |
| `make db-down` | Stops Postgres; the data is kept |
| `make db-logs` | Tails the Postgres logs |
| `make db-psql` | Opens `psql` inside the Postgres container |
| `make db-reset` | After a confirmation prompt, runs `docker compose down -v`: removes all Compose containers **and the database volume** |
| `make docker-build`, `docker-up`, `docker-down`, `docker-logs`, `docker-ps` | Build, start (detached), stop and remove, tail logs and list status for the full stack |

## Testing

`make test` runs every package, and `make check` runs the format check, vet and tests. At present only `internal/config` has tests (`config_test.go`). Follow its style for new tests: standard library `testing` only, table-driven cases, and `t.Setenv` for environment input.

## Project structure

```
cmd/api/main.go              Entry point: load .env, logger, config, database, router, HTTP server, graceful shutdown
internal/
  config/                    Environment configuration and validation
  database/                  GORM connection to the application database and AutoMigrate
  handlers/                  auth, project (incl. schema proxying), chat, dashboard, database (execute/validate/schema)
  middleware/                CORS, request logging, JWT authentication
  models/                    GORM models: User, Project, Permission, Query, Message
  router/                    Route definitions
pkg/
  dbexecutor/                Executor interface with PostgreSQL and MySQL implementations, and a factory
  sqlparser/                 Classifies SQL statements to decide which permission they need
  proxyclient/               HTTP client for the external AI proxy service
  jwt/, password/            Token and password helpers
  logger/, response/         Structured logging and the JSON response envelope
  querygen/, chathelpers/    Legacy keyword-based SQL generator; not imported anywhere
Dockerfile, docker-compose.yml, .dockerignore, Makefile, .env.example
.github/workflows/           CI workflow
docs/                        This documentation
```

The data model is defined by the structs in `internal/models/models.go`, which is the source of truth for tables and relationships.

## How it fits together

Two databases are involved:

1. **The application database** (`DATABASE_URL`): users, projects, permissions, query logs and chat messages, accessed through GORM.
2. **A project's target database**: the one the user registers. Executors in `pkg/dbexecutor` connect to it per request.

Startup in `main.go`: load `.env` if present, initialise the logger, load and validate configuration, connect and migrate the application database, build the router, and serve with graceful shutdown on SIGINT or SIGTERM.

Request flow: public routes are `/health` and `/api/auth/*`. All other `/api` routes pass through the JWT middleware, which puts the user ID in the request context. Handlers then load the project with both the project ID and the user ID, so a user can only reach their own projects.

Chat does not execute SQL. It stores the message, asks the external proxy to generate SQL, and stores the reply. SQL runs only when the client calls the execute endpoint, which checks the statement's required permission against the project's permissions first, runs it through the matching executor, and logs the outcome.

## Conventions to follow

- Handlers are structs holding their dependencies (`db`, `cfg`, and a proxy client where needed), built by `NewXHandler` constructors, and registered with `Methods("X", "OPTIONS")`.
- Responses go through `pkg/response` (`Success`, `JSON`, `Error`).
- Authorisation is enforced in queries with `id = ? AND user_id = ?`; a project that is not yours is reported as not found.
- Log through `pkg/logger`.
- Executors return a result with `Success: false` for SQL errors and a real `error` only for connection problems.
- New configuration goes through `internal/config`, with a line in `.env.example` and in [configuration.md](configuration.md).

## Continuous integration

`.github/workflows/deploy.yml` runs `go vet`, `go build` and `go test` on pushes and pull requests to `main`. `make check` runs the same vet and tests locally, plus the format check that CI does not run yet (CI also builds). A second job deploys over SSH to a remote server and runs only on pushes to `main`; it needs repository secrets and is specific to the upstream project's infrastructure.

## Code formatting

All Go code is formatted with `gofmt`. `make fmt-check` lists files that are not formatted and fails if there are any (it is part of `make check`); `make fmt` formats `cmd`, `internal` and `pkg`. Run `make fmt` before committing.