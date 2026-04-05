# Suggestions for Improvement

Prioritized by business value. The interface-driven architecture keeps most changes contained.

---

## High Impact

- **Selective link checking** — Pages with many internal links trigger redundant HTTP requests that dominate analysis time; skipping or deferring internal-link checks would cut crawl duration significantly.
- **Partial result recovery** — A single failing analyzer (e.g., slow link checker) currently discards valid HTML/title/heading data; collecting errors and returning available results would improve success rate.
- **Smart URL correction** — Auto-prepend `https://` when users omit the scheme instead of rejecting the input, reducing friction.
- **Browser emulation** — Playwright or Chromedp headless browser support would handle JS-rendered pages and SPAs that return empty HTML to static fetchers.
- **Data store** — Persist crawled URLs and link states to avoid duplicate work across requests and enable historical comparison.

## Production Readiness

- **Authentication** — No auth exists today; API Gateway supports OIDC (e.g., company Google accounts) and AWS Cognito user pools for low-effort secure access.
- **Rate limiting** — Protect the server from abuse and prevent the app's IP from being blocked by target sites.
- ~~**Graceful shutdown**~~ — Implemented: SIGTERM/SIGINT signal handling with `server.Shutdown()`.
- ~~**Panic recovery middleware**~~ — Implemented: `RecoveryMiddleware` wraps the handler chain.
- ~~**Configurable internal timeouts**~~ — Implemented: `FETCH_TIMEOUT`, `LINK_CHECK_TIMEOUT`, `MAX_RESPONSE_BODY_MB` env vars.

## AWS Deployment

- **Simple path** — Lambda + API Gateway covers the current scope with minimal ops overhead and pay-per-request cost model.
- **Robust path** — SQS for job queuing with rate limiting, Lambda for lightweight dispatch, EC2 Batch with Spot Instances for heavy crawling; provides cost control, retry logic, and horizontal scale.

## Observability & Maintainability

- ~~**Structured logging**~~ — Implemented: `log/slog` with JSON output to stderr; request logging middleware logs method, path, status, and duration; handler logs crawl success/failure with URL and timing.
- ~~**Granular error reporting (partial)**~~ — Implemented: HTTP 403 (access denied) is now distinguished from generic fetch failures with a specific user-facing message. Remaining: DNS failures, TLS errors, rate limiting (429).
- **CloudWatch integration** — Connect structured JSON logs to CloudWatch Logs Insights for querying and CloudWatch Metrics for request latency and error-rate dashboards.
- **DI library** — Manual wiring in `main.go` works today but grows unwieldy; a DI container (e.g., `uber/fx` or `google/wire`) keeps initialization clean as the analyzer count grows.
- **Export results** — JSON/CSV download for SEO teams, QA, and content auditors who need to aggregate findings across pages.
- **Redirect & rate-limit handling** — URLs returning 301/302 may be falsely marked inaccessible; 429 responses should trigger backoff rather than failure.
