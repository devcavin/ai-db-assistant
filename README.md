# AI Database Assistant Backend

A Go REST API for an AI-assisted database workflow. Users register their PostgreSQL or MySQL databases as projects, control what each project is allowed to do, chat to get SQL suggestions, and run that SQL against the connected database within the project's permissions.

## Features

- **Authentication**: signup and login with bcrypt password hashing and JWT access tokens.
- **Projects**: create and manage PostgreSQL and MySQL database projects, scoped to their owner.
- **Permissions**: per-project DDL, write, read and delete switches.
- **SQL execution**: validate, dry-run and execute SQL against a connected database, and inspect its schema.
- **AI chat**: per-project chat history. SQL generation and schema storage are handled by a separate proxy service that is **not** part of this repository.
- **Dashboard**: project and user statistics, query history.

## Tech stack

Go (version in [`go.mod`](go.mod)), `net/http` with Gorilla Mux, GORM with PostgreSQL for the application's own data, `log/slog` for structured logging, Docker and Docker Compose.

## Quick start

You need Docker with Compose. Make is optional but convenient.

**Everything in Docker** (API and Postgres):

```bash
git clone https://github.com/devcavin/ai-db-assistant.git
cd ai-db-assistant
cp .env.example .env      # or: make env. Then replace every CHANGE_ME value
docker compose up --build
curl http://localhost:8080/health
```

**API on your machine, Postgres in Docker** (faster edit-and-run loop):

```bash
make env                  # then replace every CHANGE_ME value in .env
make dev                  # starts Postgres, waits until it is healthy, runs the API
```

The API refuses to start with missing or invalid configuration; the reason is printed in the terminal, or in `docker compose logs api` when running in Docker. Do not run both modes at once: they use the same port.

## Common commands

Run `make help` for the full list. The ones you will use most:

| Command | What it does |
|---|---|
| `make env` | Create `.env` from `.env.example` if it does not exist |
| `make dev` | Start Postgres in Docker, then run the API on your machine |
| `make db-up` / `make db-down` | Start or stop only Postgres (data is kept) |
| `make db-psql` | Open a `psql` shell in the Postgres container |
| `make docker-up` / `make docker-down` | Start or stop the full stack in Docker |
| `make test` | Run the tests |
| `make check` | Run the format check, `go vet` and the tests |

## Documentation

| Document | Contents |
|---|---|
| [docs/configuration.md](docs/configuration.md) | Environment variables, validation rules, startup errors and pitfalls |
| [docs/docker.md](docs/docker.md) | Docker Compose services, how the image is built, data and troubleshooting |
| [docs/development.md](docs/development.md) | Local setup, Make targets, tests, project structure, architecture and conventions |
| [docs/api-endpoints.md](docs/api-endpoints.md) | API endpoint reference |

## Project status

The project is under active development. The per-project permission checks are a guard rail, not a hardened security boundary: review `pkg/sqlparser` and the executors before connecting it to data you care about.

## Roadmap

Carried over from the upstream project and updated to match the current code.

- [ ] AI model integration for chat responses, through the external proxy service
- [x] Query execution engine for connected databases (PostgreSQL and MySQL executors)
- [ ] Real-time query monitoring
- [ ] Rate limiting
- [ ] API documentation with Swagger
- [ ] Comprehensive test coverage (currently only configuration loading is tested)
- [x] Docker support for the full application (Dockerfile and Compose)
- [ ] CI/CD improvements: image build and compose validation, format and lint checks

## License

MIT, as declared by the upstream project.