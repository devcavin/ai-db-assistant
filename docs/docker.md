# Docker

Files: `Dockerfile`, `docker-compose.yml`, `.dockerignore`, and the `docker-*` targets in the `Makefile`.

## Services

| Service | Image | Port | Notes |
|---|---|---|---|
| `api` | Built from `Dockerfile` | `8080:8080` | Reads `.env`; its `DATABASE_URL` is overridden by Compose. Starts only after Postgres is healthy. |
| `postgres` | `postgres:18-alpine` | `127.0.0.1:5432:5432` | Reachable from the host only. Data in the named volume `ai-db-assistant`. |

The AI proxy service that the chat and schema endpoints call is not part of this Compose file.

## Quick start

```bash
cp .env.example .env
# edit .env: set DB_PASSWORD, DATABASE_URL (same password) and JWT_SECRET
docker compose up --build        # or: make docker-build docker-up (detached)
curl http://localhost:8080/health
```

Other targets: `make docker-build`, `make docker-down`, `make docker-logs`, `make docker-ps`. Run `make help` for the full list.

To run the API on the host against only the database:

```bash
make db-up      # starts only Postgres and waits until it is healthy
make run
# or both in one step: make dev
```

Useful database targets: `make db-logs`, `make db-psql` (a `psql` shell inside the container), `make db-down` (stops Postgres, keeps the data).

## How the image is built

Two stages:
1. **Builder** (`golang:1.24-alpine`): downloads modules (cached on `go.mod`/`go.sum`), then builds `./cmd/api` as a static binary (`CGO_ENABLED=0`, `-trimpath`, `-ldflags="-s -w"`). `TARGETOS` and `TARGETARCH` are build arguments, defaulting to linux/amd64.
2. **Runtime** (`alpine:3.20`): CA certificates and timezone data, a non-root user `app`, the binary, and `EXPOSE 8080`.

There is no container-level health check on the API. The `/health` endpoint only confirms that the process is serving requests; it does not check the database.

## Data

The Postgres data lives in the `ai-db-assistant` volume, mounted at `/var/lib/postgresql`.

- `docker compose down` keeps the data.
- `docker compose down -v` deletes the volume and all data. `make db-reset` does the same after a confirmation prompt.
- Changing `DB_USER` or `DB_PASSWORD` in `.env` after the volume has been initialised does **not** change the credentials stored in the database. Either keep the old values, change them inside Postgres, or recreate the volume.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `required variable DB_PASSWORD is missing a value` when running Compose | `DB_USER` or `DB_PASSWORD` not set in `.env`. |
| `api` container keeps restarting | Configuration error. Run `docker compose logs api`; the log line starts with `invalid configuration`. |
| API logs a database connection or authentication error | Password mismatch with an existing volume, or special characters in the password (see [configuration.md](configuration.md#pitfalls)). |
| `exec format error` when the container starts | Image built for the wrong architecture, typically on an ARM machine with the legacy Docker builder. Build with BuildKit (`docker buildx build`) so `TARGETARCH` is set. |
| Chat or schema endpoints return 500 inside Docker | `PROXY_SERVER_URL` points at `localhost`, which is the container itself. |
| Port 5432 already in use | A local Postgres is running; stop it or change the published port. |