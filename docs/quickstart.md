# Quickstart

## Prerequisites

**Option A:** Docker with Docker Compose

**Option B:** Go 1.25+ installed locally

Optional: [golangci-lint](https://golangci-lint.run/welcome/install/) for linting.

## Run with Docker

```bash
docker compose up --build
```

App starts at [http://localhost:8080](http://localhost:8080).

Stop with:

```bash
docker compose down
```

## Run with Go

```bash
go run ./cmd/h24-web-crawler
```

App starts at [http://localhost:8080](http://localhost:8080).

## Build

```bash
make build
```

Produces the `./h24-web-crawler` binary.

## Run all checks (CI pipeline)

```bash
make ci
```

Runs: `fmt-check` → `vet` → `lint` → `test` → `build`.

## Make Targets

| Command | Description |
|---------|-------------|
| `make build` | Compile binary |
| `make test` | Run tests with race detection + coverage |
| `make lint` | Run golangci-lint |
| `make vet` | Run go vet |
| `make run` | Start the server |
| `make fmt` | Format all Go files |
| `make docker-build` | Build Docker image |
| `make docker-up` | Build and start via Docker Compose |
| `make docker-down` | Stop Docker Compose services |
| `make clean` | Remove build artifacts |
| `make fmt-check` | Verify all files are formatted |
| `make ci` | Run full CI pipeline locally |
| `make install-hooks` | Install git pre-commit hook |

## Git Hooks

Install the pre-commit hook to catch formatting and lint issues before committing:

```bash
make install-hooks
```

The hook runs static analysis only (no tests) and gracefully skips checks if tools are missing.

## Configuration

Environment variables can be set directly or via an optional `.env` file in the project root:

```bash
cp .env.example .env   # copy the template
# edit .env as needed
```

If no `.env` file exists, the application falls back to system environment variables and defaults.

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP server port |
| `CRAWL_TIMEOUT` | `30` | Maximum seconds for a full crawl (fetch + analysis). Returns 504 when exceeded. |
| `FETCH_TIMEOUT` | `10` | HTTP client timeout for page fetching (seconds) |
| `LINK_CHECK_TIMEOUT` | `5` | HTTP client timeout per link accessibility check (seconds) |
| `MAX_RESPONSE_BODY_MB` | `10` | Maximum response body size in megabytes |
| `HTTP_CLIENT_TIMEOUT` | — | Legacy alias for `CRAWL_TIMEOUT` (deprecated) |
