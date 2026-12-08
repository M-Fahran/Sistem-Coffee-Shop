# Coffeeshop backend — entry pointer

- **Module map + reading protocol:** `docs/modules/README.md`
- **Per module:** `docs/modules/{catalog,identity,table,ordering,notification,platform}.md`
- **Business requirements (BRD):** `docs/product/brd-coffeeshop.md`
- **Implementation workflow:** `docs/design/implementation-workflow.md`

Read the relevant module doc before opening source; open only its "Key files".
If a module's public API, routes, data, or invariants change, update its doc in
the same change. Quality over token savings — if doc and code disagree, code wins
and the doc is fixed.
