# Module docs — index & reading protocol

Compact, verified maps of each module. Their purpose is to let an agent answer
questions and make changes **without scanning source**. Keep them factual and
short; do not paste code.

## How to use (token-saving protocol)

1. Read this index, then the **one** module doc you need.
2. Open source only if the doc is insufficient — start from the doc's
   **Key files**, never a repo-wide scan.
3. After changing a module's public surface, routes, data, or invariants,
   update its doc in the same change and bump `verified`.
4. Trust a doc only as far as its `verified` date; if code and doc disagree,
   the code wins — fix the doc.

## Modules

| Module | Doc | Owns | Public surface |
|---|---|---|---|
| catalog | [catalog.md](catalog.md) | categories, products, addons, stock | `CategoryAPI`, `AddonAPI`, `ProductAPI`, `catalog/orders.API` |
| identity | [identity.md](identity.md) | staff auth via Keycloak, local profile mapping | `identity.API`, `UserID`, `RoleName`, `Role` |
| table | [table.md](table.md) | tables, QR tokens, customer sessions | `table.API`, `CurrentTable`, `table.Reader` |
| ordering | [ordering.md](ordering.md) | orders + payment lifecycle, outbox enqueue | `ReadAPI`, `Order`, `OrderItem` |
| notification | [notification.md](notification.md) | outbox worker, invoice/ready email | `Module.Start(ctx)` |
| platform | [platform.md](platform.md) | config, router, middleware, support packages | — |

## Dependency direction (may import →)

```
catalog.orders.API  ←  ordering
identity            ←  router
table               ←  ordering (session), notification (table number)
ordering.ReadAPI    ←  notification
```

A cycle is a design bug. Cross-module calls go through the module's `api.go` /
`types.go` only; `internal/` is unreachable by the compiler.

## Global invariants (all modules)

- Money is integer minor units (whole rupiah); timestamps UTC.
- Auth is enforced at the API boundary in the router's groups, never in a handler.
- One SQL transaction never spans a module boundary; a module owns its tables.
- No secrets or library APIs asserted from memory — retrieve via Context7.
