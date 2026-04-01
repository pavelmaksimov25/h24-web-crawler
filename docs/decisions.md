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
