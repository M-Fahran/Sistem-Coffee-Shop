# Implementation Workflow — Modular Monolith

- **Slug:** `coffeeshop`
- **Status:** in progress
- **Owner:** bedul · **Created:** 2026-12-08 · **Last updated:** 2026-12-08
- **Input:** `../product/brd-coffeeshop.md`
- **Reference pattern:** `internal/modules/catalog/` (the one completed module)

## 0. Baseline (measured, not assumed)

The working tree is mid-migration: legacy layer-first files are deleted
(`internal/controller`, `internal/service`, `internal/repository`, `internal/entity`
largely removed), `internal/modules/` is untracked new work, and the router still
imports deleted packages. The build currently fails.

```
go build ./...   (golang:1.25 container, 2026-12-08)
  internal/modules/catalog/ordering/module.go:1:1: expected 'package', found 'import'
  internal/modules/catalog/ordering/internal/repository.go:2:1: expected 'package', found catalogorders
  internal/modules/identity/internal/entity.go:1:1: expected 'package', found 'EOF'
  found packages table (api.go) and internal (entity.go) in /src/internal/modules/table
```

The first three are unfinished drafts (one is an empty file, one a misplaced
`package` clause). The fourth is a file at the module root declaring
`package internal`. None are design failures; they are an interrupted edit.

**Rule for this workflow: behaviour is preserved until a slice explicitly
changes it. Each slice ends with a green build and evidence.**

### Progress (2026-12-08)

| Slice | Status | Evidence |
|---|---|---|
| 0 — Restore green build | **done** | `go build ./...` exit 0; dead `catalog/ordering` sketch removed (superseded) |
| 1 — Finish + wire `table` | **done** | `handler.go`, `module.go`, `types.go` added; `entity.go` moved into `internal/`; routes mounted |
| 2 — Wire `identity` | **done** | `entity.go`, `request.go`, `types.go` filled; module mounted; legacy auth layer bypassed |
| 3 — `ordering` module | **done** | legacy order stack ported to `internal/modules/ordering/internal`; customer + staff order routes mounted |
| 4 — payment lifecycle | **done** (folded into ordering) | cash settle + gateway webhook mounted; exactly-once verified |
| 5 — `notification`/outbox | **done** | outbox repo + worker are a module, started in bootstrap; invoices delivered |
| 6 — Keycloak RBAC | **done** | realm import; JWKS token validation; roles from `realm_access`; local users linked via `keycloak_sub` |

**Verification (measured 2026-12-08):**
- `go build ./...` → BUILD_OK; `go vet ./...` → VET_OK; `go test ./...` → TEST_OK.
- Runtime, against real Postgres + Redis (compose) with seeded data:
  `go test -tags smoke ./internal/smoke` → PASS. It covers login, 401 boundary,
  admin order list, QR→session, menu, order create, **idempotent retry (same
  order id)**, cash settle → `confirmed`, and **duplicate webhook → one
  transition**.
- Outbox: three invoice jobs reached `status=done`; worker logged
  `invoice sent` for each (log mailer).

**Migration bug fixed:** the working copy of
`cmd/migration/000002_payment_gateway.up.sql` contained the *down* (DROP)
statements, so `payment_ref_seq`, `order_number_seq`, `outbox_jobs` and
`webhook_events` were never created. Restored the correct UP from git HEAD and
re-ran `migration reset` + seed.

### Decision update (2026-12-08)

Payment is **not** a separate module. `orders` and `payment_transactions` change
in the same SQL transaction (status + stock + outbox job), so they live together
in `internal/modules/ordering`. `notification` depends on it only through
`ordering.ReadAPI`; `table` exposes `table.Reader` for the table number. This is
the modular-monolith boundary that keeps atomicity intact.

## 1. Architecture decision (ADR-lite)

**Decision:** a modular monolith — one deployable, modules with hard internal
boundaries — over microservices.

**Why:** one team, one deploy, one database. The cost of services (network,
versioning, eventual consistency, ops) buys nothing at this size. The seams that
matter are module boundaries and explicit APIs, and those are enforceable in one
process.

**How the boundary is enforced (from the catalog reference):**

| Rule | Mechanism |
|---|---|
| A module is its own composition root | `module.go` with `NewModule(...)` and `Register*Routes(...)` |
| Internals are unreachable | everything under `internal/`; the compiler enforces it |
| Cross-module access only via a narrow surface | `api.go` (interfaces + free functions) and `types.go` |
| No import cycles | dependency direction below; a cycle is a design bug, not a workaround |
| Shared infrastructure is not a module | `internal/support/*` (httpx, cache, token, exception, mailer, worker) |
| HTTP wiring is composed once | `internal/router` mounts module route groups |

**Dependency direction (arrows = "may import"):**

```
identity  ←  table  ←  ordering  →  catalog(orders API)
                                   ↓
                                payment  →  notification (via outbox)
```

- `catalog` is leaf-ish and already done.
- `ordering` depends on the `catalog/orders` API and `payment` opener.
- `payment` depends on `ordering`'s state machine, not the reverse.
- `notification` is triggered by events (outbox), not synchronous calls.

## 2. Definition of Done — every slice

A slice is done when **all** hold:

1. `go build ./...` and `go vet ./...` pass in the `golang:1.25` container.
2. At least one runnable check exists for the new behaviour (`go test ./...`).
3. Routes are registered through the module's `Register*Routes`, not the router's
   legacy wiring.
4. The legacy code the slice replaces is deleted (no two owners).
5. No new import cycles; `go list -deps` direction respected.
6. A smoke call against the running stack (compose) returns the expected status.

## 3. Verification harness (the project has no host Go)

```sh
# build + vet + test in a clean container
docker run --rm -e GOFLAGS=-buildvcs=false -v "$PWD":/src:z -w /src golang:1.25 \
  sh -c 'go build ./... && go vet ./... && go test ./...'

# full stack, then smoke
docker compose up -d --build
curl -s localhost:8080/api/v1/... | jq .
```

**Evidence rule:** "it builds" means the command output, pasted, not a claim.

## 4. Slice plan

Ordered by dependency and risk. Each slice is independently shippable.

### Slice 0 — Restore a green build (no behaviour change)
- Fix the four build errors: real `package` clauses, move `table/entity.go`
  into the `internal` package, fill or remove the empty identity entity.
- **Remove** the non-compiling `catalog/ordering/` sketch (pseudocode) rather
  than guess its design — it is superseded by the real `ordering` module built
  in Slice 3.
- Exit: `go build ./...` passes.

### Slice 1 — Finish and wire the `table` module
- Move `entity.go` into `internal/`; add `module.go` (composition root) and the
  handler/routes the module still lacks.
- Router: replace legacy `qr`/`table` controllers and the table service with
  `table.NewModule(...)`; mount public QR-session route and admin table routes.
- Exit: QR session + admin table CRUD work through the module; legacy table
  files gone.

### Slice 2 — Wire the `identity` module, retire the legacy user layer
- Fill `identity/internal/entity.go`; add `module.go` if absent.
- Router: replace legacy `UserHandler`/`UserService`/`UserRepository` with the
  identity module's auth routes.
- Exit: login/logout/refresh through the module; legacy auth files gone.

### Slice 3 — `ordering` module (real implementation)
- Implement from the legacy `ordersService`/`ordersRepository` into
  `modules/ordering` following the catalog pattern.
- Prices snapshotted on the order (BRD FR-4.2); explicit status machine
  (FR-4.4); idempotent create (FR-4.5, AC-4).
- Exit: order create/list/detail through the module; tests for idempotency and
  illegal transitions.

### Slice 4 — `payment` module
- Online charge + signed webhook; exactly-once transition (AC-5); cash
  settlement (FR-5.1); stock correction on failure (FR-5.4).
- Exit: double-delivered webhook produces one transition (test).

### Slice 5 — `notification` / outbox
- Outbox worker drains invoice emails; retries; no duplicates (FR-6).

## 5. Risks

| Risk | Mitigation |
|---|---|
| Behaviour drift during migration | Slice keeps the legacy implementation as the source of truth; port logic, then delete |
| Transaction boundaries lost in module split | Ordering/payment own their transactions; no cross-module transaction |
| Auth middleware order changes | Middleware order is behaviour — table in `go-http.md`; assert with an unauth'd request per group |
| Overbroad slices | Each slice ships green and is revertible |
| Draft code mistaken for finished code | Slice 0 parks drafts explicitly; no guessing |

## 6. Gates

- **Definition of Ready:** BRD acceptance criteria are testable (met for the ACs
  listed; open questions Q1–Q3 do not block Slices 0–2).
- **Dev → QA handoff:** after each slice, hand QA the slice's ACs and the
  container build/test output.
