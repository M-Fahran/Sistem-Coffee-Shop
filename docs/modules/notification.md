# notification module

- **verified:** 2026-12-08 · **code:** `internal/modules/notification/`
- **owns:** the outbox worker that delivers invoice / order-ready emails.

## Public surface

| Symbol | Purpose |
|---|---|
| `notification.Module.Start(ctx)` | starts the worker goroutine; stops on ctx cancel |

No HTTP routes.

## Data owned

`outbox_jobs` (claim / mark done / mark failed / count). It **reads** orders via
`ordering.ReadAPI` and the table number via `table.Reader`; it never queries
those tables directly.

## Invariants (do not break)

- Job payload holds **references only** (order id, payment ref, email); the body
  is fetched fresh at send time.
- `ClaimJobs` uses `FOR UPDATE SKIP LOCKED`; stale `processing` rows are
  re-claimed after 5 minutes (worker-crash recovery).
- Retry with exponential backoff (1,2,4,8,16 min, capped 30 min), max 5
  attempts, then `failed` (kept for inspection, not deleted).
- Sending is safe to repeat (same invoice content); a mark-done failure may resend.
- Unknown `job_type` returns an error so the job is retried after a deploy,
  not dropped.

## Key files

- Composition: `module.go`
- Worker: `internal/worker.go`
- Queue: `internal/outbox_repository.go`
- Wiring: `cmd/bootstrap/bootstrap.go` → `startNotificationWorker`; mailer chosen
  by `MAIL_DRIVER` (`smtp` → Mailpit/SMTP, `log` → LogMailer).

## Gotchas

- The worker is started in `bootstrap.Run`, not from the router. If you add a job
  type, extend `execute()` and `config.JobType`.
- Do not fetch cross-module tables here; add a read method to the owner module.
