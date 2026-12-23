# Contributing to Expensor

Thank you for contributing to Expensor. This guide covers repository layout, local development, testing, pull requests, internationalization, and bundled rule contributions.

## Code of Conduct

Be respectful and constructive in issues, pull requests, and discussions.

## Repository Structure

```text
.
├── backend/                 # Go API, daemon, reader plugins, and database stores
├── deploy/                  # Public deployment assets, including Docker Compose
├── frontend/                # React + Vite + Tailwind web UI and frontend-owned content
├── tests/                   # Component, contract, local DB, and integration helpers
├── docs/                    # Deployment docs, i18n guides, and screenshots
└── Taskfile.yml             # Build, lint, test, and dev automation
```

## Getting Started

Prerequisites:

- Go 1.26.4 or the version declared in `backend/go.mod`
- Node.js 20 for frontend tooling
- Task 3.x ([installation guide](https://taskfile.dev/installation/))
- Git
- Docker for local PostgreSQL, integration tests, component tests, contract tests, and image builds

Fork and clone the repository:

```bash
git clone https://github.com/YOUR_USERNAME/expensor.git
cd expensor
git remote add upstream https://github.com/ArionMiles/expensor.git
```

## Development

Use [Task](https://taskfile.dev) targets instead of direct `go`, `npm`, or `docker compose` commands where possible. Task targets handle working directories, environment loading, and project-specific setup.

Common commands:

```bash
task dev               # Start postgres + backend + frontend
task run               # Backend only
task run:frontend      # Frontend Vite dev server only

task fmt               # Format Go and frontend code
task lint              # Lint Go and type-check frontend
task lint:be:prod      # Strict Go lint used by CI
task test              # Default backend and frontend tests
task test:be           # Go tests with coverage
task test:be:cover     # Go tests and backend coverage floor
task test:fe           # Frontend tests with coverage
task test:fe:cover     # Frontend tests and frontend coverage floor
task test:fe:e2e       # Mocked Playwright E2E tests

task test:be:component # Black-box API component tests
task test:be:contract  # OpenAPI contract tests
task openapi:generate  # Generate the OpenAPI 3.1 spec used by Mintlify and contract tests
task openapi:check     # Regenerate OpenAPI and fail on artifact drift

task build:binary      # Build optimized binary -> bin/expensor
task build:docker      # Build Docker image locally
task package:release:docker # Build native archives through Docker
task test:release      # Test Compose, archives, installer, and production runtimes
task secrets:generate  # Generate a base64-encoded 32-byte encryption key
```

Run `task --list-all` to see the full command list.

Regenerate [the OpenAPI spec](../docs/expensor.openapi.yaml) when backend route annotations or API shapes change.

When updating the logo or favicon in `frontend/public/brand/`, run `task docs:branding:sync` and commit the generated files in `docs/branding/` so Mintlify can publish them.

PostgreSQL-backed tests use Docker. SQLite tests run without PostgreSQL. Run the relevant store, component, contract, or backend target when changing storage, migrations, ingestion, API behavior, or OpenAPI annotations.

## Testing

Choose the narrowest test that proves the behavior, then run broader relevant suites before opening a pull request.

- Backend unit tests cover handlers, services, extractors, and store-facing behavior.
- Backend store tests and migration tests can start real PostgreSQL containers.
- Component tests live under `tests/component` and run through `task test:be:component`.
- Contract tests live under `tests/contract` and run through `task test:be:contract`.
- Frontend unit and component tests use Vitest and run through `task test:fe`.
- Browser tests use Playwright and run through `task test:fe:e2e` or `task test:fe:e2e:smoke`.

Before submitting backend changes, run:

```bash
task fmt:be
task lint:be:prod
task test:be
```

Before submitting frontend changes, run:

```bash
task fmt:fe
task lint:fe
task test:fe
```

For cross-stack changes, run:

```bash
task fmt
task lint
task test
```

## Coding Standards

### Go

- Follow [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments) and [Effective Go](https://go.dev/doc/effective_go).
- Wrap errors with useful context at package boundaries.
- Use `context.Context` for request, daemon, database, and external-service paths.
- Use structured logging through `log/slog`.
- Keep interfaces small and define them at consumer boundaries.
- Prefer `task lint:be:prod` before committing; it uses the strict CI lint configuration.

### Frontend

- Keep user-facing strings i18n-friendly.
- Follow the existing design system and shared components.
- Avoid browser-native controls where the app already provides custom components.
- Persist page tabs, filters, and comparable navigation state in the URL.

See `frontend/README.md` for frontend design and component conventions.

## Internationalization

Frontend i18n lives in `frontend/src/i18n/`. English is the source catalog in `messages.ts`.

To add a locale:

1. Copy the full English key set.
2. Translate values without renaming keys.
3. Run `task lint:fe` and `task test:fe`.

See [docs/i18n/adding-translations.md](../docs/i18n/adding-translations.md) and [docs/i18n/string-extraction.md](../docs/i18n/string-extraction.md).

## Pull Requests

1. Create a focused branch for your change.
2. Keep the pull request scoped to one problem.
3. Update docs, OpenAPI artifacts, screenshots, rules, or fixtures when the behavior they describe changes.
4. Run the relevant local verification commands and list them in the PR.
5. Use the repository PR template.
6. Address review comments and keep CI green.

Maintainer approval and passing CI are required before merge.

## Issues

Before opening an issue, search existing issues and try the latest version when possible.

Use the appropriate template:

- Bug report for unexpected behavior.
- Feature request for new workflows or enhancements.
- Bank support for bundled extraction-rule contributions.

Bug reports should include clear reproduction steps, expected behavior, actual behavior, version information, and relevant logs.

## Adding Bank Support

See [Adding bank support](https://expensor.kanishk.io/adding-bank-support) to request support or contribute an extraction rule.

## Getting Help

- Questions: open a GitHub discussion.
- Issues: use the matching issue template.
- Security: email maintainers directly; do not open public issues for vulnerabilities.

## License

By contributing, you agree that your contributions are licensed under the project license.
