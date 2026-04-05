# Decisions & Assumptions

Key architectural choices and the reasoning behind them, grouped by concern.

---

## Architecture & Design

### Layered Architecture (domain / application / infrastructure)

Each layer has a single responsibility: domain defines business rules and interfaces, application orchestrates workflows, infrastructure handles HTTP, crawling, and parsing. **Why:** Enables isolated testing, makes components replaceable (e.g., swap the fetcher without touching business logic), and keeps the codebase navigable as features grow.

### Interface-Driven Design with Context Propagation

Domain interfaces (`Fetcher`, `Analyzer`, `Crawler`, `NodeAnalyzer`, `LinkChecker`) accept `context.Context` and are implemented in infrastructure. The analysis pipeline runs in a goroutine with select-based cancellation. **Why:** Enables testing with stubs, allows swapping implementations, and ensures abandoned requests stop consuming server resources immediately. New capabilities (like link analysis) are added as new `Analyzer` implementations composed via `CompositeAnalyzer`, keeping the interface set stable.

### Struct Fields for Heading Counts

Heading counts use six individual int fields (`HeadingH1` through `HeadingH6`) rather than a `map[string]int`. **Why:** Preserves `PageInfo` comparability with `==` (maps break this in Go), keeps the merge logic uniform with the existing non-zero overlay pattern, and allows direct field access in templates without `index` or `range` helpers.

### Composable Field-Level Merge Strategy

Analyzer results are merged using composable `MergeFunc` functions rather than a single monolithic merge. Each field group has explicit semantics (overwrite, sum, boolean OR), assembled via `ChainMerge`. **Why:** A blanket "non-zero overlay" merge hides intent — it cannot distinguish "overwrite the count" from "add to the count." Field-level functions make the merge contract explicit per concern, are independently testable, and extend naturally when `PageInfo` grows. `ChainMerge` composes them into a single `MergeFunc` that plugs into `CompositeAnalyzer`. Custom strategies can be assembled by composing different field-level functions.

---

## Technology Choices

### Go Standard Library First

Use `net/http` and `html/template` directly — no web frameworks. **Why:** Fewer dependencies, long-term stability under Go's compatibility promise, and zero framework-specific knowledge required to contribute. The only external dependencies are `golang.org/x/net/html` (HTML parsing — no stdlib alternative) and `godotenv` (developer convenience for `.env` files).

### Structured Logging with `log/slog`

All logging uses Go's stdlib `log/slog` (available since Go 1.21) with JSON output to stderr. The logger is initialized in `main.go` and injected into handlers and middleware — no package-level globals. Request logging middleware logs method, path, status code, and duration for every request. The handler logs crawl success/failure with URL and timing. **Why:** JSON logs are machine-parseable for CloudWatch/ELK/Grafana, stderr is captured by Docker by default, and `log/slog` is stdlib — consistent with the project's "no unnecessary dependencies" principle. Dependency injection keeps the logger testable (write to `bytes.Buffer` in tests, `io.Discard` when not asserting).

### HTMX for the Frontend

Server-rendered HTML with HTMX partial swaps instead of a JavaScript framework. HTMX is self-hosted — the minified JS file is embedded in the binary alongside templates via `go:embed`, eliminating CDN dependencies and supply-chain risk. **Why:** No build tooling (npm, bundlers), all logic stays in Go, the UI requirements (form + result display) don't justify a client-side framework, and self-hosting avoids SRI hash fragility and external network dependencies at runtime.

---

## Crawling & Analysis

### Validate First, Fail Fast

URLs are validated strictly (non-empty, absolute, HTTP/HTTPS only) before any network call. A custom `http.Transport` with a `SafeDialer` resolves target hostnames and blocks connections to loopback, RFC-1918, link-local, and cloud metadata IPs before TCP connect. **Why:** Prevents wasted fetch attempts, blocks SSRF probing of internal services at both the URL scheme level and the network level, and gives users immediate, clear error messages.

### Browser-Like HTTP Headers

Requests include a full set of Chrome-like headers (User-Agent, Accept, Sec-Ch-Ua, Sec-Fetch-* etc.) via a shared `httpheaders` package used by both the fetcher and link checker. **Why:** Sites behind bot protection (e.g., Akamai Bot Manager on home24.de) reject requests that lack realistic browser headers with 403. A custom UA like `h24-web-crawler/1.0` is not enough — the full header fingerprint matters. `Accept-Encoding` is intentionally omitted so Go's default transport handles gzip decompression transparently.

### Bounded Concurrent Link Checking

Links are checked for accessibility using a worker pool (10 concurrent workers) with HEAD-first, GET-fallback strategy and a 5-second timeout per link. **Why:** A page can have 50+ links — sequential checking would take minutes. Bounded concurrency keeps analysis fast while being respectful to target servers. HEAD requests minimize bandwidth; GET fallback handles servers that reject HEAD.

### Concurrent Analyzers with Parse-Once

All analyzers run concurrently via goroutines, and the HTML is parsed once in the `CompositeAnalyzer` before fanning out. **Why:** The 4 CPU-only analyzers (title, version, headings, login form) were blocked waiting for the network-bound `LinkAnalyzer`. Running them in parallel eliminates this bottleneck. Parsing once saves 4 redundant `html.Parse()` calls. An optional `NodeAnalyzer` interface in the domain layer lets analyzers receive the pre-parsed `*html.Node` tree; those that don't implement it fall back to the string-based `Analyze` path. Results are merged in registration order for deterministic output.

### Domain Error Wrapping + HTTP Status Mapping

Infrastructure errors are wrapped with domain sentinels (`ErrInvalidURL`, `ErrFetchFailed`, `ErrAccessDenied`, `ErrParseFailed`, `ErrLinkCheckFailed`, `ErrCrawlTimeout`). Handlers map each to a specific HTTP status code: invalid URL → 422, access denied → 403, fetch failure → 502, parse failure → 422, crawl timeout → 504, link check failure → 502, unknown → 500. `ErrAccessDenied` is a sibling of `ErrFetchFailed` (not wrapped by it) because a 403 is semantically distinct — the server responded but actively refused access, and the user needs a different message ("the website appears to be blocking automated requests") to understand why their request failed. **Why:** Keeps error handling predictable across layers, gives users plain-language messages, and lets monitoring distinguish app bugs from expected target-site failures.

### Configurable Crawl Timeout

The full crawl workflow (fetch + analysis) runs under a single context deadline, defaulting to 30 seconds and configurable via `HTTP_CLIENT_TIMEOUT`. Exceeding the deadline returns HTTP 504 with a plain-language message. **Why:** Protects the server from slow or unresponsive targets tying up resources while giving operators control over the trade-off between responsiveness and coverage. A single timeout over the whole pipeline is simpler and safer than per-stage timeouts, which can add up to multiples of the intended limit.

---

## Developer Workflow

### Two-Layer Quality Gate

Pre-commit hook runs fast static analysis (format check, vet, lint — no tests). CI runs the full suite (format, vet, lint, tests with race detection, build) on every push/PR to `main`. **Why:** Fast local feedback without blocking commits, while CI is the real gate that can't be skipped. Hook degrades gracefully if tools are missing.

### Docker + Bare Go — Both Supported

Docker Compose for reproducible environments; `go run` for fast iteration. **Why:** Docker eliminates "works on my machine" problems and matches CI. Bare Go is faster for local development. Supporting both keeps the barrier to entry low.
