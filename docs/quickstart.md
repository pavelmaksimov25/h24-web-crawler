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

Runs: `fmt` → `vet` → `lint` → `test` → `build`.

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
| `make ci` | Run full CI pipeline locally |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP server port |
