# Verification

**English** | [العربية](ar/verification.md)

This page records the checks run for the current tree on 2025-12-18. The
environment was Linux amd64 with Go 1.27.4, Node 26.13.1, npm 12.2.3 and Docker
29.10.1. PostgreSQL was 17.12 and Redis was the `redis:7-alpine` image.

## Go

Formatting and static analysis:

```sh
gofmt -l $(find . -name '*.go' -not -path './frontend/*')
go vet ./...
go build ./...
```

`gofmt` printed no files. `go vet` and `go build` exited 0.

The suite without external services:

```sh
go test -count=1 ./...
```

Result: 62 tests passed, 6 integration tests skipped, 0 failed. The skipped
tests are the six in `internal/integration`; they call `t.Skip` when
`GO_DB_INTEGRATION_DATABASE_URL` or `GO_DB_INTEGRATION_REDIS_URL` is empty.

The suite with real services:

```sh
GO_DB_INTEGRATION_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:55432/aegis_test?sslmode=disable' \
GO_DB_INTEGRATION_REDIS_URL='redis://127.0.0.1:56379/0' \
go test -race -count=1 ./...
```

Result: 68 tests passed, 0 skipped, 0 failed. That is 62 unit tests plus 6
service-backed integration tests. The integration run covers registration,
login, current-role authorization, refresh rotation, refresh reuse, logout,
concurrent refresh with one winner, Redis session persistence, the Lua rotation
script, rate-limit expiry, fail-closed and fail-open behaviour, credentialed
CORS, and the cookie contract.

Coverage from the same race run, with the integration variables above:

```sh
go test -race -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

| Package | Statement coverage |
|---|---|
| `config` | 71.0% |
| `internal/delivery/handler` | 37.7% |
| `internal/delivery/handler/middleware` | 74.6% |
| `internal/infra/auth` | 63.3% |
| `internal/infra/db` | 22.2% |
| `internal/usecase` | 64.8% |
| **Total** | **44.7%** |

The total is low because `main.go`, `cmd/admin`, `internal/domain`,
`internal/infra/logger`, `internal/repository` and the generated `dbgen` package
have no statements covered by tests. That is reported here rather than rounded
up.

## Install and run

The root package is the API entry point. A local install was built and checked:

```sh
go install .
$(go env GOPATH)/bin/Aegis
```

`go install .` produced `$(go env GOPATH)/bin/Aegis`. The binary started,
connected to PostgreSQL and Redis, found `frontend/dist`, and listened on the
configured port. `GET /health` returned `200` with `{"status":"ok"}`.

`go install github.com/Sifr-Dev/Aegis@latest` was not used for this check. The
latest tag is still `v0.1.0`, which predates the root package, so that query
installs the older tree. The pushed default branch was checked instead:

```sh
GOPROXY=direct go install github.com/Sifr-Dev/Aegis@main
```

That fetched the commit on `main`, produced `Aegis`, and the installed binary
started against PostgreSQL and Redis and returned `200` from `/health`. A new tag
is required before `@latest` selects this tree. Tagging is a release decision,
not part of this work.

## Quick start

The quick start in both READMEs was exercised against PostgreSQL 17 and Redis 7
on port 18091. The commands created the two containers, applied migrations 1
through 4, built the frontend, installed the binary, and started it.

The checked requests were:

| Request | Result |
|---|---|
| `GET /` | `200` with the built `index.html`, so the SPA was being served. |
| `POST /api/v1/auth/register` | Success envelope, no refresh token in JSON, and a `refresh_token` cookie marked HttpOnly with path `/api/v1/auth`. |
| `POST /api/v1/auth/login` | Access token in `data.access_token`. |
| `POST /api/v1/tasks` | The created task in the success envelope. |
| `GET /api/v1/tasks` | The same task in the list. |
| `GET /api/v1/users/me` | The registered account. |
| `go run ./cmd/admin` | `administrator created: owner@example.com`. |
| `GET /api/v1/admin/users` with the administrator token | `200`. |

The administrator command also exposed a real defect during this check. A partial
database config left `MaxConnLifetime` at zero, and `pgxpool` then treated every
new connection as expired. The fix keeps pgxpool defaults when a pool setting is
zero, with two tests in `internal/infra/db/postgres_test.go`.

## Frontend

```sh
cd frontend
npm ci --ignore-scripts
npm test
npm run build
npm run test:e2e
```

- `npm ci` installed 139 packages, audited 140, and reported 0 vulnerabilities.
- `npm test` ran 10 Node tests: 10 passed, 0 failed.
- `npm run build` transformed 1937 modules. Output: `index.html` 0.90 kB,
  `index-DWlFZFiI.css` 28.63 kB (6.03 kB gzip), `index-BWcxXpxC.js` 399.19 kB
  (128.48 kB gzip).
- `npm run test:e2e` ran the Playwright login, dashboard and logout flow: 1
  passed in 4.0 s.

The browser test mocks the API routes. It proves the client navigation, labels
and logout flow, not a live backend session.

## Not covered

- No tests for `main.go`, `cmd/admin`, `internal/domain`,
  `internal/infra/logger`, `internal/repository` or generated sqlc code.
- The six integration tests need PostgreSQL, Redis and a schema at version 4.
  Without them the default `go test ./...` reports six skips.
- The Playwright flow is single-browser and mocked. There is no real
  multi-browser or multi-tab end-to-end run.
- The Docker Compose container job was not run locally because this host does
  not have the Compose plugin. The same binary, migrations and static build were
  exercised directly on the host instead.
- No load benchmark, fuzz target, static security analyser or dependency
  scanner was run beyond `npm audit` during `npm ci`.
- CI runs the Go format, vet, race and build jobs; the PostgreSQL and Redis
  integration job with sqlc drift detection; the container build and smoke test;
  and the frontend test, build, Playwright and audit jobs. CI was not executed
  from this page.
