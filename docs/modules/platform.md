# platform — config, router, middleware, support

- **verified:** 2026-12-08 · **code:** `internal/config`, `internal/router`,
  `internal/middleware`, `internal/support/*`, `cmd/*`

Shared infrastructure. Not a module: it has no domain tables and no routes of
its own (the router only composes module routes).

## Pieces

| Path | Owns |
|---|---|
| `config/` | env loading + validation; `Pool`/`RedisClient` aliases; enums (`UserRole`, `PaymentMethod`, `PaymentStatus`, `OrderStatus`, `OrderSource`, `JobType`, `JobStatus`); DSN builders |
| `router/` | single composition root: builds `httpx.RouteGroups` (public/customer/staff/admin), mounts modules, returns an error; owns `/health` |
| `middleware/` | `RequestID` (`X-Request-ID` in context + response header), structured `AccessLog`, sliding-window rate limiter (`RateLimit*`, per user id or IP) |
| `support/httpx` | `RouteGroups`, `Claims`/`Revoker`, `BearerToken`, `Abort`, `IsRevoked` (fail-open), `Get[T]` |
| `support/cache` | `RevocationStore` (jti denylist + epoch), `IdempotencyStore` (`Claim/Commit/Release`, `ErrInProgress`) |
| `support/token` | `Signer`: HS256, per-purpose derived key, requires iss/aud/exp |
| `support/payment` | `Gateway` interface, `FakeGateway` (dev), `MidtransGateway` |
| `support/mailer` | `Mailer` interface, `SMTPMailer`, `LogMailer`, `RenderInvoice` |
| `support/exception` | `Exception` + constructors (`BadRequest`, `NotFound`, `Conflict`, `Internal`, …), `ErrorHandler`, `Validation` |
| `support/response` | response envelope (`OK`, `Created`, `NoContent`, `Paginated`) |
| `cmd/bootstrap` | dependency wiring, server timeouts, worker start, graceful shutdown |
| `cmd/api` | entrypoint → `bootstrap.Run()` |
| `cmd/migration` | `.up/.down.sql` runner (`reset` drops then re-creates) |
| `cmd/seeder` | destructive deterministic dev seed (`bimbim@coffeeshop.id` admin, `budi@…` cashier, password `password123`) |

## Invariants (do not break)

- **Middleware order is behaviour:** recovery → error handler → (per group) auth
  → role → rate limit. The router is the only place groups are built.
- **Two token families:** `staff_access` and `table_session` use different derived
  keys; never accept one where the other is expected.
- **Revocation is fail-open:** if Redis is down, requests continue (logged).
- **Errors:** handlers return errors via `c.Error`; `exception.ErrorHandler`
  writes the envelope. Do not `c.JSON(500, …)` in handlers.
- **Rate limiters** are per user id when authenticated, else per IP.
- **Every response carries `X-Request-ID`**; access, error, and panic logs include
  `request_id`, so logs join across a request.
- **`/health`**: 200 `ok` when DB and Redis respond; 503 `unavailable` when the DB
  is down; 200 `degraded` when only Redis is down (app stays up, fail-open
  revocation).
- Money is integer rupiah; timestamps UTC.

## Keycloak (staff identity)

- Realm `coffeeshop` is imported from `deploy/keycloak/realm/`; it defines realm
  roles `admin`/`cashier`, the confidential client `coffeeshop-api` (Direct
  Access Grants), and test users `bimbim` (admin) / `budi` (cashier).
- Config (`internal/config/keycloak.go`), all overridable:
  `KEYCLOAK_ISSUER` (iss), `KEYCLOAK_JWKS_URL`, `KEYCLOAK_TOKEN_URL`,
  `KEYCLOAK_CLIENT_ID`, `KEYCLOAK_CLIENT_SECRET`.
- The API validates RS256 tokens via JWKS (`iss`, `exp`, `azp`); it never checks
  passwords. `/auth/login` proxies the password grant.
- `users` stays as the local profile (FKs); `keycloak_sub` links it. A valid
  token with no provisioned employee is 403.
- Customer table sessions are independent of Keycloak.
- Compose starts Keycloak with the API (`make up`). On a pre-existing Postgres
  volume, run `make reset` once so `keycloak_db` is created.

## Verification harness (Docker)

```sh
docker run --rm -e GOFLAGS=-buildvcs=false -v "$PWD":/src:z -w /src golang:1.25 \
  sh -c 'go build ./... && go vet ./... && go test ./...'
# end-to-end against a running stack + seeded DB:
docker run --rm --network=host -v "$PWD":/src:z -w /src golang:1.25 \
  go test -tags smoke ./internal/smoke -v
```

## Gotchas

- `GOFLAGS=-buildvcs=false` is required when the Docker container user differs
  from the repo owner (rootful Docker); the project image sets it in `Containerfile`.
- `.dockerignore` (not `.containerignore`) controls the Docker build context and
  excludes `.env` — keep that exclusion.
