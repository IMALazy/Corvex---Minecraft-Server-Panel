# CORVEX Backend Design

## Intent

Replace backend placeholders with Go services that implement PRD behavior. Deliver verified end-to-end slices so API, SQLite persistence, frontend, and Minecraft process control work together.

## User outcome

Owner initializes CORVEX, logs in, creates a supported Java server, starts it, sees status and console, and controls it from the panel. Unsupported or incomplete actions return clear errors, never fake success.

## Current state

- `internal/api/router.go` only exposes `/health`.
- Server manager, scheduler, Discord, CLI console are mostly stubs.
- SQLite schema and migrations exist, but most tables have no behavior wired up.
- JWT secret is generated in memory when not configured, so sessions break after restart. Login limiter counts requests, not failed passwords, and is not concurrency-safe.
- `cmd/corvex/main.go` serves `frontend/dist` from the current working directory. Production assets are not embedded.
- Frontend still has demo data and forms not connected to API.

## Approaches

### A. Implement all PRD backend features in one pass

Wide coverage, high integration risk across authentication, processes, files, scheduling, and Discord. Difficult to prove each area really works.

### B. End-to-end vertical slices — selected

Implement owner setup/auth, supported Java server install/lifecycle, then live console. Add metrics, file manager, backup/restore, scheduler, RBAC, and Discord in later tested slices. This matches chosen user preference and limits fake or half-wired behavior.

### C. API with simulated processes

Fast UI wiring, but not real server management. Rejected.

## Goals

1. First-run setup, login/logout, persistent sessions, CLI password reset, and Owner-only authorization.
2. SQLite stores durable panel and server state.
3. Create/install/start/stop/restart/force-kill supported Java server instances, with OS port checks and isolated directories.
4. Real-time output and command input over authenticated WebSocket, with bounded memory and file logs.
5. Graceful panel shutdown asks servers to stop, waits up to 60 seconds, then reports timeout.
6. Implement remaining PRD sections in subsequent independently tested slices.
7. Embed production frontend using `go:embed`; development serves Vite separately.

## Non-goals for initial slices

- Bedrock, Forge, Fabric, Spigot, plugin/mod installer, Discord, metrics history, file uploads/editor, backups, and scheduler are deferred.
- Do not expose fake success or mock data from production APIs.
- Do not automatically install Java.

## Initial supported-server boundary

- Java edition; Vanilla, Paper, Purpur.
- Validate version, directory, port, Xms, and Xmx before creation.
- Download core artifacts only from official provider APIs. Verify provider checksum before atomic placement. If provider supplies no checksum, refuse automated install.
- Java executable must be configured or found on PATH. Check executable/version; refuse start with actionable error if missing or incompatible.
- Probe port at server creation and again before start. Database uniqueness prevents duplicate CORVEX ports; OS conflicts are checked.
- Server process uses server directory as cwd, bounded stdout/stderr readers, stdin writer, process wait monitor, and platform-specific process lifecycle binding.
- Normal panel shutdown: send `stop`, wait up to 60 seconds, then terminate and log timeout.
- **Abnormal panel exit: terminate Minecraft children with CORVEX.** Linux uses `PR_SET_PDEATHSIG` and checks parent PID race. Windows assigns each process to a Job Object configured to terminate children when its handle closes. Abrupt termination may prevent world save; do not claim graceful save on crash.
- Force-kill remains separate API action with explicit confirmation.

## Architecture and API

### `internal/api`

Gin router, typed JSON errors, request limits, middleware, handlers, static fallback. Error body:

```json
{"error":{"code":"CODE","message":"Human-readable message"}}
```

Initial routes:

- `GET /health`
- `GET /api/setup/status`
- `GET /api/auth/csrf`
- `POST /api/setup`
- `POST /api/auth/login`
- `POST /api/auth/logout`
- `GET /api/auth/me`
- `GET /api/servers`
- `POST /api/servers`
- `GET /api/servers/:id`
- `POST /api/servers/:id/start|stop|restart|kill`
- `GET /api/servers/:id/logs?limit=`
- `GET /ws` with authenticated subscribe/command messages

Do not register later PRD endpoints as no-ops. Add only with their feature slice.

### `internal/auth`

Password hash/verify, JWT session create/validate/revoke, per-IP failed-login limiter, cookie policy, CSRF, Owner authorization.

- Persist JWT key in restricted local file or use explicit config; never regenerate on each start.
- Cookie: HttpOnly, SameSite=Strict, Path=/, 12-hour TTL; Secure on HTTPS. Trust proxy HTTPS headers only when explicitly configured.
- `GET /api/auth/csrf` sets a readable `csrf_token` cookie and returns its same value in JSON. Frontend sends it as `X-CSRF-Token` on cookie-authenticated state-changing calls. Login/setup are exempt.
- Count only failed credential checks: 5 failures in 15 minutes, then lock IP for 15 minutes. Successful login clears its counter.
- Setup transaction creates singleton admin credential and Owner exactly once. Password minimum 12 chars.
- `/resetpassword` is interactive CLI only. PRD Condition A: if never set/reset, ask for new password and confirmation only. Condition B: verify old password first. Update credentials, audit failure, increment reset count, and revoke all active sessions on success.
- Initial release supports one Owner and no other users. Admin/Moderator creation is withheld until full permission matrix lands; all server routes require Owner.

### `internal/db`

Use ordered, versioned, transaction-safe SQLite migrations. Preserve existing tables/data; add forward-compatible migrations. Tests use temporary DB files, never user `data/corvex.db`.

### `internal/server`

`Manager` owns registry and process lifetimes. Persist status transitions. Return success only after state transition/persistence succeeds. Missing directories report derived `missing_files` status without destructive enum migration if possible. Publish typed lifecycle/log events.

### `internal/eventbus`

Typed pub/sub. Support safe unsubscribe/cancellation; never call handlers while holding bus lock.

### `internal/discord`, `internal/scheduler`, `internal/cli`

Keep disabled until their feature slice works. Do not start placeholder goroutines or report fake connected states.

### `cmd/corvex`

Own config, logger, DB, router, embedded assets, and shutdown. Load persistent signing key, run migrations, construct real services, serve HTTP. CLI `/resetpassword` reads hidden password input and writes audit entry. Remove dead imports and fake command implementations as each CLI command is implemented.

## Frontend integration

- Replace demo server state with `GET /api/servers`; demo fixture allowed only behind explicit development mode.
- Login/setup call backend and redirect using setup/auth status.
- Start/stop/restart call API and refresh state.
- Console subscribes to `/ws`, sends commands, and reconnects with exponential backoff.
- If API is unavailable, show offline/error state; never silently mutate demo server state.

## Security and failure behavior

- Validate route IDs, JSON, lengths, numeric bounds, permissions, ownership, and path containment.
- Use opaque IDs. All initial server routes Owner-only; unauthorized access must not leak server existence.
- Never pass user command to OS shell. Start with fixed executable plus argument list; game commands go only to server stdin.
- Reject console commands while server offline.
- Redact passwords, tokens, cookies, and authorization headers from logs.
- Bound request body, upload size (future uploads: max 2 GB default), WS frame sizes, concurrent starts, child output queues, and per-connection subscriptions.
- Return stable JSON errors and preserve durable state when disk/provider/network operations fail.

## Delivery stages

1. **Foundation/auth:** correct migrations; persistent key; setup/status/login/logout/me/CSRF; failed-login limiting; Owner-only authorization; password reset CLI; `go:embed` pipeline; auth integration tests.
2. **Java server slice:** server CRUD; provider metadata and checksum-verified artifact download; port and Java checks; lifecycle process management, abnormal-exit containment on Windows/Linux, logs and graceful shutdown; fake-process integration tests.
3. **Console/frontend:** authenticated WS channels, heartbeat/limits, command audit, frontend auth/server/console hooks.
4. **Metrics/files:** 2-second process/system metrics with 24-hour retention; safe browse/read/write/upload/download/archive, JSON/YAML validation, restart-warning signal.
5. **Backup/scheduler:** atomic ZIP, partial cleanup on disk-full, save-off/save-all/save-on where supported, retention, pre-restore snapshot; cron/interval and task history.
6. **RBAC/Discord:** full per-server permission matrix; encrypted config; bot setup/test, status embed, role-gated slash commands, events and chat bridge.
7. **Release hardening:** Windows/Linux amd64/arm64 tests, security checks, embedded frontend checks, startup and shutdown tests.

Report each stage independently. Call backend complete only after required PRD stages and platform tests pass.

## Verification contracts

- Run `go test ./...` after each backend slice.
- Auth: one-time setup; reject password under 12 chars; HttpOnly/SameSite=Strict session cookie; failed credentials alone count toward lock; signing key/session survives restart; logout revokes.
- CSRF: state-changing cookie-authenticated requests fail without matching token; setup/login exempt.
- Owner: initial server access Owner-only; inaccessible IDs do not disclose resource existence.
- Server: reject duplicate/OS-occupied ports, missing/incompatible Java; fake executable lifecycle/output/command/stop/crash persists; force-kill requires confirmation; shutdown stops or reports timeout.
- Abnormal exit: subprocess test kills panel and confirms managed child exits on Windows and Linux.
- WebSocket: invalid/revoked sessions denied before upgrade; subscribe streams logs; offline command rejected; heartbeat expires; queues bounded.
- Migration: existing DB upgrades without losing data; repeated migrations idempotent; required tables/indexes exist.
- Frontend: static output works from binary and Vite dev; failed assets do not blank app.

## Builder calls

- Use existing Go and Gin; no new backend framework.
- Use `modernc.org/sqlite` as only SQLite driver; remove unused `mattn/go-sqlite3` if present.
- Use official core provider APIs; refuse downloads without provider checksums.
- Keep unsupported endpoints absent, not stubbed.
- Never delete user DB to work around migration issues; back up before destructive schema operations.
- Isolate process management behind small platform seams; stdlib first, OS-specific process containment where required.
- First implementation follows Stage 1, then Stage 2, then Stage 3. No false claim of full PRD backend until later stages pass.
