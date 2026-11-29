# Limits

**English** | [العربية](ar/limits.md)

This page records what Aegis does not do and where its current behaviour stops.
It is a description of the shipped code, not a roadmap.

## Security posture

- The project has not had an independent security audit. Treat it as a readable
  reference, not as certified authentication infrastructure.
- Refresh and logout use `SameSite` plus exact `Origin` validation. There is no
  double-submit CSRF token. A deployment that cannot use those browser controls
  must add a token before widening the cookie policy.
- The JWT signing secret is a single HS256 key. There is no key ID, rotation
  window or overlapping verification key, so changing `JWT_SECRET` invalidates
  every live access and refresh token at once.
- Registration accepts any unused email address. There is no email verification,
  invitation requirement or domain allowlist.
- Password rules are length based: at least 8 bytes on registration, at least 12
  bytes and at most 72 bytes for the administrator command. There is no
  composition rule, breached-password check or password history.
- Login has no account lockout or per-account backoff. The only brake is the
  Redis fixed-window limit keyed by client IP.
- Reuse of a consumed refresh token revokes the family, but nothing notifies the
  account owner or an operator. There is no admin audit log for reuse events,
  promotions or other role changes.
- The service does not set security headers such as HSTS, CSP or
  `X-Content-Type-Options`. A reverse proxy or CDN should add them.

## Account and session flows

- No password change, password reset, email verification, MFA or account
  deletion flows.
- No account owner screen for listing or revoking refresh families. Logout
  revokes only the family carried by the current cookie.
- No endpoint to demote an administrator. Promotion is one way through the HTTP
  API; reversing it requires a database update.
- No session limit per user. Every login creates a new family and all of them
  remain valid until their absolute expiry or explicit logout.
- No device or user-agent metadata is stored with a session.

## Data and query behaviour

- Task and admin lists are unpaginated. `TaskFilter` carries `Limit` and `Offset`
  fields, but the current repository queries do not apply them.
- There is no task search, sorting or status filter in the HTTP layer.
- The admin user list returns every account. There is no filtering or cursor.
- The rollback for migration `000004` drops the canonical index and the role
  constraint, but it cannot reconstruct the email spelling or role value that
  existed before normalisation.
- The schema is applied by an external `migrate` invocation. The API binary does
  not run migrations on startup.

## Rate limiting and availability

- The limiter is a fixed-window counter, not a sliding window or token bucket.
  A burst at a window boundary can consume two windows' worth of requests.
- Limits are per client IP and per scope. There is no per-account, per-route or
  per-method budget beyond the separate auth namespace.
- If Redis is unavailable, the default policy rejects requests that need the
  session store or rate limiter with `503`. `RATE_LIMIT_FAIL_OPEN=true` changes
  only the rate limiter, not session validation.
- `/health` reports process liveness. It does not check PostgreSQL or Redis, and
  there is no separate readiness endpoint. A process whose dependencies fail
  after startup can still answer `/health`.
- There is no request ID, distributed trace, metrics endpoint or structured
  error budget. Logs are `slog` output from the process.

## Frontend

- The client is a single-page application with no server rendering.
- The access token lives in memory by design, so a full reload always performs a
  refresh round trip before protected data can load.
- Browser coordination is covered by Node tests and one mocked Playwright flow.
  There is no real multi-browser end-to-end test.
- The UI has no internationalisation layer. The English and Arabic READMEs do
  not imply a translated application.
- Static assets are served from `frontend/dist` with an SPA fallback. The binary
  does not embed them, and there is no separate asset cache configuration or
  content-hash purge step beyond Vite's hashed filenames.

## Interface and integration

- The TypeScript API types are written by hand. There are no types generated
  from `docs/openapi.yaml`, and the running server does not validate requests
  against the schema.
- There is no OAuth, OpenID Connect, SAML, SCIM or multi-tenant model. Aegis
  manages local accounts only.
- There is no webhook, event stream or outbox for account and task changes.
- There is no load benchmark for the auth, task or admin routes. The published
  test counts describe correctness coverage, not throughput.

## Verification gaps

- `cmd/admin`, the root composition package, `internal/domain`,
  `internal/infra/logger`, `internal/repository` and generated sqlc code have no
  unit tests.
- Integration tests require a clean schema at version 4 and real PostgreSQL and
  Redis instances. Without those services the six integration tests are skipped.
- The container job checks that the image starts, migrations apply, registration
  works, the refresh token stays out of JSON and the protected profile responds.
  It does not exercise every admin or task route.
- CI runs formatting, `go vet`, the Go race suite, migrations, sqlc drift,
  container smoke tests, frontend unit tests, the frontend build, Playwright and
  `npm audit`. It does not run a fuzzer, a static security analyser or a load
  test.
