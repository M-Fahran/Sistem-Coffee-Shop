# table module

- **verified:** 2026-12-08 · **code:** `internal/modules/table/`
- **owns:** tables, QR tokens, customer sessions.

## Public surface

| Symbol | Purpose |
|---|---|
| `table.API` | `RequireSession()` — validates a customer table session |
| `table.CurrentTable(c)` | `(TableRef{ID, Number}, bool)` from session |
| `table.Reader` | `TableNumber(ctx, id)` — used by notification |
| `table.TableRef` | session's table (alias of `internal.TableRef`) |

## HTTP routes

| Group | Method + path |
|---|---|
| public | `POST /qr/:token/session` |
| staff | `POST /tables/:id/end-sessions` |
| admin | `GET/POST /tables`, `GET/PATCH/DELETE /tables/:id`, `POST /tables/:id/rotate-qr` |

## Data owned

`tables` (id, number, qr_token, is_active).
Redis cache: `table:id:%d`, `table:tok:<sha256(qr)>`, negative-miss marker.
Revocation scope: `table:<id>`. Token purpose `table_session`, TTL 2h.

## Invariants (do not break)

- QR token is 32 random bytes (64 hex); rejected unless exactly that shape.
- Unknown token and inactive table return the **same** 404 (no oracle).
- Rotating QR or deactivating a table bumps the revocation epoch (kills sessions).
- A customer's table always comes from the session, never the request body.
- Cache negative entries are short-lived to absorb token floods.

## Key files

- Composition + routes: `module.go`, `internal/routes.go`
- Session/JWT: `internal/session.go`
- Logic: `internal/service.go`, `internal/repository.go`, `internal/cache.go`
- HTTP: `internal/handler.go`, `internal/request.go`, `internal/entity.go`
- Public: `api.go`, `reader.go`, `types.go`

## Gotchas

- `entity.go` lives under `internal/` (package `internal`), not at the module root.
- `CurrentTable` returns a zero ref if the session middleware did not run — treat
  `ok == false` as 401, not as "no table".
