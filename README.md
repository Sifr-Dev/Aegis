<div align="center">

<p align="center"><img src="assets/brand/product.svg" alt="Aegis" width="64" height="64"></p>

# Aegis

<p>
  <img alt="Go 1.26.3" src="https://img.shields.io/badge/GO-1.26.3-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=05070a">
  <img alt="React 18" src="https://img.shields.io/badge/REACT-18-61DAFB?style=for-the-badge&logo=react&logoColor=white&labelColor=05070a">
  <img alt="Tests: 68 Go + 10 frontend" src="https://img.shields.io/badge/TESTS-68_GO_%2B_10_FRONTEND-39c5cf?style=for-the-badge&labelColor=05070a">
  <img alt="License MIT" src="https://img.shields.io/badge/LICENSE-MIT-2ea043?style=for-the-badge&labelColor=05070a">
  <img alt="CI" src="https://github.com/Sifr-Dev/Aegis/actions/workflows/ci.yml/badge.svg">
</p>

<p>
  <strong>English</strong> | <a href="README.ar.md">العربية</a>
</p>

</div>

Aegis is a Go REST API and React client for account registration, login, per-user
tasks and administrator oversight. It is a working reference for the parts of
authentication that are easy to get wrong: purpose-bound JWTs, Redis-backed
session families, single-use refresh rotation with reuse revocation, HttpOnly
refresh cookies, an explicit CORS and trusted-proxy boundary, and a browser
client that keeps the access token out of storage. It is for backend engineers
who want a small service they can read end to end before adapting the shape to
their own product. It is not an identity provider, and it has not had a security
audit.

## Install

```sh
go install github.com/Sifr-Dev/Aegis/cmd/api@latest
```

The command installs the API as `Aegis` in `$(go env GOPATH)/bin`. The service
name reported in logs and JWT claims is `aegis-api`. The explicit administrator
command is a separate package:

```sh
go install github.com/Sifr-Dev/Aegis/cmd/admin@latest
```

Aegis needs PostgreSQL, Redis and a configured environment before it will start.
The quick start below supplies all three.

## Frontend

The React client is a Vite application in `frontend/`. Build it from source:

```sh
cd frontend
npm ci --ignore-scripts
npm run build
```

The output is `frontend/dist`. The Go binary serves that directory when it is
present under the process working directory, with an SPA fallback to
`index.html`. Start `Aegis` from the repository root after building the frontend:

```sh
cd /path/to/Aegis
Aegis
```

If `frontend/dist` is absent, the binary starts in API-only mode. Assets are not
embedded in the executable, so a binary copied to another host needs a matching
`frontend/dist` beside the working directory. During development, `npm run dev`
serves the client on port 3000 and proxies `/api` and `/health` to the API on
port 8080.

## Requirements

- Go 1.26 or newer.
- Node 22 or newer for the frontend.
- PostgreSQL 14 or newer.
- Redis 7 or newer.
- The `migrate` CLI from golang-migrate, for the schema.

Docker and Docker Compose are optional. The quick start uses two `docker run`
containers for PostgreSQL and Redis, then runs the API on the host.

## Quick start

The commands below were run against PostgreSQL 17 and Redis 7 on Linux. The API
listens on port 18091 in this example so it does not collide with a service
already using 8080. Change `HTTP_PORT` and the URLs together if you prefer
another port.

```sh
git clone https://github.com/Sifr-Dev/Aegis.git
cd Aegis

docker run -d --name aegis-postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=aegis_db \
  -p 127.0.0.1:55432:5432 \
  postgres:17-alpine

docker run -d --name aegis-redis \
  -p 127.0.0.1:56379:6379 \
  redis:7-alpine

migrate -path migrations \
  -database 'postgres://postgres:postgres@127.0.0.1:55432/aegis_db?sslmode=disable' up

cd frontend
npm ci --ignore-scripts
npm run build
cd ..

export APP_NAME=aegis-api
export APP_VERSION=0.1.0
export APP_ENV=local
export LOG_LEVEL=info
export HTTP_PORT=18091
export HTTP_READ_TIMEOUT=10s
export HTTP_WRITE_TIMEOUT=15s
export HTTP_SHUTDOWN_TIMEOUT=10s
export DATABASE_URL='postgres://postgres:postgres@127.0.0.1:55432/aegis_db?sslmode=disable'
export REDIS_URL='redis://127.0.0.1:56379/0'
export JWT_SECRET='quickstart-secret-with-at-least-32-bytes'
export JWT_ISSUER=aegis-api
export JWT_AUDIENCE=aegis-api-client
export JWT_ACCESS_EXPIRATION=15m
export JWT_REFRESH_EXPIRATION=168h
export CORS_ALLOWED_ORIGINS='http://localhost:3000,http://localhost:5173'
export RATE_LIMIT_MAX_REQUESTS=100
export RATE_LIMIT_WINDOW=1m
export RATE_LIMIT_FAIL_OPEN=false
export RATE_LIMIT_SCOPE=api
export REQUEST_MAX_BODY_BYTES=1048576
export AUTH_COOKIE_NAME=refresh_token
export AUTH_COOKIE_PATH=/api/v1/auth
export AUTH_COOKIE_SECURE=false
export AUTH_COOKIE_SAME_SITE=strict

go install .
Aegis
```

`go install .` installs the same binary from the checkout. If
`$(go env GOPATH)/bin` is not on your `PATH`, run
`$(go env GOPATH)/bin/Aegis` instead.

In a second terminal, register a user and call a protected route:

```sh
curl -s -c cookies.txt -X POST http://127.0.0.1:18091/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Quick Start","email":"quickstart@example.com","password":"secret123"}'

TOKEN=$(curl -s -X POST http://127.0.0.1:18091/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"quickstart@example.com","password":"secret123"}' \
  | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["access_token"])')

curl -s -X POST http://127.0.0.1:18091/api/v1/tasks \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"title":"Ship Aegis docs"}'

curl -s http://127.0.0.1:18091/api/v1/tasks -H "Authorization: Bearer $TOKEN"
```

The access token is in `data.access_token`. The refresh token is not in the JSON
body: it is the HttpOnly cookie stored in `cookies.txt`. `POST
/api/v1/auth/refresh` replaces the cookie without extending the session family's
absolute expiry.

Provision an administrator explicitly. Startup never creates or promotes an
account:

```sh
DATABASE_URL='postgres://postgres:postgres@127.0.0.1:55432/aegis_db?sslmode=disable' \
ADMIN_EMAIL='owner@example.com' \
ADMIN_PASSWORD='admin-password-123' \
ADMIN_NAME='Owner' \
go run ./cmd/admin
```

The full HTTP contract is in [`docs/openapi.yaml`](docs/openapi.yaml). The
package layout, request path and state model are in
[`docs/architecture.md`](docs/architecture.md). The Arabic versions of the deep
documents are in [`docs/ar/`](docs/ar/).

## Verification

```sh
go test ./...
go vet ./...
cd frontend && npm test && npm run build
```

The Go suite has 62 tests that run without external services and 6 integration
tests that require PostgreSQL and Redis. The frontend suite has 10 Node tests.
The current results, coverage and the parts without tests are in
[`docs/verification.md`](docs/verification.md).

## What it does not do

- No email verification, password reset, password change, MFA or account
  deletion.
- No double-submit CSRF token. Cookie auth relies on SameSite and exact `Origin`
  validation.
- No administrator audit log for reuse events or role changes.
- No refresh-family listing or revocation screen for the account owner.
- No OAuth, OpenID Connect, SAML or multi-tenant identity model.
- No generated OpenAPI client types; the TypeScript types are written by hand.
- No load benchmark for the auth and task routes.
- No security audit. Read [`docs/limits.md`](docs/limits.md) before adapting it.

<p align="center"><picture><source media="(prefers-color-scheme: light)" srcset="assets/brand/lockup-horizontal-light.svg"><img src="assets/brand/lockup-horizontal-dark.svg" alt="Sifr" width="240"></picture><br><sub><a href="https://sifr.is-a.dev/p/aegis/">Aegis</a> · part of <a href="https://sifr.is-a.dev">Sifr</a> · <a href="assets/brand/README.md">Brand assets</a></sub></p>

## License

MIT. See [LICENSE](LICENSE).
