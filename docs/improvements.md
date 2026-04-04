# Suggestions for Improvement

Prioritized by business value. Context propagation and interface-driven design are already in place, making most of these contained changes.

> **Status:** HTML version, page title, URL fetching, error handling, HTMX UI, link analysis (internal/external/inaccessible), heading counts, login form detection, and configurable crawl timeout are all implemented.

---

## High Impact

- ~~**Concurrent link checking**~~ — **Implemented.** Bounded worker pool (10 workers) with HEAD/GET fallback and 5s timeout per link.
- ~~**Concurrent analyzers + parse-once**~~ — **Implemented.** All analyzers run in parallel on a single pre-parsed HTML tree, eliminating redundant parsing and unblocking CPU-only analyzers from network I/O.
- **Selective link checking** — Skip accessibility checks for internal links (or make it user-configurable). Pages with many internal links trigger unnecessary HTTP requests that dominate analysis time.
- **Result caching** — Serve cached responses for repeated URLs to avoid redundant fetches. Reduces load on both the app and target servers.
- ~~**Configurable timeout**~~ — **Implemented.** `HTTP_CLIENT_TIMEOUT` env var (default 30s) controls the full crawl deadline; returns 504 on breach.
- **Smart URL correction** — Auto-suggest `https://` when users omit the scheme, instead of rejecting the input outright.

## Medium Impact

- **Rate limiting** — Prevent abuse before public deployment. Protects the server and avoids getting the app's IP blocked by target sites.
- **Granular error reporting** — Distinguish DNS failures, timeouts, TLS errors, and HTTP status codes instead of showing a generic "could not reach URL" message.
- **Export results** — JSON/CSV download for SEO teams, QA, and content auditors who need to aggregate across pages.

## Nice to Have

- **Batch URL analysis** — Submit multiple URLs at once for bulk workflows.
- **Session history** — Show recently analyzed URLs to avoid re-typing.
- **Accessibility checks** — Basic audits (alt text, ARIA labels) to differentiate from simple link checkers.
