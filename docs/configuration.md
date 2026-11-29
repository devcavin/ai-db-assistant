# Configuration

The server is configured entirely through environment variables. In development they are read from a `.env` file in the working directory if one exists (via `godotenv`); real environment variables take precedence over the file. The code is in `internal/config/config.go`.

Start from the template: `cp .env.example .env`, then replace every `CHANGE_ME` value.

## Variables

| Variable | Required | Default | Rules | Used by |
|---|---|---|---|---|
| `DATABASE_URL` | yes | none | Non-empty. Postgres connection URL for the application's own database (users, projects, chat history). | `database.NewPostgresDB` at startup |
| `JWT_SECRET` | yes | none | At least 32 characters; must not start with `CHANGE_ME`. | Token signing in `Login`; token validation in the auth middleware |
| `JWT_EXPIRY` | no | `24h` | Go duration such as `24h` or `90m`; must be greater than zero. | `Login` (token lifetime) |
| `PORT` | no | `8080` | none | HTTP listen address |
| `PROXY_SERVER_URL` | no | `http://localhost:8000` | none | Client for the AI proxy; used by the chat and project schema handlers |
| `ENVIRONMENT` | no | `development` | none | Loaded but not read anywhere in the code yet |
| `DB_USER`, `DB_PASSWORD` | Compose only | none | Required by `docker-compose.yml`, not by the Go code. | Postgres container credentials and the API container's `DATABASE_URL` |

Empty or whitespace-only values are treated as unset, so an optional variable set to an empty string falls back to its default and a required one is reported as missing.

## Startup behaviour

`config.Load()` checks everything and reports all problems at once. On failure the process logs one line and exits with status 1, for example:

```
invalid configuration: DATABASE_URL is required; JWT_SECRET is required
```

Only variable names appear in these messages, never values. When running under Docker Compose the container restarts repeatedly until the configuration is fixed; read the reason with `docker compose logs api`.

What is not checked at startup:
- `DATABASE_URL` is not validated beyond being non-empty; a malformed URL or unreachable host fails afterwards with a database connection error.
- `PROXY_SERVER_URL` is never validated. A wrong value only shows up as an error when a chat or schema endpoint is called.

## Which `DATABASE_URL` applies

| How you run the API | Where `DATABASE_URL` comes from | Host in the URL |
|---|---|---|
| `make run` / `go run ./cmd/api` on your machine | `.env` | `localhost` (with the Compose Postgres running, published on `127.0.0.1:5432`) |
| `docker compose up` | Built by Compose from `DB_USER` and `DB_PASSWORD`; **overrides** the value in `.env` | `postgres` (the Compose service name) |

## Pitfalls

1. **Special characters in the database password.** Compose inserts `DB_PASSWORD` into the URL as is. Characters such as `@`, `/`, `:`, `#` or `%` break the URL, and the failure appears only in the API container. Use a URL-safe password (letters, digits, `-`, `_`, `.`), or percent-encode it in every place it appears in a URL, including `DATABASE_URL` in `.env`.
2. **Editing `DATABASE_URL` in `.env` has no effect under Compose.** The `environment:` entry in `docker-compose.yml` wins over `env_file`. To point the containerised API at a different database, change the `DATABASE_URL` entry in `docker-compose.yml`.
3. **`localhost` inside a container is the container itself.** `PROXY_SERVER_URL=http://localhost:8000` is correct for running on the host but wrong for the API container. Until the proxy is part of Compose, use an address the container can reach (for example `host.docker.internal` where available, or the proxy's own address).
4. **Do not reuse the placeholder or any value from a public file.** The `CHANGE_ME` check only catches the template text. Generate a fresh secret, for example `openssl rand -base64 64`, and keep `.env` out of version control (it is in `.gitignore`).