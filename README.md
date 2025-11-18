# user-service

Simple user service (Go + Fiber) for Real Estate project.

**This README explains how to run the service locally using `air`, with Docker, and how to test the endpoints.**

**Prerequisites**
- Go 1.24+ installed
- `air` (optional, for development live-reload): install with `go install github.com/cosmtrek/air@latest`
- Docker & Docker Compose (for DB or container runs)

**Files**
- `main.go` : application entry point
- `.air.toml` : `air` configuration (dev watch)
- `.env` : environment file (example values in repo)
- `docker-compose.yml` : local Postgres DB service
- `Dockerfile` : build container for `user-service`

**Environment**
Create `.env` at the project root (there's an example in the repo). Important vars:

- `PORT` – port the app listens on (default `3000` if empty). Current `.env` uses `7202`.
- Postgres vars used by docker-compose and the service: `DB_HOST`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_PORT`, `DB_SSLMODE`.

Example `.env` (already present in repo):

```
PORT=7202
CORS_ORIGIN=http://localhost:3000
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=real_estate_users
DB_PORT=5432
DB_SSLMODE=disable
```

**Run with air (development, live reload)**
1. Install `air` if not present:

```bash
go install github.com/cosmtrek/air@latest
# Ensure $GOPATH/bin is on PATH, e.g. export PATH="$PATH:$(go env GOPATH)/bin"
```

2. Start the app (reads `.air.toml`):

```bash
air
# or simply: air
```

The app will start on the `PORT` defined in `.env` (or `:3000` default). Example: `http://localhost:7202`.

**Run DB with docker-compose**
Start the Postgres DB used for local dev:

```bash
docker-compose up -d
```
