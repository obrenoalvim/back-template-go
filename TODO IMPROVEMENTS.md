# TODO Improvements

Queued items from an autonomous review pass (2026-09-12). Each is either a design
tradeoff or a schema/behavior change judged too sensitive to apply without review.

### The API starts in production with the public example JWT secret
- **Category:** Bug
- **Flagged by:** Dev Sr, Arquiteto de Software
- **What:** Refuse to start outside development when `JWT_SECRET` is missing or still the example value.
- **Where:** `internal/config/config.go`
- **Why:** The example secret is in this repository. A deployment that forgets to set its own accepts tokens anyone can sign.
- **Risk:** A deployment running today without `JWT_SECRET` would stop starting until it is set.
- **Effort:** Low

### Index verification_token / reset_token columns
- **Category:** Refactor (performance)
- **What:** `internal/auth/handlers.go` looks up users by
  `WHERE verification_token = ?` and `WHERE reset_token = ?`
  (`VerifyEmail`/`ResetPassword`), but neither column has an index in
  `internal/db/migrations/000001_init.up.sql` — both force a sequential scan on
  `users`, fine at template scale but a real cost once the table grows.
- **Where:** `internal/db/migrations/000001_init.up.sql` (`users` table),
  `internal/auth/handlers.go` (`VerifyEmail`, `ResetPassword`)
- **Why:** Requires a new migration (schema change), which is out of scope for a
  direct fix in this pass.
- **Risk:** Low — additive index, no query behavior change.
- **Effort:** Low

### Refresh tokens are never purged after expiry
- **Category:** Feature
- **What:** `refresh_tokens` rows are only deleted on explicit logout/rotation
  (`internal/auth/handlers.go`); an expired-but-never-used token's row lives in
  the table forever. Harmless functionally (expiry is still checked on refresh)
  but the table grows unbounded for active users who never explicitly log out.
- **Where:** `internal/models/refresh_token.go`, `internal/auth/handlers.go`
- **Why:** No cleanup job exists; adding one (cron, `DELETE ... WHERE expires_at
  < now()` on a scheduler, or a Postgres extension) is a new capability, not a
  bug fix.
- **Risk:** Low.
- **Effort:** Medium (needs a scheduler/job runner decision).

### Changing the password keeps the other sessions alive
- **Category:** Bug
- **Flagged by:** Dev Sr, QA
- **What:** revoke the account's other refresh tokens when the password is changed from inside the account. The Laravel template already does it and keeps only the session that made the request.
- **Where:** `internal/account/handlers.go`
- **Why:** someone who changes the password because of a suspicious login expects the other devices to be signed out. The reset by email already does it.
- **Risk:** the access token does not say which refresh token it came from. Revoking all of them signs out the current device too when its access token expires; keeping it needs a session id in the token.
- **Effort:** Low (revoke all) / Medium (keep the current one)

### Rate limit on the password reset request
- **Category:** Feature
- **Flagged by:** Dev Sr
- **What:** apply the same limit used by login and register to `POST /auth/forgot-password`.
- **Where:** `internal/auth/routes.go`
- **Why:** each call sends an email, so anyone can flood a user's inbox.
- **Risk:** low; a new 429 answer on that route.
- **Effort:** Low
