# CORVEX Backend MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace backend stubs with working setup/auth, supported Java server installation and lifecycle, authenticated live console, and frontend API integration.

**Architecture:** Go/Gin API uses SQLite as durable state, owner-only authentication for this release, and a process manager for Vanilla/Paper/Purpur Java servers. Authenticated WebSocket streams console events; Vite assets are copied into an embeddable package and served from the production binary.

**Tech Stack:** Go 1.23, Gin 1.10, SQLite via modernc.org/sqlite, argon2id via golang.org/x/crypto, golang-jwt/jwt/v5, React 18 + TypeScript + Vite.

**Spec:** `docs/superpowers/specs/2026-12-03-corvex-backend-design.md`; product requirements: `docs/reference/PRD CORVEX Panel.md`.

## Global Constraints

- Start with Java Vanilla, Paper, and Purpur only; do not auto-install Java.
- Use only official core provider APIs; refuse downloaded artifacts without provider checksum verification.
- Initial access is Owner-only; Admin/Moderator wait for full RBAC slice.
- Passwords use argon2id: memory 64 MB, iterations 3, parallelism 2; initial password minimum 12 characters.
- Session JWT lifetime is 12 hours; cookie uses HttpOnly, SameSite=Strict, Path=/, Secure on HTTPS.
- Count only failed credential checks: 5 failures per 15 minutes per IP, then lock IP for 15 minutes.
- State-changing cookie-authenticated requests require CSRF cookie/header pair: `csrf_token` / `X-CSRF-Token`; setup and login are exempt.
- Normal shutdown sends `stop`, waits up to 60 seconds, then terminates children and reports timeout.
- Abnormal panel exit terminates Minecraft children: Linux `PR_SET_PDEATHSIG` plus parent PID race check; Windows Job Object kill-on-close.
- SQLite migrations must preserve existing data; tests use temporary databases, never `data/corvex.db`.
- Do not expose successful no-op endpoints or mock production server state.
- Production frontend assets must be embedded with `go:embed`; Vite dev mode remains separate.
- Current workspace has no `.git`; implementation checkpoints cannot create commits unless the user initializes Git separately.

## Review Focus

1. Session secret changes after restart → existing valid sessions fail; test restart persistence in Task 2.
2. Concurrent login attempts bypass or corrupt lockout → exceed five failures; test race-safe limiter in Task 3.
3. CSRF token missing or mismatched → state-changing request is accepted; test both denials in Task 4.
4. Panel process dies and leaves Minecraft child alive → orphan continues unmanaged; test process containment in Task 8.
5. Provider returns mismatched/missing checksum → corrupt or unverified core is installed; test reject-and-cleanup in Task 7.

---

## File Map

- `internal/db/`: ordered additive migrations and DB repositories.
- `internal/config/`: stable paths and persisted session signing key.
- `internal/auth/`: password policy, session storage, rate limiter, cookie/CSRF and Owner authorization.
- `internal/api/`: request/response contracts, middleware, handlers, authenticated WebSocket.
- `internal/server/`: core provider download, server records, process lifecycle, output/log buffer.
- `internal/server/process_linux.go`, `process_windows.go`: OS-specific child containment.
- `internal/eventbus/`: event subscriptions for server lifecycle and console output.
- `internal/web/`: copied production frontend assets and embed FS.
- `cmd/corvex/main.go`: wiring, CLI reset, HTTP startup and graceful shutdown.
- `frontend/src/`: auth, server, and console API integration.
- `Makefile`, `README.md`: build and run instructions.

## Task 1: Versioned, Additive Database Migrations

**Files:**
- Modify: `internal/db/migrations.go`
- Modify: `internal/db/schema.sql`
- Create: `internal/db/migrations_test.go` (extend existing migration regression tests)
- Test: `internal/db/migrations_test.go`

**Interfaces:**
- Produces: `db.Migrate(*sql.DB) error`, idempotent and forward-only.

- [ ] **Step 1: Write failing migration tests**
  - `TestMigrateIsIdempotent`: run twice; assert all PRD tables/indexes exist.
  - `TestMigratePreservesExistingRows`: create DB with current schema and sample `servers` row; migrate; assert row and values survive.
  - `TestMigrateTracksSchemaVersion`: assert migration version is recorded and unchanged on second run.
- [ ] **Step 2: Run `go test ./internal/db -run 'TestMigrate' -count=1 -v`; verify new version/preservation assertions fail.**
- [ ] **Step 3: Implement ordered versioned migrations** using an embedded migration table and one transaction per migration; keep current schema as initial baseline, add migrations without dropping/resetting user tables.
- [ ] **Step 4: Run the same tests; expect PASS.**
- [ ] **Step 5: Run `go test ./internal/db -count=1`; expect PASS, including trigger/index migration regression.**

## Task 2: Persistent JWT Signing Key and Session Repository

**Files:**
- Modify: `internal/config/config.go`
- Modify: `internal/auth/session.go`
- Create: `internal/auth/session_store.go`
- Create: `internal/auth/session_store_test.go`

**Interfaces:**
- Produces: `config.LoadOrCreateSessionKey(path string) ([]byte, error)`; `auth.SessionStore.Create(ctx, userID, tokenHash string, expires time.Time, ip, userAgent string) error`; `SessionStore.IsActive(ctx, tokenHash string) (bool, error)`; `SessionStore.Revoke(ctx, tokenHash string) error`; `SessionStore.RevokeAll(ctx, userID string) error`.
- `HashToken(token string) string` uses SHA-256 and hex encoding, replacing XOR folding.

- [ ] **Step 1: Write failing tests**
  - `TestSessionKeyPersistsAcrossLoads`: load/create key twice at same path; bytes equal.
  - `TestSessionKeyDoesNotOverwriteExisting`: preserve pre-existing key bytes.
  - `TestSessionStoreCreateValidateRevoke`: active before revoke, inactive after revoke.
  - `TestHashTokenUsesSHA256`: deterministic 64-character lowercase hex digest.
- [ ] **Step 2: Run `go test ./internal/auth -run 'TestSessionKey|TestSessionStore|TestHashToken' -count=1 -v`; expect missing APIs/failures.**
- [ ] **Step 3: Implement persistent key load/create** at configured data path; create private file (0600 on Unix), do not rotate an existing key. Initialize JWT once from persisted key. Store SHA-256 token hashes in `sessions`; verify DB active state in middleware.
- [ ] **Step 4: Run focused tests; expect PASS.**
- [ ] **Step 5: Run `go test ./internal/auth ./internal/config ./internal/db`; expect PASS.**

## Task 3: Setup, Login, Logout, CSRF, and Failed-Login Limiting

**Files:**
- Modify: `internal/auth/password.go`
- Modify: `internal/auth/middleware.go`
- Create: `internal/auth/service.go`
- Create: `internal/auth/service_test.go`
- Create: `internal/auth/middleware_test.go`
- Modify: `internal/db/schema.sql` only through additive migration if a required field is missing.

**Interfaces:**
- Produces: `auth.Service.Setup(ctx, password, ip string) error`; `Login(ctx, password, ip, userAgent string) (token string, err error)`; `Logout(ctx, tokenHash string) error`; `Me(ctx, tokenHash string) (User, error)`; `ResetPassword(ctx, oldPassword, newPassword, confirm string) error`.
- Produces: `auth.ValidatePassword(password string) error`; thread-safe `RateLimiter.AllowFailure(ip string, now time.Time) bool`, `RecordFailure(ip string, now time.Time)`, `Reset(ip string)`, and `auth.CSRFMiddleware()`.

- [ ] **Step 1: Write failing tests**
  - `TestValidatePasswordCountsCharacters`: reject 11 runes, accept 12 runes including multi-byte characters.
  - `TestSetupCreatesOwnerOnlyOnce`: first setup succeeds; second returns conflict; one owner and one admin credential row exist.
  - `TestLoginOnlyCountsFailedCredentials`: successful login clears failures; five invalid logins allowed, sixth blocked during lock; validation/CSRF errors do not count as password failures.
  - `TestRateLimiterConcurrentFailures`: concurrent attempts cannot exceed configured threshold; run with `-race`.
  - `TestPasswordResetConditionAAndB`: Condition A asks no old password; Condition B rejects wrong old password, updates on correct old password, increments count, revokes sessions.
  - `TestCSRFRejectsMissingAndMismatchedToken`: 403 for missing/mismatch; accepts matching cookie/header.
- [ ] **Step 2: Run `go test ./internal/auth -run 'TestValidatePassword|TestSetup|TestLogin|TestRateLimiter|TestPasswordReset|TestCSRF' -count=1 -v`; expect failures.**
- [ ] **Step 3: Implement auth service and middleware** with a mutex-protected limiter updated only after credential failure; setup transaction writes admin credentials + owner user exactly once; login creates persisted 12-hour JWT session and HttpOnly cookie; logout revokes; reset follows PRD and revokes all sessions.
- [ ] **Step 4: Run focused tests; expect PASS.**
- [ ] **Step 5: Run `go test -race ./internal/auth ./internal/db`; expect PASS with no race report.**

## Task 4: Auth HTTP Contract and Owner-Only API Middleware

**Files:**
- Replace: `internal/api/router.go`
- Create: `internal/api/errors.go`
- Create: `internal/api/auth_handlers.go`
- Create: `internal/api/auth_handlers_test.go`
- Create: `internal/api/owner.go`
- Modify: `frontend/src/lib/api.ts`

**Interfaces:**
- `api.NewRouter(deps api.Dependencies) *gin.Engine` where `Dependencies` carries DB, auth service, server manager, console, config, logger.
- Routes: `GET /health`, `GET /api/setup/status`, `GET /api/auth/csrf`, `POST /api/setup`, `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me`.
- Errors exactly: `{"error":{"code":"...","message":"..."}}`.

- [ ] **Step 1: Write failing handler tests**
  - `TestSetupStatusReflectsInitializedState` returns `initialized:false`, then true after setup.
  - `TestSetupRejectsSecondOwner` returns 409 and error envelope.
  - `TestLoginSetsSessionCookie` asserts HttpOnly, SameSite=Strict, Path=/, 12-hour max-age, Secure only under configured HTTPS.
  - `TestAuthMeRequiresActiveSession`; revoked session returns 401.
  - `TestCSRFEndpointReturnsMatchingCookieAndJSONToken` asserts body token equals readable cookie.
  - `TestStateChangeRequiresCSRF` ensures setup/login are exempt, protected writes reject missing/mismatch token.
  - `TestErrorsNeverReturnPlainText` checks JSON error shape.
- [ ] **Step 2: Run `go test ./internal/api -run 'TestSetup|TestLogin|TestAuthMe|TestCSRF|TestStateChange|TestErrors' -count=1 -v`; expect failures.**
- [ ] **Step 3: Implement handlers and middleware**; add auth middleware to all protected routes; all initial server-management routes use `RequireOwner`; do not expose user management endpoints.
- [ ] **Step 4: Implement frontend fetch contract** to parse nested API errors, obtain CSRF token and add `X-CSRF-Token` to state-changing authenticated requests.
- [ ] **Step 5: Run `go test ./internal/api ./internal/auth`; expect PASS.**

## Task 5: CLI Password Reset and Process Startup Wiring

**Files:**
- Modify: `internal/cli/console.go`
- Create: `internal/cli/resetpassword.go`
- Create: `internal/cli/resetpassword_test.go`
- Modify: `cmd/corvex/main.go`
- Modify: `internal/config/config.go`

**Interfaces:**
- `cli.ResetPassword(ctx context.Context, authService *auth.Service, input io.Reader, output io.Writer) error`.
- Main initializes DB/migrations/key/auth service once, passes dependencies through `api.Dependencies`, handles signals, and disables placeholder goroutines.

- [ ] **Step 1: Write failing tests**
  - `TestResetPasswordUsesPRDConditionA` and `TestResetPasswordUsesPRDConditionB` with injected input; assert prompts and session revocation.
  - `TestStartupUsesPersistentJWTKey` verifies key is loaded before serving.
  - `TestRouterReceivesRealDependencies` uses `httptest` against setup/auth endpoints.
- [ ] **Step 2: Run `go test ./internal/cli ./cmd/corvex -run 'TestResetPassword|TestStartup|TestRouter' -count=1 -v`; expect failures.**
- [ ] **Step 3: Implement hidden terminal password input with `golang.org/x/term` when stdin is a terminal; use injected reader for tests. Wire real auth/router services and remove fake CLI behavior from this path.**
- [ ] **Step 4: Run focused tests; expect PASS.**
- [ ] **Step 5: Run `go test ./internal/cli ./cmd/corvex ./internal/api`; expect PASS.**

## Task 6: Embedded Frontend Build and Runtime Fallback

**Files:**
- Create: `internal/web/embed.go`
- Create: `internal/web/handler.go`
- Create: `internal/web/handler_test.go`
- Modify: `Makefile`
- Modify: `cmd/corvex/main.go`
- Modify: `.gitignore`

**Interfaces:**
- `web.Handler(fs fs.FS) http.Handler` serves static assets and SPA route fallback; missing asset paths return 404, application routes return embedded `index.html`.
- `go:embed` includes `internal/web/dist/**`; Make target copies `frontend/dist/` into `internal/web/dist/` before compile.

- [ ] **Step 1: Write failing HTTP tests**
  - `TestHandlerServesIndexAndAssets` serves index and a fixture asset.
  - `TestHandlerSPAPathFallsBackToIndex` serves index for `/console`.
  - `TestHandlerMissingAssetReturns404` prevents missing JS/CSS from silently returning HTML.
- [ ] **Step 2: Run `go test ./internal/web -count=1 -v`; expect package/handler failures.**
- [ ] **Step 3: Implement embed package, static handler, Makefile copy/build dependency; mount handler at `/` only after API routes.**
- [ ] **Step 4: Run `npm ci && npm run typecheck && npm run build` from `frontend/`, then `go test ./internal/web`; expect PASS.**
- [ ] **Step 5: Run `make build`; expect binary serves embedded frontend from a working directory outside project root.**

## Task 7: Core Provider Installation and Server Record CRUD

**Files:**
- Create: `internal/server/types.go`
- Create: `internal/server/provider.go`
- Create: `internal/server/provider_test.go`
- Create: `internal/server/repository.go`
- Create: `internal/server/repository_test.go`
- Modify: `internal/server/manager.go`
- Create: additive server migration if required.

**Interfaces:**
- `ServerSpec{Name, Edition, CoreType, Version, Directory, Port, MemoryMinMB, MemoryMaxMB, JavaPath}`.
- `ServerRecord{ID, ServerSpec, Status, PID, StartedAt, Error}`.
- `CoreProvider.Resolve(ctx, version string) (Artifact, error)` where `Artifact` includes URL, SHA256, filename, version.
- `CoreProvider.Install(ctx, spec ServerSpec, destination string) error` downloads to temp file, verifies SHA-256, atomically places file.
- `Manager.Create(ctx, ServerSpec) (ServerRecord, error)`, `Get(ctx,id)`, `List(ctx)`, `Delete(ctx,id)`.

- [ ] **Step 1: Write failing tests**
  - `TestCreateRejectsInvalidCoreEditionMemoryAndPath` asserts precise validation failures.
  - `TestCreateRejectsDatabaseDuplicateAndOSPortConflict` holds a real local listener and attempts same port.
  - `TestInstallRejectsMissingOrMismatchedChecksum` asserts no artifact left at destination after failure.
  - `TestInstallUsesProviderHTTPClient` uses `httptest.Server`, never external network.
  - `TestServerCRUDPersistsAcrossManagerRestart` reconstructs manager and checks record remains.
- [ ] **Step 2: Run `go test ./internal/server -run 'TestCreate|TestInstall|TestServerCRUD' -count=1 -v`; expect failures.**
- [ ] **Step 3: Implement provider interface and testable HTTP client**; add concrete official Vanilla/Paper/Purpur metadata adapters only for provider endpoints with SHA-256. Reject incomplete checksum metadata.
- [ ] **Step 4: Implement CRUD and port checks**; ensure all server paths resolve below configured server root and create isolated directories.
- [ ] **Step 5: Run focused tests; expect PASS.**
- [ ] **Step 6: Run `go test ./internal/server ./internal/db`; expect PASS.**

## Task 8: Java Validation, Process Lifecycle, and Abnormal-Exit Containment

**Files:**
- Create: `internal/server/process.go`
- Create: `internal/server/process_linux.go`
- Create: `internal/server/process_windows.go`
- Create: process-specific tests and build-tagged integration tests.
- Modify: `internal/server/manager.go`
- Modify: `internal/server/services.go` (remove process placeholder).

**Interfaces:**
- `Process.Start(ctx, ServerRecord) error`; `WriteCommand(command string) error`; `Wait() error`; `Stop(ctx) error`; `Kill() error`; `PID() int`.
- `Manager.Start(ctx,id) error`, `Stop(ctx,id) error`, `Restart(ctx,id) error`, `Kill(ctx,id,confirmed bool) error`, `StopAll(ctx) error`.
- `LogSink.Append(ctx,id,level,message string) error`; `LogBuffer` retains latest 5,000 lines in memory.

- [ ] **Step 1: Write failing tests**
  - `TestJavaValidationRejectsMissingAndIncompatibleRuntime` uses a fake executable for output/version cases.
  - `TestProcessReadsOutputWritesStdinAndStops` launches test helper process; asserts output captured, command reaches stdin, graceful stop exits.
  - `TestManagerPersistsStartingRunningStoppingOfflineAndCrashed` verifies DB state transitions on success and nonzero exit.
  - `TestForceKillRequiresExplicitConfirmation` rejects false confirmation.
  - `TestAbnormalParentExitTerminatesChild` starts child worker, kills parent test process, waits for child exit; run on both Windows and Linux CI.
  - `TestStopTimeoutTerminatesAndReports` verifies timeout path and log message.
- [ ] **Step 2: Run `go test ./internal/server -run 'TestJavaValidation|TestProcess|TestManager|TestForceKill|TestAbnormalParentExit|TestStopTimeout' -count=1 -v`; expect failures.**
- [ ] **Step 3: Implement fixed argument-list launch** (`java -Xms... -Xmx... -jar <jar> nogui`), separate stdout/stderr scanners with bounded lines, stdin command writer, DB transitions, 5,000-line ring buffer, disk log persistence.
- [ ] **Step 4: Implement Linux parent-death signal with parent PID race check; implement Windows Job Object with kill-on-close; make normal stop send `stop`, wait 60s, then terminate and report.**
- [ ] **Step 5: Run focused process tests on current OS; expect PASS. Cross-compile with `GOOS=linux GOARCH=amd64 go test -c ./internal/server` and Windows package tests on Windows CI; document OS limitation if cross-host runtime test cannot run locally.**
- [ ] **Step 6: Run `go test -race ./internal/server ./internal/db`; expect PASS.**

## Task 9: Durable Console and Authenticated WebSocket

**Files:**
- Modify: `internal/eventbus/bus.go`
- Create: `internal/eventbus/bus_test.go`
- Create: `internal/server/console.go`
- Create: `internal/server/console_test.go`
- Create: `internal/api/ws.go`
- Create: `internal/api/ws_test.go`

**Interfaces:**
- `eventbus.Event{Type, ServerID, At, Data}`; `Subscribe(ctx,eventType,handler) (unsubscribe func())`; `Publish(event)`.
- WS channel format: `console:<serverId>`, `status:<serverId>`; message types `subscribe`, `unsubscribe`, `command`, `event`, `error`, `ping`, `pong`.

- [ ] **Step 1: Write failing tests**
  - `TestBusUnsubscribeAndPublishWithoutLockingHandlers` validates unsubscribe and safe reentrant publish.
  - `TestConsoleRingBufferCapsAt5000` checks oldest lines removed after 5,001 writes.
  - `TestWSRejectsMissingInvalidAndRevokedSessionBeforeUpgrade` asserts 401 and no protocol upgrade.
  - `TestWSAuthorizedSubscribeStreamsConsoleEvent` asserts subscribed channel receives newly written log.
  - `TestWSCommandDeniedWhenServerOffline` asserts stable WS error and no command reaches process.
  - `TestWSHeartbeatTimeoutAndFrameLimit` verifies 20-second server ping policy, 60-second deadline, and max frame bounds using injectable clock/config.
- [ ] **Step 2: Run `go test ./internal/eventbus ./internal/server ./internal/api -run 'TestBus|TestConsole|TestWS' -count=1 -v`; expect failures.**
- [ ] **Step 3: Implement event fanout, console persistence/buffer, WS auth and server ownership before upgrade; cap subscriptions/frames/queues; track heartbeat deadlines and command actor for audit.**
- [ ] **Step 4: Run focused tests; expect PASS.**
- [ ] **Step 5: Run `go test -race ./internal/eventbus ./internal/server ./internal/api`; expect PASS.**

## Task 10: Connect Frontend Setup, Login, Servers, and Console

**Files:**
- Modify: `frontend/src/lib/api.ts`
- Modify: `frontend/src/hooks/useApi.ts`
- Create: `frontend/src/hooks/useAuth.ts`
- Create: `frontend/src/hooks/useServers.ts`
- Modify: `frontend/src/pages/Login.tsx`
- Modify: `frontend/src/pages/Setup.tsx`
- Modify: `frontend/src/pages/Overview.tsx`
- Modify: `frontend/src/pages/Console.tsx`
- Create: `frontend/src/hooks/useWebSocket.ts`

**Interfaces:**
- `useAuth()` calls `/api/setup/status`, `/api/auth/csrf`, `/api/auth/login`, `/api/auth/logout`, `/api/auth/me`.
- `useServers()` uses `GET /api/servers` and server action endpoints. Demo fixtures are enabled only by explicit Vite development flag and are never presented after a failed production API call.
- `useWebSocket(channel, onMessage)` authenticates with session cookie, subscribes, sends command, reconnects exponential backoff, and stops retries when unmounted.

- [ ] **Step 1: Write small assert-based frontend tests only if existing runner exists; otherwise define browser smoke checklist in README:** Setup status chooses `/setup` vs `/login`; failed API call displays error and does not mutate server; start action updates only after API success; console filters and keeps newest 5,000 WS lines; unmount closes/reconnect timer.
- [ ] **Step 2: Run existing `npm run typecheck`; confirm expected failures from new hook contracts if types are written first.**
- [ ] **Step 3: Implement API hooks and connect forms/actions.**
- [ ] **Step 4: Run `npm run typecheck && npm run build` from `frontend/`; expect PASS.**
- [ ] **Step 5: Run backend + frontend in local integration smoke; setup owner, login, list servers, start fake Java server, stream console line, send console command, stop server.**

## Task 11: Full Acceptance and Build Verification

**Files:**
- Create: `tests/integration/backend_test.go`
- Create: `tests/integration/process_helper_test.go`
- Modify: `Makefile`
- Modify: `README.md`

**Interfaces:**
- Runnable integration suite boots router with temporary SQLite/config and fake Java process; does not call official external APIs.
- `make build` creates frontend, copies into embed package, and builds `bin/corvex`.

- [ ] **Step 1: Write acceptance tests**
  - `TestOwnerSetupLoginServerLifecycleConsole` exercises setup → login → server record → fake process lifecycle → logs and command → logout.
  - `TestRestartKeepsSessionValid` stops and reopens app with same config directory; session remains valid.
  - `TestPanelCrashTerminatesManagedChild` subprocess test validates chosen Option B.
  - `TestEmbeddedFrontendServedFromExternalWorkingDirectory` launches built binary outside repo and fetches `/` plus JS asset.
- [ ] **Step 2: Run `go test ./tests/integration -count=1 -v`; verify failures expose missing integration behavior.**
- [ ] **Step 3: Wire integration fixtures and make targets; ensure all tests use temporary directories and fake providers/processes.**
- [ ] **Step 4: Run `go test ./...`, `npm run typecheck`, `npm run build`, `make build`, and `go mod verify`; all must pass.**
- [ ] **Step 5: Update README with verified setup/run/auth/server/console commands and explicitly list deferred features.**

## Deferred Beyond This Plan

Do not implement in these tasks: metrics collection/24-hour retention, file uploads/editor/archive, backups/restore/retention, scheduler, multi-user Admin/Moderator RBAC, Discord bot/config encryption/chat bridge/slash commands, Bedrock/Forge/Fabric/Spigot, plugin/mod installation, installers and release automation. These remain subsequent plans after Tasks 1–11 pass.

## Self-Review

- [x] Spec scope mapped to Tasks 1–11; PRD later feature groups remain explicitly deferred.
- [x] Security Review Focus has a named regression test under each owning task.
- [x] Task interfaces chain auth → API → manager → process → eventbus/WS → frontend.
- [x] Exact verification commands included for each task.
- [x] Current migration test file is extended, not duplicated.
- [x] Git commits intentionally omitted because current workspace has no `.git`; do not initialize Git without user direction.
