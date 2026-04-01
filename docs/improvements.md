# Suggestions for Improvement

Ideas for future enhancements — prioritized by business value and user impact.

> **Status note:** The application is now end-to-end functional with a working UI. Implemented: HTML version detection, page title extraction, URL fetching, error handling with status codes, and HTMX-powered form. Still in progress: heading counts, link analysis (internal/external/inaccessible), and login form detection.

---

## High Impact

### Concurrent Link Checking

**What:** Check multiple links in parallel instead of one at a time.

**Why:** A page with 50+ links could take minutes to analyze if each link is checked sequentially. Parallel checking reduces wait time dramatically, making the tool practical for real-world pages with dense link structures.

### Caching of Analysis Results

**What:** Store recent analysis results and serve cached responses for repeated URLs.

**Why:** Avoids redundant fetching and analysis when the same URL is submitted multiple times (common during demos, testing, or team usage). Reduces load on both the application and the target servers.

### Configurable Request Timeout

**What:** Allow users to set a timeout for URL fetching.

**Why:** Some pages are slow to respond. A fixed timeout may be too aggressive for legitimate slow sites or too lenient for clearly broken URLs. Giving users control improves both usability and perceived responsiveness. Now that the fetch step is isolated behind an interface, adding timeout configuration is a contained change.

### Smart URL Correction

**What:** When a user submits a URL without a scheme (e.g., `example.com`), suggest or auto-prepend `https://` instead of rejecting it outright.

**Why:** The current validation strictly requires `http://` or `https://`. While this is correct for security, it creates friction for casual users. A "did you mean https://example.com?" prompt would reduce failed submissions without weakening the validation boundary.

---

## Medium Impact

### Rate Limiting

**What:** Limit the number of requests a single user or session can make in a given time window.

**Why:** Prevents abuse (intentional or accidental) that could overwhelm the server or cause the application's IP to be blocked by target websites. Essential before any public deployment.

### Structured Error Reporting

**What:** Provide more detailed error information — distinguish between DNS failures, connection timeouts, TLS errors, and HTTP error codes.

**Why:** Users currently get a generic error when a URL is unreachable. More specific feedback helps them understand whether the issue is with the URL, the target server, or their network — reducing support burden and improving self-service.

### Export Results

**What:** Allow users to download analysis results as JSON or CSV.

**Why:** Makes the tool useful beyond one-off checks. SEO teams, QA engineers, and content auditors often need to aggregate results across multiple pages or feed them into other tools.

---

## Lower Priority (Nice to Have)

### Batch URL Analysis

**What:** Accept multiple URLs in a single submission.

**Why:** Power users analyzing an entire site section would benefit from submitting a list rather than one URL at a time. Reduces friction for bulk workflows.

### History / Recent Analyses

**What:** Show a list of recently analyzed URLs in the current session.

**Why:** Users often re-check pages or want to compare results. A simple history avoids re-typing URLs and makes the tool feel more polished.

### Accessibility Audit Integration

**What:** Extend analysis to include basic accessibility checks (alt text on images, ARIA labels, color contrast hints).

**Why:** Accessibility is increasingly a legal and business requirement. Adding lightweight checks would differentiate this tool from basic link checkers and provide additional value to content teams.
