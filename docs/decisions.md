# Decisions & Assumptions

This document captures the key decisions made during development — focusing on the reasoning behind each choice, not the implementation details.

---

## 1. Layered Architecture from Day One

**Context:** The project could have stayed as a single-file application — one `main.go` handling everything. That works for a prototype, but not for a product that needs to evolve.

**Decision:** Organize the codebase into distinct layers — domain (core business rules), application (use case orchestration), and infrastructure (HTTP, crawling, parsing).

**Why:**
- **Testability** — Business logic can be tested in isolation, without spinning up a web server or making real HTTP requests. This shortens feedback loops and increases confidence in changes.
- **Replaceability** — The crawling mechanism or HTML parser can be swapped without touching business rules. If requirements change (e.g., switch from direct HTTP fetching to a headless browser), the impact is contained.
- **Clarity of ownership** — New contributors can quickly understand where a given responsibility lives. Domain logic isn't buried inside HTTP handlers.
- **Scalability of the codebase** — As features are added (heading analysis, link checking, login detection), each has a clear home. The project stays navigable rather than growing into a single tangled file.

**Trade-off:** More directories and longer import paths upfront, for a project that currently has a single endpoint. The investment pays off as soon as the first real feature is built.

---

## 5. Interface-Driven Domain Contracts

**Context:** The application needs to fetch web pages and analyze their HTML. These are two distinct capabilities that could be implemented in many ways — direct HTTP calls, headless browsers, cached responses, different parsing libraries.

**Decision:** Define the capabilities the application needs as interfaces (`PageFetcher`, `PageAnalyzer`) in the domain layer, separate from any implementation.

**Why:**
- **Testability without infrastructure** — The core workflow can be tested with simple stubs instead of making real HTTP requests or parsing real HTML. Tests run in milliseconds, not seconds.
- **Implementation freedom** — The fetching strategy can change (e.g., add proxy support, switch to headless rendering) without touching business logic. The parser can be swapped or upgraded independently.
- **Clear responsibility boundaries** — Each interface does one thing. Contributors know exactly what a component is responsible for by reading its contract, not its implementation.

**Trade-off:** Slightly more abstraction than a direct function call. Worth it because both fetching and parsing are external-facing operations that will inevitably need to change.

---

## 6. Early Input Validation

**Context:** Users submit arbitrary text as a URL. The system needs to decide when to reject input versus attempt processing.

**Decision:** Validate URLs strictly before any processing — require non-empty input, an absolute URL, HTTP or HTTPS scheme, and a valid host.

**Why:**
- **Fail fast, fail cheap** — Rejecting bad input immediately avoids wasted network calls and parsing attempts. A malformed URL caught at validation costs nothing; caught after a fetch attempt, it costs a timeout.
- **Security boundary** — Restricting to HTTP/HTTPS prevents the application from being used to probe internal services via `file://`, `ftp://`, or other schemes. This is a basic but essential defense.
- **Predictable error messages** — Users get a clear, immediate "invalid URL" response rather than a confusing timeout or DNS failure.

**Trade-off:** Users must provide fully qualified URLs (including `https://`). This is a minor UX friction that could be softened later with a "did you mean https://...?" suggestion.

---

## 7. Three-Step Analysis Pipeline

**Context:** Analyzing a webpage involves multiple steps — validation, fetching, and parsing. These could be handled inline in an HTTP handler or coordinated by a dedicated service.

**Decision:** Create a dedicated `AnalyzerService` in the application layer that orchestrates the pipeline: validate → fetch → parse.

**Why:**
- **Single responsibility for handlers** — HTTP handlers deal with HTTP concerns (request parsing, response formatting). Business workflow lives in the service, keeping each layer focused.
- **Reusability** — The same analysis pipeline can be triggered from different entry points (web UI today, API endpoint tomorrow, CLI tool later) without duplicating logic.
- **Testable workflow** — The entire business flow can be tested as a unit, with injected stubs for fetching and parsing. Each failure mode (bad URL, fetch error, parse error) is tested independently.

**Trade-off:** An extra layer between the handler and the domain. Justified because the orchestration logic (validate, then fetch, then parse, then enrich result with the original URL) is real business logic that deserves its own tests.

---

## 8. Single External Dependency for HTML Parsing

**Context:** Parsing HTML — especially detecting doctypes, extracting titles, and traversing DOM trees — is non-trivial. The Go standard library has no built-in HTML parser.

**Decision:** Use `golang.org/x/net/html` as the sole external dependency for all HTML analysis.

**Why:**
- **Near-standard quality** — The `golang.org/x` packages are maintained by the Go team and follow the same compatibility guarantees. It's the closest thing to stdlib without being in stdlib.
- **One dependency, many capabilities** — DOCTYPE detection, title extraction, heading counting, and link analysis all use the same parsed tree. One dependency serves all current and planned analysis features.
- **Minimal supply-chain risk** — Adding a single, well-maintained dependency is a measured trade-off. The alternative (regex-based parsing or building a custom parser) would be fragile and error-prone.

**Trade-off:** Introduces an external dependency where the project philosophy favors stdlib. Justified because reliable HTML parsing is a core need, and this package is the de facto standard in the Go ecosystem.

---

## 9. Consistent Error Wrapping with Domain Errors

**Context:** When fetching a webpage fails, the cause could be a DNS error, a timeout, a 404, a 500, or a connection refusal. Users and calling code need a consistent way to understand what went wrong.

**Decision:** All infrastructure errors are wrapped with domain-level sentinel errors (`ErrFetchFailed`, `ErrParseFailed`), preserving the original cause for debugging while presenting a uniform interface upstream.

**Why:**
- **Predictable error handling** — The application layer checks for `ErrFetchFailed` regardless of whether the underlying issue was a 404 or a DNS timeout. Error handling logic is simpler and more consistent.
- **User-facing clarity** — The HTTP handler can map domain errors to user-friendly messages without inspecting infrastructure details. A fetch failure is a fetch failure, whether it's a bad status code or a network error.
- **Debuggability** — The original error is preserved via wrapping, so logs contain the full context (e.g., "failed to fetch page: status 404") while the business layer sees only the category.

**Trade-off:** Some error specificity is hidden from the business layer. If the application ever needs to distinguish between a 404 and a timeout, the error wrapping would need to become more granular.

---

## 10. Real HTTP Servers in Fetcher Tests

**Context:** The HTTP fetcher makes real network calls. It could be tested with mocked interfaces or with actual HTTP servers.

**Decision:** Use Go's `httptest.NewServer` to spin up real HTTP servers in tests, covering success (200), errors (404, 500), empty responses, and connection refused scenarios.

**Why:**
- **Realistic validation** — Tests exercise the actual HTTP client behavior, including connection handling, header parsing, and body reading. Mocks can't catch issues at the transport level.
- **No external dependencies** — Test servers run in-process with zero latency. They're as fast as mocks but more truthful.
- **Confidence in failure modes** — Connection refused, non-200 status codes, and empty bodies are all tested against real HTTP behavior, not assumed mock behavior. This is critical for a tool whose core job is making HTTP requests.

**Trade-off:** Slightly more test setup than a simple mock. Negligible cost for significantly higher confidence.

---

## 11. Embedded Templates — Zero Runtime Dependencies

**Context:** The application uses HTML templates for the frontend. These could be loaded from disk at startup or embedded into the binary at build time.

**Decision:** Embed all HTML templates directly into the compiled binary using Go's `embed` package.

**Why:**
- **Single-artifact deployment** — The binary is fully self-contained. No need to ship a `templates/` directory alongside it, no risk of missing files in production.
- **Simpler Docker image** — The container only needs the binary; no volume mounts or file copies for templates.
- **Fail-fast guarantee** — If a template is missing or malformed, the build fails. There's no possibility of a runtime "template not found" error in production.

**Trade-off:** Templates can't be edited without recompiling. Acceptable for this application where template changes always accompany code changes.

---

## 12. HTMX Partial Responses for Dynamic Content

**Context:** When a user submits a URL, the results need to appear on the page. This could be done via full page reload, JavaScript-driven API calls, or HTMX partial swaps.

**Decision:** The form uses HTMX to POST to `/analyze` and swap only the result `<div>`, returning HTML partials (result or error) rather than full pages.

**Why:**
- **No page reload** — The user stays on the same page. Results appear instantly in place, creating a smooth experience without client-side JavaScript.
- **Server renders everything** — Both the full page and the partials are rendered by Go templates. There's one rendering pipeline, one set of templates, one language. No API/JSON layer needed.
- **Progressive enhancement** — The form works as a standard POST if JavaScript is disabled (with full page reload). HTMX adds the dynamic behavior on top.

**Trade-off:** The server must distinguish between full-page requests and partial responses. Currently handled implicitly by route separation (`GET /` for full page, `POST /analyze` for partials).

---

## 13. Deliberate HTTP Status Code Mapping

**Context:** When analysis fails, the user sees an error. The HTTP status code could be a generic 500, or it could reflect the actual cause.

**Decision:** Map domain errors to specific HTTP status codes — invalid URL returns 422 (Unprocessable Entity), fetch failure returns 502 (Bad Gateway), parse failure returns 422.

**Why:**
- **Honest error reporting** — A 502 tells the user (and monitoring systems) that the problem is with the target URL, not with the application. A 422 signals that the input or content was the issue.
- **User-friendly messages** — Each status code is paired with a plain-language message ("Please enter a valid HTTP or HTTPS URL" rather than a stack trace). Users understand what went wrong without technical knowledge.
- **Monitoring and alerting** — Ops teams can distinguish between application bugs (5xx from our code) and expected failures (502 from unreachable target sites). This prevents false alarms.

**Trade-off:** The mapping is fixed at the handler level. If more granular error types are added later (e.g., distinguishing timeout from DNS failure), the mapping will need to expand.

---

## 14. Default 10-Second Fetch Timeout

**Context:** The HTTP client that fetches target URLs needs a timeout. Without one, a slow or unresponsive server could hang the application indefinitely.

**Decision:** Set a 10-second default timeout on the HTTP client used for fetching pages.

**Why:**
- **Protect the application** — Without a timeout, a single slow URL could tie up a goroutine and, eventually, exhaust server resources.
- **Reasonable for most pages** — 10 seconds is enough for the vast majority of publicly accessible websites to respond, while being short enough to give the user a timely error.
- **Fail predictably** — Users get a clear "could not reach URL" error rather than an indefinite spinner.

**Trade-off:** Very slow legitimate pages (e.g., server-rendered reports) may timeout. The 10-second default is hardcoded for now — making it configurable is listed as a future improvement.

---

## 2. Go Standard Library as the Default

**Context:** Go has a rich ecosystem of web frameworks (Gin, Echo, Fiber) and utility libraries. Using one could accelerate early development.

**Decision:** Stick with the Go standard library (`net/http`, `html/template`) unless a third-party package provides a clear, measurable benefit.

**Why:**
- **Fewer dependencies = fewer risks** — No supply-chain vulnerabilities from packages you don't control. No breaking changes on a library update.
- **Long-term stability** — The standard library is maintained by the Go team and follows the Go 1 compatibility promise. Code written against it today will compile years from now.
- **Simplicity** — Every Go developer already knows `net/http`. No framework-specific knowledge required to contribute.

**Trade-off:** Some boilerplate that a framework would abstract away. Acceptable for a focused application with a small API surface.

---

## 3. HTMX over JavaScript Frameworks

**Context:** The frontend needs to submit a URL and display analysis results. This could be done with React, Vue, or plain JavaScript.

**Decision:** Use HTMX — HTML attributes that trigger server-side requests and swap DOM content.

**Why:**
- **No build tooling** — No npm, no Webpack, no bundler. The frontend is just HTML served by Go templates. This eliminates an entire class of developer environment issues.
- **Server-driven** — All logic stays in Go. The frontend is a thin rendering layer. This keeps the team focused on one language and one set of tests.
- **Fast onboarding** — A developer who knows HTML can be productive immediately. No framework knowledge required.

**Trade-off:** Less flexibility for complex client-side interactions. Acceptable here — the UI is a form submission with result display, not a rich interactive application.

---

## 4. Docker as the Universal Development Environment

**Context:** Developers may run macOS, Linux, or Windows with varying Go versions installed.

**Decision:** Provide a Docker Compose setup that builds and runs the application with zero local prerequisites beyond Docker.

**Why:**
- **Reproducibility** — "Works on my machine" is eliminated. The Docker environment is identical everywhere.
- **Low barrier to entry** — A new developer runs one command (`docker compose up --build`) and has a working application.
- **CI parity** — The same containerized environment can be used in CI, reducing surprises between local development and the pipeline.

**Trade-off:** Slightly slower iteration cycle compared to bare Go (container rebuild vs. `go run`). Mitigated by also supporting direct `go run` for developers who prefer it.
