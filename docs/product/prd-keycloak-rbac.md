# PRD: Keycloak-based Staff Authentication & RBAC

- **Slug:** `keycloak-rbac`
- **Status:** ready
- **Owner:** bedul · **Created:** 2026-12-08 · **Last updated:** 2026-12-08
- **Links:** `brd-coffeeshop.md` · `../design/implementation-workflow.md`

## Problem

Staff authentication and RBAC are custom: one `users.role` SMALLINT (admin/cashier),
a hardcoded policy in the router, no role management API, and role changes in
the database do not affect a token until it expires. There is no IdP, SSO, MFA,
or audit of role changes. This is not enterprise-grade authorization.

## Why now

The backend is functionally complete; RBAC is the weakest layer. Keycloak is
already scaffolded in compose (profile `auth`). Replacing custom staff auth with
Keycloak gives role management, token lifecycle, SSO/MFA readiness, and dynamic
role changes without redeploying the API.

## Users and context

| User | Situation | Gets done |
|---|---|---|
| Admin | Owner/manager | Logs in, manages roles in Keycloak, uses admin API |
| Cashier | Floor staff | Logs in, uses staff API |
| Customer | Seated, scans QR | **Unchanged** — table session, no Keycloak account |
| Operator | DevOps | Imports/updates realm, rotates client secret |

## Scope

**In scope**
1. Keycloak realm `coffeeshop` imported at startup: realm roles `admin`,
   `cashier`; confidential client `coffeeshop-api` (Direct Access Grants);
   test users `bimbim` (admin) and `budi` (cashier).
2. Backend validates Keycloak access tokens: RS256 signature via JWKS,
   `iss`, `exp`, `azp = coffeeshop-api`. No local password verification.
3. Roles are read from `realm_access.roles`; the existing router guards
   (`RequireStaff`, `RequireRole`) keep working, now over Keycloak roles.
4. Local `users` table remains as the **profile** table for order/payment FKs;
   adds `keycloak_sub`. First successful call links Keycloak `sub` to the local
   row by email. **No auto-provisioning**: an unknown staff email is 403.
5. `POST /auth/login` becomes a thin proxy to Keycloak's token endpoint
   (password grant) and keeps returning `{token, expires_at, user}`.
6. Role changes are done in Keycloak and take effect on the next token.
7. Customer table sessions remain the custom JWT (`table_session`) — Keycloak
   is for staff only.

**Non-goals**
- Customer accounts, social login, MFA enforcement (available in Keycloak, not
  mandated by the API).
- Multi-tenant / multi-branch.
- Replacing the local `users` table (FKs to orders/payments stay).
- Refresh-token storage or a BFF session cookie (access tokens only, short TTL).

## Functional requirements

- FR-1 Realm import creates roles, the client, and the two test users.
- FR-2 The API rejects a staff token it cannot verify (signature/iss/exp/azp) with 401.
- FR-3 A verified token with no recognized role (`admin`/`cashier`) is 403.
- FR-4 A verified token whose email is not a provisioned local user is 403.
- FR-5 `RequireRole(admin)` rejects `cashier` with 403 at the boundary.
- FR-6 `/auth/login` returns a Keycloak access token on valid credentials and 401 on invalid.
- FR-7 A role change in Keycloak is reflected after the token expires (TTL 5 min) or is revoked.
- FR-8 Customer endpoints require a table session, not a Keycloak token (and vice versa).

## Acceptance criteria

### AC-1 Staff login (happy)
**Given** Keycloak is up and `bimbim` exists with role admin
**When** `POST /auth/login {email, password}` is called
**Then** 200 with `data.token`, and `GET /api/v1/orders` with it returns 200.

### AC-2 Wrong password (invalid)
**Given** a valid email and a wrong password
**When** login is called
**Then** 401 and no token.

### AC-3 Role boundary (permission)
**Given** a `budi` (cashier) token
**When** an admin-only route (e.g. `POST /api/v1/products`) is called
**Then** 403 and nothing is written.

### AC-4 Unprovisioned staff (permission)
**Given** a valid Keycloak token whose email has no local `users` row
**When** any staff route is called
**Then** 403 `account not provisioned`.

### AC-5 Customer isolation (permission)
**Given** a Keycloak staff token
**When** `GET /api/v1/customer/menu` is called
**Then** 401 (customer routes require a table session, not a staff token).

### AC-6 Token verification (invalid)
**Given** a token signed by another issuer, or an expired token
**When** a staff route is called
**Then** 401.

### AC-7 Dynamic role change
**Given** an admin role removed from `bimbim` in Keycloak and a new token issued
**When** an admin-only route is called
**Then** 403 (old tokens remain valid only until TTL).

## Non-functional

- Access token TTL 5 minutes; clock skew 30 s.
- JWKS cached 5 minutes; refresh on unknown `kid`.
- Keycloak client secret from env; never committed in production.
- `/health` unchanged (DB/Redis). Keycloak outage surfaces at login/validation
  (401/503), not as an API crash.
- No secrets or tokens in logs; request id still joins logs.

## Constraints

- Existing `/api/v1` contract and router guards stay.
- Issuer is pinned by `KC_HOSTNAME` (`http://localhost:8081/realms/coffeeshop`);
  JWKS/token URLs inside compose use the internal `http://keycloak:8080`.
- Compose starts Keycloak by default (`make up`).
- Fresh Keycloak DB requires `make reset` (Postgres init creates `keycloak_db`).

## Open questions

| Question | Owner | Blocks? |
|---|---|---|
| Add refresh-token flow for the future frontend? | dev | No (access token only for now) |
| Enforce MFA for admins? | ops | No (Keycloak setting) |
| Add audience mapper vs. `azp` check? | dev | No — decision: `azp` check |

## Decisions

| Date | Decision | Why |
|---|---|---|
| 2026-12-08 | Keycloak for staff, custom table session for customers | Customers are anonymous/table-scoped; no IdP account needed |
| 2026-12-08 | Keep `POST /auth/login` as a proxy | Preserves the API contract and the smoke test |
| 2026-12-08 | No JIT provisioning of staff | A valid Keycloak user must already be a provisioned employee |
| 2026-12-08 | Validate `azp`, not `aud` | Keycloak reliably sets `azp`; avoids a realm mapper dependency |
| 2026-12-08 | Keep local `users` as profile | Orders/payments FK to it; identity provider ≠ app profile |

## How we will know it worked

- Staff login works through Keycloak; admin/cashier boundaries hold (403 matrix).
- Removing a role in Keycloak drops access after the token TTL.
- No password hashes checked by the API anymore (`bcrypt` removed from identity).
