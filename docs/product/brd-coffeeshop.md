# BRD: Coffee Shop Table-Ordering System (QR)

- **Slug:** `coffeeshop`
- **Status:** ready (brownfield; formalises the existing in-progress system)
- **Owner:** bedul · **Created:** 2026-12-08 · **Last updated:** 2026-12-08
- **Links:** `../design/implementation-workflow.md` · ADRs in `../design/` · QA plan: `../qa/test-plan-coffeeshop.md` (to be written)

> This document is the business contract for the product. It is deliberately
> behaviour-oriented: nothing here names a table, a library or a handler. The
> implementation that satisfies it is described in the implementation workflow.

## 1. Problem

A dine-in café takes orders verbally or on paper tickets. This produces wrong
orders, slow table turnover, no live view of what the kitchen and cashier owe,
and no reliable record for reconciliation. The cost is re-made drinks, lost
tickets, and an owner who cannot answer "how did today go?" without guessing.

Customers want to order from their own phone at the table, without flagging a
waiter.

## 2. Business goals

| Goal | Signal |
|---|---|
| Faster, error-free ordering | Order placed without staff re-entry; fewer corrections |
| Live operational visibility | Staff see every open order and its state from one screen |
| Cash reconciliation | Every cash order has a recorded settlement; the day totals |
| Zero paper tickets | Orders exist only in the system |

**Non-goal:** replace the POS hardware, or run accounting. This system is the
ordering and settlement layer, not the ledger.

## 3. Users and context

| User | Situation | Getting done |
|---|---|---|
| **Customer** | Seated, phone in hand | Scan the table QR, browse the menu, order, pay |
| **Cashier** | Front counter / floor | See open orders, take payment, close table sessions |
| **Admin** | Owner / manager | Manage the menu, prices, tables and QR codes; see orders |
| **System** | Background | Send invoice email; call the payment gateway; expire stale sessions |

## 4. Scope

**In scope**

1. Identity and access: staff/admin login; customer access via a table session.
2. Tables and QR sessions: a table has a rotating QR token; a customer session is
   bound to a table and expires.
3. Catalog: categories, products, addons, availability, prices.
4. Ordering: build a cart within a table session, place an order, track status.
5. Payment: cash settlement by staff, or online charge via a gateway with
   webhook confirmation; idempotent under retries.
6. Notifications: invoice email after a paid order.
7. Administration: CRUD for catalog and tables, order lookup, session control.
8. Platform: rate limiting, request correlation, structured logs, health.

**Non-goals (explicit)**

- Customer accounts, loyalty points, or saved carts across visits.
- Inventory forecasting; only stock decrement/restore on order lifecycle.
- Multi-tenant / multi-branch. One café, one database.
- Native mobile apps; the customer surface is mobile web.
- Customer accounts in Keycloak; customers use only a table session.

## 5. Functional requirements

### FR-1 Identity and access
- FR-1.1 Staff/admin authenticate through Keycloak and receive a scoped access
  token (realm roles: admin, cashier).
- FR-1.2 A customer obtains access only by presenting a valid table QR token.
- FR-1.3 Sessions can be revoked; revocation takes effect before the token expires.
- FR-1.4 Role and table-session checks happen at the API boundary, not the UI.

### FR-2 Tables and QR sessions
- FR-2.1 Admin creates, updates, deletes and lists tables.
- FR-2.2 Each table has a QR token; admin can rotate it (old QR stops working).
- FR-2.3 A customer session is bound to one table and has an expiry.
- FR-2.4 Staff can end all sessions for a table (close the table).

### FR-3 Catalog
- FR-3.1 Admin manages categories, products and addons (create/read/update/delete).
- FR-3.2 Products belong to a category and may have addons with their own price.
- FR-3.3 Staff and customers see only active/available items.
- FR-3.4 Deleting an item referenced by an order must not corrupt history.

### FR-4 Ordering
- FR-4.1 A customer builds a cart of products and addons within a table session.
- FR-4.2 Placing an order records the items, quantities, unit prices and total at
  that moment (prices are snapshotted, not looked up later).
- FR-4.3 Cashier can create an order on behalf of a table.
- FR-4.4 An order moves through an explicit status machine; illegal transitions
  are rejected.
- FR-4.5 Order creation is idempotent for a repeated request with the same key.

### FR-5 Payment and settlement
- FR-5.1 Cash: staff records settlement; the order becomes paid and the table
  session may be closed.
- FR-5.2 Online: a charge is created with the gateway; redirect/notification is
  returned to the customer.
- FR-5.3 Webhook: a signed gateway notification transitions the order exactly
  once, even if delivered twice.
- FR-5.4 A failed or expired payment leaves the order in a retryable state; the
  stock effect is corrected.
- FR-5.5 A payment provider has no authority over the order state beyond the
  transitions it is allowed to drive.

### FR-6 Notifications
- FR-6.1 A paid order produces an invoice email to the customer.
- FR-6.2 Delivery is asynchronous and retried; a mail outage never blocks the
  order.
- FR-6.3 Email failures are visible (logged with the order id) and do not
  duplicate on retry.

### FR-7 Administration and operations
- FR-7.1 Admin lists and filters orders; staff sees the orders for the floor.
- FR-7.2 Sensitive endpoints are rate-limited per identity.
- FR-7.3 Every response carries a request id; logs join on it.
- FR-7.4 The service exposes a health signal that reflects DB and cache.

## 6. Acceptance criteria (representative, per the four categories)

The full QA-derived set lives in the test plan; these are the contract-level
examples that unblock development.

### AC-1 Customer orders from a table (happy)
**Given** a table with an active QR and at least one available product
**When** the customer creates a session from the QR, adds items, and places the order
**Then** the order is recorded with the current prices and returns a pending status, and the staff order list shows it.

### AC-2 Invalid QR / expired session (invalid + permission)
**Given** a rotated or unknown QR token
**When** a session is requested
**Then** the API responds 401 and no session is created.
**Given** a session past its expiry
**When** the customer places an order
**Then** the API responds 401 and no order is created.

### AC-3 Staff cannot settle another role's action (permission)
**Given** a token without the cashier/admin role
**When** the settle-cash endpoint is called directly
**Then** the API responds 403 and the order remains unpaid.

### AC-4 Idempotent order placement (concurrency)
**Given** a customer submits the same order request twice with the same idempotency key
**When** both requests reach the API
**Then** exactly one order exists and both responses carry the same order id.

### AC-5 Webhook delivered twice (concurrency)
**Given** a paid webhook notification
**When** the gateway delivers it twice
**Then** the order is transitioned once and the stock is decremented once.

### AC-6 Empty cart / zero quantity (boundary)
**Given** a cart with no items, or an item with quantity 0
**When** the order is placed
**Then** the API responds 400 with a field-level message and no order is created.

### AC-7 Catalog write permission (permission)
**Given** a cashier token
**When** a product create/update/delete is attempted
**Then** the API responds 403 and the catalog is unchanged.

### AC-8 Rotated QR (state)
**Given** an admin rotates a table's QR
**When** the previous QR token is used to open a session
**Then** it is rejected and the new token works.

## 7. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | Catalog reads p95 < 300 ms; order placement p95 < 1 s at normal load |
| Availability | API starts only when DB is reachable; degrades read-only if the cache is down |
| Security | Authz at the API boundary; no secrets in responses or client bundles; rate limits on auth and write endpoints |
| Data | Prices and item names snapshotted onto orders; money stored as integer minor units |
| Observability | Structured logs with request id; health reflects DB + cache |
| Accessibility | Customer surface meets WCAG 2.1 AA basics (labels, focus, contrast) |
| Compatibility | Existing clients use `/api/v1`; breaking changes require a version |

## 8. Constraints

- Go 1.25, gin, pgx (Postgres 18), Redis 8, JWT.
- Architecture: **modular monolith** (see the implementation workflow for the
  boundary rules).
- Local runtime: Docker Compose (`api`, `postgres`, `redis`, `mailpit`,
  `keycloak` — required for staff authentication).
- Money in integer minor units; timestamps in UTC.

## 9. Assumptions and open questions

| # | Assumption / question | Impact if wrong |
|---|---|---|
| A1 | One café, one location, one currency. | Multi-tenant would change schema and auth. |
| A2 | A table session is anonymous; no customer account. | Loyalty/history would need identity. |
| A3 | Stock is decremented on order and restored on cancel; no reservations with expiry. | Oversell under concurrency if assumption relaxed. |
| Q1 | Is online payment (Midtrans) required for v1, or is cash-first enough? | Affects FR-5.2–5.4 scope. |
| Q2 | Should staff sessions be time-bounded? | Affects FR-1.3. |
| Q3 | What is the table-session expiry window? | Affects FR-2.3. |

## 10. How we will know it worked

- **In production:** order volume vs. paper tickets; settlement totals reconcile.
- **Success signal:** staff re-entry rate on orders trends to zero.
- **Guardrail:** webhook double-delivery produces exactly one transition.

## 11. Decision log

| Date | Decision | Why |
|---|---|---|
| 2026-12-08 | Modular monolith over microservices | One team, one deploy; module boundaries give the seams without the operational cost. |
| 2026-12-08 | Prices snapshotted on order | Catalogue changes must not rewrite history. |
