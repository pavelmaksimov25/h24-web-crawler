![Demo](docs/assets/demo.gif)

# h24-web-crawler

Web application for analyzing webpages by URL. Submit a URL, get back HTML version, title, heading counts, link analysis (internal/external/inaccessible), and login form detection.

**Tech stack:** Go 1.25+ and HTMX.

## Getting Started

See [docs/quickstart.md](docs/quickstart.md) for setup instructions (Docker or bare Go).

## Documentation

| Document | Purpose |
|----------|---------|
| [Quickstart](docs/quickstart.md) | Setup, build, and run instructions |
| [Requirements](docs/requirements.md) | Functional and technical specification |
| [Decisions & Assumptions](docs/decisions.md) | Architectural choices and their rationale |
| [Architecture](docs/architecture.md) | Class diagram and dependency flow |
| [Improvements](docs/improvements.md) | Suggestions for future enhancements |

## Development

This project follows strict TDD and uses a layered architecture (domain / application / infrastructure). See [CLAUDE.md](CLAUDE.md) for development practices, coding standards, and CI expectations.

## License

See [LICENSE](LICENSE).
