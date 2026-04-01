# Requirements

## Overview

Web application that analyzes a webpage given a URL. The user submits a URL via a form; the server fetches the page, analyzes it, and returns structured results.

## Functional Requirements

### Input

- Form with a text field for URL entry
- Submit button to trigger server-side analysis

### Output — Analysis Results

| # | Result | Description |
|---|--------|-------------|
| 1 | HTML version | Document type (e.g., HTML5, HTML 4.01) |
| 2 | Page title | Content of the `<title>` element |
| 3 | Headings count | Count per level (h1 through h6) |
| 4 | Internal links | Count of links pointing to the same domain |
| 5 | External links | Count of links pointing to other domains |
| 6 | Inaccessible links | Count of links that return errors or are unreachable |
| 7 | Login form detection | Whether the page contains a login form |

### Error Handling

If the URL is unreachable, display:
- HTTP status code
- Descriptive error message

## Technical Requirements

- **Language:** Go 1.25+
- **Frontend:** HTMX (no JS frameworks, no npm, no bundlers)
- **Version control:** Git
- **Local environment:** Docker via docker-compose, or bare Go (`go run .`)
- **Development:** TDD — all features built test-first (Red-Green-Refactor)

## Deliverables

- Working application with all features above
- Build/deploy instructions ([quickstart.md](quickstart.md))
- Document of assumptions and decisions
- Suggestions for possible improvements
