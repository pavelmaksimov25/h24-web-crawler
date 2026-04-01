# Suggestions for Improvement

Prioritized by business value. Context propagation and interface-driven design are already in place, making most of these contained changes.

> **Status:** HTML version detection, page title, URL fetching, error handling, and HTMX UI are implemented. Heading counts, link analysis, and login form detection are in progress.

---

## High Impact

- **Concurrent link checking** — Check links in parallel to reduce analysis time from minutes to seconds on link-heavy pages. Context cancellation already supports clean teardown.
- **Result caching** — Serve cached responses for repeated URLs to avoid redundant fetches. Reduces load on both the app and target servers.
- **Configurable timeout** — Let users adjust the 10s fetch timeout. Some legitimate pages are slow; some users want faster failure.
- **Smart URL correction** — Auto-suggest `https://` when users omit the scheme, instead of rejecting the input outright.

## Medium Impact

- **Rate limiting** — Prevent abuse before public deployment. Protects the server and avoids getting the app's IP blocked by target sites.
- **Granular error reporting** — Distinguish DNS failures, timeouts, TLS errors, and HTTP status codes instead of showing a generic "could not reach URL" message.
- **Export results** — JSON/CSV download for SEO teams, QA, and content auditors who need to aggregate across pages.

## Nice to Have

- **Batch URL analysis** — Submit multiple URLs at once for bulk workflows.
- **Session history** — Show recently analyzed URLs to avoid re-typing.
- **Accessibility checks** — Basic audits (alt text, ARIA labels) to differentiate from simple link checkers.
