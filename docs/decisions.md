# Decisions & Assumptions

Key architectural choices and the reasoning behind them.

---

### Layered Architecture (domain / application / infrastructure)

Each layer has a single responsibility: domain defines business rules and interfaces, application orchestrates workflows, infrastructure handles HTTP, crawling, and parsing. **Why:** Enables isolated testing, makes components replaceable (e.g., swap the fetcher without touching business logic), and keeps the codebase navigable as features grow.

### Go Standard Library First

Use `net/http` and `html/template` directly — no web frameworks. **Why:** Fewer dependencies, long-term stability under Go's compatibility promise, and zero framework-specific knowledge required to contribute. The only external dependencies are `golang.org/x/net/html` (HTML parsing — no stdlib alternative) and `godotenv` (developer convenience for `.env` files).

### HTMX for the Frontend

Server-rendered HTML with HTMX partial swaps instead of a JavaScript framework. **Why:** No build tooling (npm, bundlers), all logic stays in Go, and the UI requirements (form + result display) don't justify a client-side framework. Templates are embedded in the binary via `go:embed` for single-artifact deployment.

### Interface-Driven Design with Context Propagation

Domain interfaces (`PageFetcher`, `PageAnalyzer`, `LinkAnalyzer`, `LinkChecker`) accept `context.Context` and are implemented in infrastructure. The analysis pipeline runs in a goroutine with select-based cancellation. **Why:** Enables testing with stubs, allows swapping implementations, and ensures abandoned requests stop consuming server resources immediately. New capabilities (like link analysis) are added as new interfaces rather than expanding existing ones.

### Bounded Concurrent Link Checking

Links are checked for accessibility using a worker pool (10 concurrent workers) with HEAD-first, GET-fallback strategy and a 5-second timeout per link. **Why:** A page can have 50+ links — sequential checking would take minutes. Bounded concurrency keeps analysis fast while being respectful to target servers. HEAD requests minimize bandwidth; GET fallback handles servers that reject HEAD.

### Validate First, Fail Fast

URLs are validated strictly (non-empty, absolute, HTTP/HTTPS only) before any network call. **Why:** Prevents wasted fetch attempts, blocks SSRF-style probing of internal services via `file://` or `ftp://`, and gives users immediate, clear error messages.

### Domain Error Wrapping + HTTP Status Mapping

Infrastructure errors are wrapped with domain sentinels (`ErrFetchFailed`, `ErrParseFailed`). Handlers map these to specific HTTP status codes: invalid URL → 422, fetch failure → 502, parse failure → 422. **Why:** Keeps error handling predictable across layers, gives users plain-language messages, and lets monitoring distinguish app bugs from expected target-site failures.

### Custom User-Agent

Requests use `h24-web-crawler/1.0` instead of Go's default. **Why:** Many sites (e.g., Wikipedia) reject the default Go UA with 403. Honest identification avoids blocks without masquerading as a browser.

### Two-Layer Quality Gate

Pre-commit hook runs fast static analysis (format check, vet, lint — no tests). CI runs the full suite (format, vet, lint, tests with race detection, build) on every push/PR to `main`. **Why:** Fast local feedback without blocking commits, while CI is the real gate that can't be skipped. Hook degrades gracefully if tools are missing.

### Docker + Bare Go — Both Supported

Docker Compose for reproducible environments; `go run` for fast iteration. **Why:** Docker eliminates "works on my machine" problems and matches CI. Bare Go is faster for local development. Supporting both keeps the barrier to entry low.

### 10-Second Default Fetch Timeout

Hardcoded for now. **Why:** Protects against slow/unresponsive targets tying up resources. 10s covers the vast majority of real-world pages. Making this configurable is a planned improvement.
