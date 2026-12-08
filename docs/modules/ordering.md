# ordering module

- **verified:** 2026-12-08 · **code:** `internal/modules/ordering/`
- **owns:** the order aggregate **and its payment lifecycle** (create, status,
  online charge, webhook, cash settlement, outbox enqueue).

> Payment is intentionally **not** a separate module: order status, stock, and
> the outbox job change in one SQL transaction. Splitting them would leak a
> transaction across a module boundary. See `../design/implementation-workflow.md`.

## Public surface

| Symbol | Purpose |
|---|---|
| `ordering.ReadAPI` | `GetOrderWithItems(ctx, id)` — used by notification |
| `Order`, `OrderItem`, `OrderItemAddon` | public aliases of internal types |

## HTTP routes

| Group | Method + path |
|---|---|
| customer | `POST /customer/orders`, `GET /customer/orders/:id`, `POST /customer/orders/:id/charge` |
| staff | `POST /orders`, `GET /orders` (filters `status`, `table_id`, `from`, `to`, `page`, `per_page`), `GET /orders/:id`, `PATCH /orders/:id/status`, `POST /orders/:id/charge`, `POST /orders/:id/settle-cash` |
| public | `POST /payments/webhook` |
| dev (non-prod only) | `POST /dev/simulate-payment` |

Online payment is a two-step flow: create the order, then `POST .../charge` to
get the gateway instruction (`payment_ref`, amount, code/expiry). Cash returns an
instruction too, without touching the gateway. Charging happens **outside** the
create transaction (gateway latency must not hold row locks).

## Data owned

`orders`, `order_items`, `order_item_addons`, `payment_transactions`,
`webhook_events`, `outbox_jobs` (enqueue only). Sequences
`order_number_seq`, `payment_ref_seq`.

## Deposits on

`catalog/orders.API` (lock product, decrease/restore stock, on the same tx),
`support/cache.IdempotencyStore`, `support/payment.Gateway`.

## Invariants (do not break)

- **Price snapshot:** item name/price copied onto the order at creation; prices
  are read from the DB inside the transaction, never from the request.
- **Create = one transaction:** lock products `ORDER BY id FOR UPDATE` → price →
  insert payment + order + items (+ addons via `pgx.Batch`) → decrement stock.
- **Status machine:** `config.OrderStatus.CanTransitionTo`; transition is checked
  against the row read under `FOR UPDATE`, not the client's value.
- **Idempotency:** optional `Idempotency-Key` → `Claim/Commit/Release`; a done
  key returns the same order. Redis failure proceeds without the guard (logged).
- **Webhook exactly-once:** insert `webhook_events` (UNIQUE `event_key`) → lock
  payment → amount must equal → final status never regresses → update payment +
  order + outbox in one tx. Duplicate delivery is a no-op.
- **Cash settle** rejects online methods; applies `paid` and enqueues the invoice.
- **Cancel/failed** restores stock.

## Key files

- Composition + routes: `module.go`
- Repos: `internal/orders_repository.go` (create/read/status), `internal/payment_repository.go` (charge context, settle, webhook, outbox)
- Services: `internal/orders_service.go`, `internal/payment_service.go`
- HTTP: `internal/orders_handler.go`, `internal/payment_handler.go`, `internal/request.go`, `internal/list_request.go` (list filters)
- Types: `internal/entity.go`; public: `api.go`

## Gotchas

- Gateway chosen in `module.go`: `PAYMENT_PROVIDER=fake` → FakeGateway (enables
  the dev simulator); otherwise Midtrans.
- Do not move the outbox insert out of the payment transaction.
- `PATCH /orders/:id/status` and the webhook can race; both take row locks — keep
  that.
