# Architecture

**English** | [العربية](ar/architecture.md)

Aegis is one Go HTTP process plus a static React build. The Go process owns the
API, the authentication state and the static file handler. PostgreSQL stores
accounts and tasks. Redis stores session families and rate-limit counters. There
is no application cache and no background worker.

## Packages

| Path | Responsibility |
|---|---|
| `main.go` | Composition root: load config, open PostgreSQL and Redis, build services, mount the router, run and shut down the HTTP server. |
| `cmd/admin/` | Separate binary that creates one administrator and never promotes an existing account. |
| `config/` | Environment parsing with `cleanenv` and `godotenv`, plus validation of secrets, durations, origins, proxy CIDRs and cookie policy. |
| `internal/delivery/handler/` | chi router, auth and user handlers, task handlers, admin handlers, JSON decoding, response envelopes and cookie origin checks. |
| `internal/delivery/handler/middleware/` | Authentication, current-role authorization, client IP resolution, Redis rate limiting and request logging. |
| `internal/usecase/` | User, task and administrator services, including refresh and explicit provisioning rules. |
| `internal/domain/` | Entities, request DTOs, sentinel errors and the repository and service interfaces. |
| `internal/infra/auth/` | HS256 token manager and the Redis and in-memory session store implementations. |
| `internal/infra/db/` | pgx pool and Redis client construction. |
| `internal/infra/logger/` | `slog` setup for the configured environment. |
| `internal/repository/` | Adapters that map sqlc-generated queries onto domain entities. |
| `internal/repository/dbgen/` | Generated sqlc code. Do not edit by hand. |
| `migrations/` | Four forward and backward PostgreSQL migrations. |
| `sqlc/queries/` | SQL source for code generation. |
| `frontend/` | React 18, TypeScript, Vite and Tailwind client. |
| `docs/openapi.yaml` | HTTP contract. |

The API entry point is the repository root, so `go install
github.com/Sifr-Dev/Aegis@latest` installs the service binary. `cmd/admin` remains
a second main package and is installed separately.

## Request path

1. `chi` matches the route. Global middleware resolves the client address, recovers
   panics, compresses responses and logs the request. CORS is installed only when
   the allowlist is non-empty.
2. `/health` is handled before the rate limiter. Everything under `/api/v1` passes
   through the Redis rate limiter.
3. Public auth routes decode a bounded JSON body, validate it with
   `go-playground/validator`, and call the user service.
4. Protected routes run `AuthMiddleware`, which validates the access JWT and
   confirms that its JTI is still the current access credential in Redis.
   Administrator routes then resolve the user's role from PostgreSQL through
   `AdminMiddleware`.
5. Use cases enforce ownership and lifecycle rules, then call repository
   interfaces.
6. Repositories execute sqlc queries through a `pgx` pool.
7. Handlers write `{"success":true,"data":...}` or
   `{"success":false,"error":"..."}`. `204` responses have no body.

Validation failures return `400`, a missing or invalid access token `401`, an
insufficient role or rejected Origin `403`, a missing task `404`, a duplicate
email `409`, a body over the limit `413`, a non-JSON media type `415`, a rate
limit breach `429`, and an unavailable Redis session or rate-limit store `503`
under the default fail-closed policy.

## HTTP surface

| Method | Path | Authentication | Success |
|---|---|---|---|
| `GET` | `/health` | none | `200 {"status":"ok"}` |
| `POST` | `/api/v1/auth/register` | none | `201` auth response |
| `POST` | `/api/v1/auth/login` | none | `200` auth response |
| `POST` | `/api/v1/auth/refresh` | refresh cookie | `200` auth response |
| `POST` | `/api/v1/auth/logout` | refresh cookie | `204` |
| `GET` | `/api/v1/users/me` | Bearer access token | `200` user |
| `GET` | `/api/v1/tasks` | Bearer access token | `200` task list |
| `POST` | `/api/v1/tasks` | Bearer access token | `201` task |
| `GET` | `/api/v1/tasks/{taskID}` | Bearer access token | `200` task |
| `PUT` | `/api/v1/tasks/{taskID}` | Bearer access token | `200` task |
| `DELETE` | `/api/v1/tasks/{taskID}` | Bearer access token | `204` |
| `GET` | `/api/v1/admin/users` | Bearer plus current admin role | `200` user list |
| `GET` | `/api/v1/admin/tasks` | Bearer plus current admin role | `200` task list |
| `GET` | `/api/v1/admin/users/{userID}/tasks` | Bearer plus current admin role | `200` user and task list |
| `PUT` | `/api/v1/admin/users/{userID}/promote` | Bearer plus current admin role | `200` user |

Task list and create routes accept both `/api/v1/tasks` and `/api/v1/tasks/`.
The full field schema and error examples are in `docs/openapi.yaml`.

## PostgreSQL state

| Table | Important columns and constraints |
|---|---|
| `users` | `id` UUID primary key, unique `email`, `password_hash`, `role` constrained to `user` or `admin`, timestamps. Migration `000004` adds a unique index on `LOWER(BTRIM(email))` and rewrites existing rows to the canonical form. |
| `tasks` | `id` UUID primary key, `user_id` foreign key to `users` with cascade delete, `title`, optional `description`, `status` constrained to `pending`, `in_progress` or `completed`, optional `due_date`, timestamps. |
| `schema_migrations` | golang-migrate bookkeeping. Integration tests refuse a dirty schema or a version other than 4. |

The application normalises email with `strings.ToLower(strings.TrimSpace(...))`
before lookup and insert. The database applies the same rule through its unique
index, so two spellings of one address cannot create two accounts. Passwords are
bcrypt hashes. The `password_hash` field is tagged `json:"-"` and is never
returned by a handler.

## Redis state

| Key | Contents | Lifetime |
|---|---|---|
| `auth:session:<sid>` | JSON session with `user_id`, current `role`, current `access_jti`, current `refresh_jti`, `consumed_refresh_jtis` and `expires_at`. | Time remaining in the family's absolute expiry. |
| `ratelimit:<scope>:<client IP>` | Integer request counter. | The configured window, set on the first increment. |

Rotation is a Lua script. It compares the presented refresh JTI with the current
one, replaces both JTIs, appends the consumed JTI, and rewrites the key with the
remaining family TTL. Presenting a JTI already in `consumed_refresh_jtis` deletes
the key and reports reuse. This is the only place where a refresh token becomes
invalid for the whole family.

The rate limiter uses one Lua increment-and-expiry script per request. `/api/v1`
uses the configured scope, and `/api/v1/auth` appends `:auth`, so login attempts
do not consume the general route budget. `OPTIONS` requests bypass the counter.

## Token and cookie model

- HS256 only. The parser rejects any other signing method, a missing `exp`,
  `nbf` or `iat`, the wrong issuer or audience, and a token whose `token_use`
  does not match the route.
- Access and refresh tokens carry `user_id`, `role`, `token_use`, `sid`, `jti`,
  issuer, audience, subject, `iat`, `nbf` and `exp`.
- The access token is returned in JSON and kept only in frontend memory. The
  refresh token is never returned in JSON. It is a host-only, HttpOnly,
  `SameSite` cookie scoped to the configured auth path.
- Protected routes reject refresh tokens. The refresh endpoint reads only the
  cookie. `Origin` must equal an allowlisted origin or the request Host, and a
  request without `Origin` is accepted only when `SameSite=None` is not in use.
- Rotation keeps the family's absolute expiry. A new login creates a new family.
- Logout revokes the family and clears the cookie.

The React client restores a session by calling refresh on load. Concurrent
requests share one refresh promise inside a tab, and tabs coordinate through Web
Locks and `BroadcastChannel`. A transient refresh failure keeps the existing
in-memory access token; a `401` from refresh clears it.

## Build and static serving

`go build .` produces the API binary. The Makefile writes it to
`build/aegis-api`; the container writes `/app/api`. `go install
github.com/Sifr-Dev/Aegis@latest` writes `Aegis` to `$(go env GOPATH)/bin`
because the install name comes from the last element of the module path.

The frontend is a separate Vite build:

```sh
cd frontend
npm ci --ignore-scripts
npm run build
```

The result is `frontend/dist`. At startup `main.go` checks for that directory
relative to the process working directory. When it exists, the router serves
files from it and falls back to `index.html` for client-side routes. When it does
not exist, the API runs without a UI. The frontend is not embedded in the Go
binary, so a deployment that moves the binary must also move or rebuild the
`frontend/dist` tree beside the working directory.

`docker compose` builds the frontend in a Node stage, copies `dist` into the Go
build stage, and runs the resulting binary with `/app` as the working directory.
The Compose stack starts PostgreSQL, Redis, a one-shot migration container and the
API. The `frontend-dev` service is a Vite hot-reload container and is not part of
the production path.

## Configuration boundary

Configuration is read from environment variables. In non-production
environments a local `.env` file may fill values that are not already set.
Injected variables always win, and production processes do not read `.env` at
all. `Config.Validate` rejects a short or placeholder `JWT_SECRET`, a refresh
lifetime not longer than the access lifetime, non-positive limits, wildcard or
malformed CORS origins, malformed proxy CIDRs, an invalid SameSite value, and
`SameSite=None` without `Secure`. Production also requires `AUTH_COOKIE_SECURE`.

The administrator command reads only `DATABASE_URL`, `ADMIN_EMAIL`,
`ADMIN_PASSWORD` and `ADMIN_NAME`. It does not load the API secret or cookie
settings. A partial database config is valid because `internal/infra/db` keeps
pgxpool defaults when a pool value is zero.
