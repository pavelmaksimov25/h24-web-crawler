# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

h24-web-crawler — a Go + HTMX web application that analyzes webpages by URL. Users submit a URL via a form, and the app returns:

- HTML version of the document
- Page title
- Heading counts by level (h1-h6)
- Internal vs external link counts, plus inaccessible link detection
- Whether the page contains a login form

Error handling: show user-friendly error with HTTP status code if the URL is unreachable.

## Tech Stack

- **Backend:** Go 1.25+ (minimum version, enforced in go.mod)
- **Frontend:** HTMX — no JS frameworks, no npm, no bundlers
- **Local environment:** Docker via docker-compose
- Any developer must be able to start locally with `docker-compose up` or with installed Go (`go run ./cmd/h24-web-crawler`)

## Build & Run

```bash
go build ./...                                     # build all
go run ./cmd/h24-web-crawler                       # run locally
go test ./...                                      # all tests
go test ./path/to/package -run TestName            # single test
go test -race -coverprofile=coverage.out ./...     # tests with race detection + coverage
go vet ./...                                       # static analysis
golangci-lint run ./...                            # linting
docker-compose up --build                          # run via Docker
```

### Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `CRAWL_TIMEOUT` | `30` | Maximum seconds for a full crawl (fetch + analysis) |
| `FETCH_TIMEOUT` | `10` | HTTP client timeout for page fetching (seconds) |
| `LINK_CHECK_TIMEOUT` | `5` | HTTP client timeout per link check (seconds) |
| `MAX_RESPONSE_BODY_MB` | `10` | Maximum response body size in megabytes |
| `HTTP_CLIENT_TIMEOUT` | — | Legacy alias for `CRAWL_TIMEOUT` (deprecated) |

## Development Approach

### TDD — Mandatory, No Exceptions

Every feature and bugfix follows Red-Green-Refactor:

1. **Red:** Write a failing test that defines the expected behavior
2. **Green:** Write the minimum code to make it pass
3. **Refactor:** Clean up while keeping tests green

Do NOT write implementation code without a failing test already in place. If you are about to write a function, write the test for it first.

### Small, Testable Changes

Each change must be:
- Focused on a single concern
- Accompanied by tests that prove it works
- Independently verifiable via `go test`

### Clean Code — Go Idioms

- Follow Effective Go and Go Code Review Comments conventions
- `gofmt` is the law — all Go files are auto-formatted on save (enforced by hook)
- Prefer returning errors over panicking
- Functions do one thing; name them for what they do
- No dead code, no commented-out code, no TODOs without a reason
- Use table-driven tests
- Prefer stdlib over third-party packages unless the benefit is clear

### Naming Standards

- Minimum name length: 3 characters (no single-letter variables outside loop indices)
- Names must be self-descriptive: methods say what they do, structs say what they are
- Avoid generic names like `data`, `info`, `result`, `item` — be specific about the domain
- Interface names describe the capability (e.g., `Fetcher`, `Analyzer`, `Crawler`)
- Constructor names follow `New<StructName>` convention

### Composition Over Monoliths

- Prefer composition when a struct handles multiple distinct concerns
- Use the Composite pattern: define a shared interface, implement it per concern, compose via a runner
- Each implementation should be independently testable with its own test file
- Facades (like `CompositeAnalyzer`) orchestrate and merge results from individual implementations
- Dependencies flow inward: composites depend on the interface, not on concrete types

### Documentation — Kept in Sync

After every code change, update internal documentation if the change affects:
- Public API or exported behavior
- Project structure or new packages
- Build, run, or deployment instructions
- Configuration or environment variables

Style: short, pragmatic, structural. Write for a developer who needs to get productive fast.

## Project Structure — Layered Architecture

```
cmd/h24-web-crawler/       # entrypoint: wires dependencies, starts server
internal/
  domain/                  # core types and interfaces, zero external dependencies
  application/             # use case orchestration (WebPageCrawler, CompositeAnalyzer)
  infrastructure/
    http/                  # HTTP handlers, routes, middleware, template rendering
    fetcher/               # implements domain.Fetcher (HTTP client)
    link_checker/          # implements domain.LinkChecker (concurrent HTTP checker)
    analyzer/              # implements domain.Analyzer (individual HTML analyzers)
    config/                # configuration loading from environment variables
    safedialer/            # SSRF protection — blocks private/reserved IPs at transport level
    httpheaders/           # browser-like request headers for HTTP clients
templates/                 # HTMX HTML templates (embedded via //go:embed)
```

**Dependency rule:** domain has no imports from other internal packages. Application depends only on domain. Infrastructure implements domain interfaces and may depend on application.

## CI — GitHub Actions

The repository must have a working `.github/workflows/ci.yml` that runs on every push and PR:

1. `go vet ./...`
2. `golangci-lint run ./...`
3. `go test -race -coverprofile=coverage.out ./...`
4. `go build ./...`

CI must pass before any merge.

## Submission Deliverables

The repo must include:
- Build/deploy instructions and a document listing assumptions and decisions
- Suggestions for possible improvements
