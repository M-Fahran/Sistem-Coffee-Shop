# catalog module

- **verified:** 2026-12-08 · **code:** `internal/modules/catalog/`
- **owns:** categories, products, product addons, product stock.

## Structure

Parent module `catalog` is a composition root over three sub-modules with hard
boundaries (`internal/` each), plus `catalog/orders` — the API the `ordering`
module uses.

```
catalog/
  module.go            composition root; wires category+addon before product
  category/            module.go · api.go · types.go · internal/
  addon/               module.go · api.go · types.go · internal/
  product/             module.go · api.go · types.go · internal/
  orders/orders.go     cross-module stock API (used by ordering)
```

## Public surface

| Symbol | Methods | Used by |
|---|---|---|
| `category.CategoryAPI` | `GetByID`, `GetAll` | product (validate `category_id`) |
| `addon.AddonAPI` | `GetByID`, `GetAll` | product (validate `addon_id`) |
| `product.ProductAPI` | `GetByID`, `GetAllActive` | ordering (catalog reads) |
| `catalog/orders.API` | `LockForOrder(ctx, tx, ids)`, `DecreaseStock(ctx, tx, lines)`, `RestoreStock(ctx, tx, lines)` | ordering |

`orders.API` runs on the **caller's `pgx.Tx`** and never opens its own
transaction — price, stock, and order commit together or not at all.

## HTTP routes (mounted by router)

| Group | Method + path |
|---|---|
| customer | `GET /customer/menu` |
| staff | `GET /categories`, `GET /products` |
| admin | `POST/PUT/DELETE /categories[/:id]`, `POST/PUT/DELETE /products[/:id]`, `GET/POST/PUT/DELETE /product-addons[/:id]` |

Addons have no staff route (admin only). All routes carry a rate limiter.

## Data owned

`categories`, `products`, `product_addons`, `product_addon_map`.

- `stock` is a single integer per product, not an inventory ledger.
- `ON DELETE RESTRICT` on category→product and `product_addon_map` references.

## Invariants (do not break)

- Prices and names sent to clients come from the DB, never the request.
- An addon is only valid for a product if mapped in `product_addon_map`.
- `DecreaseStock` guards `stock >= qty` in the `WHERE`; `RestoreStock` is used on
  order cancellation.
- `LockForOrder` locks rows `ORDER BY id` to avoid deadlocks.

## Key files

- Routes: `category/internal/routes.go`, `addon/internal/routes.go`, `product/internal/routes.go`
- Cross-module API: `orders/orders.go`
- Composition: `module.go`

## Gotchas

- Do not open a transaction inside `catalog/orders`; it must use the caller's tx.
- When adding a sub-module, wire it in `catalog/module.go` in dependency order
  (category, addon before product) and update this doc.
