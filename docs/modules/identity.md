# identity module

- **verified:** 2026-12-08 · **code:** `internal/modules/identity/`
- **owns:** staff authentication (Keycloak) and the local staff profile mapping.

## Public surface

| Symbol | Purpose |
|---|---|
| `identity.API` | `RequireStaff()`, `RequireRole(roles ...Role)` — middleware |
| `identity.UserID(c)` | local `users.id` (the profile row) from the token |
| `identity.RoleName(c)` | primary role `"admin"` / `"cashier"` |
| `identity.Role` + `RoleAdmin`, `RoleCashier` | alias of `config.UserRole` |

## HTTP routes

| Group | Method + path |
|---|---|
| public | `POST /auth/login` — proxy to Keycloak's password grant |
| staff | `POST /auth/logout` — 204; access tokens are short-lived and stateless |

## Identity provider

Keycloak realm `coffeeshop` (imported from `deploy/keycloak/realm/`):

- realm roles `admin`, `cashier`; client `coffeeshop-api` (confidential,
  Direct Access Grants) with a fixed dev secret.
- access token: RS256, TTL 5 min. The API validates **signature via JWKS**,
  `iss`, `exp`, and `azp == coffeeshop-api`. It never checks passwords.
- roles are read from `realm_access.roles` on every request.

## Local profile mapping

`users` remains the profile table because `orders` / `payment_transactions`
reference it. The API resolves a token to an existing employee:

1. `keycloak_sub` (= token `sub`); else
2. by email, then link `keycloak_sub` for next time.

A valid Keycloak token with **no local employee row is 403**
(`staff account not provisioned`); disabled or role-less → 403. There is no
auto-provisioning.

## Invariants (do not break)

- The API never verifies passwords; `/auth/login` is a thin Keycloak proxy that
  returns `{token, expires_at, user}`.
- Authorization uses Keycloak roles, not `users.role` (that column is legacy
  profile data).
- Role changes in Keycloak take effect on the next token (TTL), or on revocation.
- Customer routes require a `table_session`, never a Keycloak token; a staff
  token there is 401.
- Token `azp` must equal the client id; `iss` is pinned by `KC_HOSTNAME`.

## Key files

- IdP client: `internal/keycloak.go` (JWKS cache, verify, password grant)
- Logic: `internal/service.go` (login, authenticate, resolve, role mapping)
- Middleware/accessors: `internal/auth.go`
- HTTP: `internal/handler.go`, `internal/request.go`, `internal/routes.go`
- Wiring: `module.go`; config: `internal/config/keycloak.go`
- DB: `internal/repository.go`, `internal/entity.go`; migration `000003_keycloak_sub`

## Gotchas

- Issuer is host-facing (`http://localhost:8081/...`); inside compose the
  JWKS/token URLs use the internal `http://keycloak:8080` — set via env.
- Keycloak creates its own `keycloak_db`; on a pre-existing Postgres volume run
  `make reset` once so the init script creates it.
- The old local JWT/revocation path is gone for staff; `support/token` and the
  revocation store remain in use by `table` sessions only.
