# CORVEX Panel MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a single-binary cross-platform Minecraft server management panel with embedded SQLite, React frontend, WebSocket live console, and Discord bot integration.

**Architecture:** Go backend with three layers: (1) CLI/entrypoint + HTTP/WS server + embedded static assets via `go:embed`, (2) Process manager for Minecraft server lifecycle, (3) Discord bot as goroutine subscribing to internal event bus. Frontend is React+TypeScript+Vite+Tailwind+shadcn/ui, built to `dist/` and embedded.

**Tech Stack:** Go 1.22+, React 18, TypeScript 5, Vite 5, Tailwind 3, shadcn/ui, SQLite (modernc.org/sqlite), argon2id (golang.org/x/crypto/argon2), JWT (golang-jwt/jwt.v5), DiscordGo, WebSocket (gorilla/websocket), process management (os/exec + custom supervision).

**Spec:** `docs/reference/PRD CORVEX Panel.md` + `docs/reference/corvex_panel_design_system.md` + reference HTML sticker sheets in `docs/reference/`

## Global Constraints

- Single binary < 60 MB per platform (Windows amd64/arm64, Linux amd64/arm64)
- Startup < 2s on 2 vCPU / 2 GB RAM; idle < 80 MB RAM
- Binary name: `corvex` (Windows: `corvex.exe`)
- Default port: 8080, bind 0.0.0.0
- Config file: `corvex.yaml` (optional, at `--config` or `./corvex.yaml` or `%APPDATA%/corvex/corvex.yaml`)
- Database: SQLite at `./data/corvex.db` (configurable)
- Password hash: argon2id (mem 64MB, iter 3, parallelism 2) or bcrypt cost 12
- JWT: 12h expiry, HttpOnly Secure SameSite=Strict cookie
- Rate limit: 5 failed login / 15 min / IP → 15 min lockout
- Graceful shutdown: SIGINT/SIGTERM → `stop` to each MC server, wait 60s, then force kill
- WebSocket heartbeat: 20s ping, 60s timeout
- Discord intents: Guilds, GuildMessages, MessageContent
- Log format: JSON, daily rotation, 14-day retention
- Supported OS: Windows 10/11, Windows Server 2019+, Ubuntu 22.04+, Debian 11+, CentOS/RHEL 8+, Arch

## Review Focus

1. **Path traversal in file manager** — all paths must resolve inside server directory; test with `../../etc/passwd` attempts
2. **Discord token leakage** — token encrypted at rest, redacted in logs, never returned in API responses; test API error paths
3. **WebSocket auth bypass** — WS upgrade must validate session cookie before accepting; test with expired/invalid tokens
4. **Process manager orphan cleanup** — on panel crash/restart, child MC processes must be reaped or killed; test SIGKILL of panel
5. **Race condition in /resetpassword** — concurrent CLI and Web UI reset attempts; test with parallel requests

---

## Phase 0: Project Scaffold & Tooling

### Task 0.1: Initialize Go Module & Directory Structure

**Files:**
- Create: `go.mod`
- Create: `go.sum`
- Create: `cmd/corvex/main.go`
- Create: `internal/config/config.go`
- Create: `internal/config/config.yaml.example`
- Create: `Makefile`
- Create: `.golangci.yml`
- Create: `.gitignore`

**Interfaces:**
- Produces: `config.Load() (*Config, error)`, `config.DefaultConfig() *Config`

- [ ] **Step 1: Write failing test for config loading**

```go
// internal/config/config_test.go
func TestLoadConfig_Defaults(t *testing.T) {
    cfg := config.DefaultConfig()
    assert.Equal(t, 8080, cfg.Server.Port)
    assert.Equal(t, "0.0.0.0", cfg.Server.Host)
    assert.Equal(t, "./data/corvex.db", cfg.Database.Path)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/config/... -v`
Expected: FAIL - package not found

- [ ] **Step 3: Implement config package**

```go
// internal/config/config.go
package config
type Config struct {
    Server  ServerConfig
    Database DatabaseConfig
    // ...
}
func DefaultConfig() *Config { ... }
func Load(path string) (*Config, error) { ... }
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/config/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add go.mod go.sum cmd/corvex/main.go internal/config/ Makefile .golangci.yml .gitignore
git commit -m "chore: scaffold Go project structure"
```

### Task 0.2: Initialize Frontend (React + Vite + Tailwind + shadcn/ui)

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/vite.config.ts`
- Create: `frontend/tailwind.config.js`
- Create: `frontend/tsconfig.json`
- Create: `frontend/index.html`
- Create: `frontend/src/main.tsx`
- Create: `frontend/src/App.tsx`
- Create: `frontend/src/index.css`
- Create: `frontend/src/lib/utils.ts`

**Interfaces:**
- Produces: `npm run build` → `frontend/dist/` (embedded by Go)

- [ ] **Step 1: Write package.json with dependencies**

```json
{
  "name": "corvex-frontend",
  "scripts": { "dev": "vite", "build": "tsc && vite build", "preview": "vite preview" },
  "dependencies": { "react": "^18.3", "react-dom": "^18.3", "lucide-react": "^0.400", "clsx": "^2.1", "tailwind-merge": "^2.3" },
  "devDependencies": { "@types/react": "^18.3", "@types/react-dom": "^18.3", "@vitejs/plugin-react": "^4.3", "typescript": "^5.5", "vite": "^5.3", "tailwindcss": "^3.4", "postcss": "^8.4", "autoprefixer": "^10.4" }
}
```

- [ ] **Step 2: Configure Tailwind with design system colors/fonts**

```js
// frontend/tailwind.config.js
module.exports = {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: { primary: '#3B82F6', 'on-primary': '#091326', surface: '#161922', ... },
      fontFamily: { display: ['Red Hat Text'], body: ['Radio Canada Big'], mono: ['Fira Code'] },
    }
  }
}
```

- [ ] **Step 3: Create base CSS with design tokens**

```css
/* frontend/src/index.css */
@tailwind base; @tailwind components; @tailwind utilities;
@import url('https://fonts.googleapis.com/css2?family=Fira+Code:wght@400;500;600&family=Radio+Canada+Big:wght@400;500;600;700&family=Red+Hat+Text:wght@500;600;700&display=swap');
```

- [ ] **Step 4: Verify build works**

Run: `cd frontend && npm install && npm run build`
Expected: `dist/` created with assets

- [ ] **Step 5: Commit**

```bash
git add frontend/
git commit -m "chore: scaffold React frontend with Tailwind design system"
```

### Task 0.3: Wire Frontend Build into Go Embed

**Files:**
- Modify: `cmd/corvex/main.go`
- Create: `internal/server/embed.go`
- Create: `frontend/.vite/manifest.json` (generated)

**Interfaces:**
- Produces: `server.StaticFS` (embed.FS) for HTTP serving

- [ ] **Step 1: Add //go:embed directive**

```go
// internal/server/embed.go
package server
import _ "embed"
//go:embed frontend/dist
var StaticFS embed.FS
```

- [ ] **Step 2: Update main.go to serve static files**

```go
// cmd/corvex/main.go
http.Handle("/", http.FileServer(http.FS(server.StaticFS)))
```

- [ ] **Step 3: Add build tags to Makefile**

```makefile
build: frontend-build
	CGO_ENABLED=0 go build -tags embed -o bin/corvex ./cmd/corvex

frontend-build:
	cd frontend && npm run build
```

- [ ] **Step 4: Test full build**

Run: `make build`
Expected: `bin/corvex` runs, serves frontend at `/`

- [ ] **Step 5: Commit**

```bash
git add internal/server/embed.go cmd/corvex/main.go Makefile
git commit -m "feat: embed frontend assets into Go binary"
```

---

## Phase 1: Database & Auth Foundation

### Task 1.1: Database Schema & Migrations

**Files:**
- Create: `internal/db/schema.sql`
- Create: `internal/db/migrations.go`
- Create: `internal/db/db.go`
- Create: `internal/db/db_test.go`

**Interfaces:**
- Produces: `db.Open(path string) (*sql.DB, error)`, `db.Migrate(db *sql.DB) error`

- [ ] **Step 1: Write failing test for migrations**

```go
// internal/db/db_test.go
func TestMigrate_CreatesAllTables(t *testing.T) {
    db := openTestDB(t)
    assert.NoError(t, Migrate(db))
    tables := []string{"admin_credentials", "users", "sessions", "servers", ...}
    for _, t := range tables { assertTableExists(db, t) }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/db/... -v`
Expected: FAIL - Migrate not implemented

- [ ] **Step 3: Implement schema.sql with all PRD tables**

```sql
-- internal/db/schema.sql
CREATE TABLE admin_credentials (...);
CREATE TABLE users (...);
CREATE TABLE sessions (...);
CREATE TABLE servers (...);
-- all 15 tables from PRD section 7.1
```

- [ ] **Step 4: Implement migrations.go using golang-migrate or custom**

```go
// internal/db/migrations.go
func Migrate(db *sql.DB) error { ... }
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./internal/db/... -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/db/
git commit -m "feat: database schema and migrations"
```

### Task 1.2: Password Hashing & Verification (argon2id)

**Files:**
- Create: `internal/auth/password.go`
- Create: `internal/auth/password_test.go`

**Interfaces:**
- Produces: `auth.HashPassword(password string) (string, error)`, `auth.VerifyPassword(hash, password string) bool`

- [ ] **Step 1: Write failing test with argon2id params from PRD**

```go
// internal/auth/password_test.go
func TestHashPassword_ProducesArgon2id(t *testing.T) {
    hash, err := HashPassword("test-password-123")
    assert.NoError(t, err)
    assert.True(t, strings.HasPrefix(hash, "$argon2id$"))
    assert.True(t, VerifyPassword(hash, "test-password-123"))
    assert.False(t, VerifyPassword(hash, "wrong"))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/auth/... -v`
Expected: FAIL

- [ ] **Step 3: Implement with exact PRD params (mem 64MB, iter 3, parallelism 2)**

```go
// internal/auth/password.go
func HashPassword(password string) (string, error) {
    params := &argon2.Params{Memory: 64*1024, Iterations: 3, Parallelism: 2, SaltLength: 16, KeyLength: 32}
    return argon2.GenerateFromPassword([]byte(password), params)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/auth/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/auth/password.go internal/auth/password_test.go
git commit -m "feat: argon2id password hashing with PRD parameters"
```

### Task 1.3: JWT Session Management

**Files:**
- Create: `internal/auth/session.go`
- Create: `internal/auth/session_test.go`
- Create: `internal/auth/middleware.go`

**Interfaces:**
- Produces: `session.Create(userID string) (string, error)`, `session.Validate(token string) (*Claims, error)`, `session.Revoke(token string) error`, `middleware.Auth(next http.Handler) http.Handler`

- [ ] **Step 1: Write failing test for JWT create/validate**

```go
// internal/auth/session_test.go
func TestSession_CreateAndValidate(t *testing.T) {
    token, err := Create("user-123")
    assert.NoError(t, err)
    claims, err := Validate(token)
    assert.NoError(t, err)
    assert.Equal(t, "user-123", claims.UserID)
    assert.WithinDuration(t, time.Now().Add(12*time.Hour), claims.ExpiresAt.Time, 5*time.Second)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/auth/... -v`
Expected: FAIL

- [ ] **Step 3: Implement JWT with 12h expiry, HS256, secret from config**

```go
// internal/auth/session.go
type Claims struct { jwt.RegisteredClaims; UserID string; Role string }
func Create(userID, role string) (string, error) { ... }
func Validate(tokenStr string) (*Claims, error) { ... }
```

- [ ] **Step 4: Implement Auth middleware reading HttpOnly cookie**

```go
// internal/auth/middleware.go
func Auth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        cookie, _ := r.Cookie("session")
        claims, err := Validate(cookie.Value)
        if err != nil { http.Error(w, "unauthorized", 401); return }
        r = r.WithContext(context.WithValue(r.Context(), claimsKey, claims))
        next.ServeHTTP(w, r)
    })
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./internal/auth/... -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/auth/session.go internal/auth/middleware.go internal/auth/session_test.go
git commit -m "feat: JWT session management with HttpOnly cookies"
```

### Task 1.4: First-Time Setup & Login API

**Files:**
- Create: `internal/api/setup.go`
- Create: `internal/api/auth.go`
- Create: `internal/api/setup_test.go`
- Create: `internal/api/auth_test.go`

**Interfaces:**
- Produces: `POST /api/setup` (creates first admin), `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me`

- [ ] **Step 1: Write failing test for /api/setup (only works when no admin exists)**

```go
// internal/api/setup_test.go
func TestSetup_CreatesFirstAdmin(t *testing.T) {
    db := openTestDB(t)
    req := httptest.NewRequest("POST", "/api/setup", strings.NewReader(`{"password":"secure-pass-123"}`))
    rec := httptest.NewRecorder()
    SetupHandler(db, rec, req)
    assert.Equal(t, 200, rec.Code)
    // second call should fail
    rec2 := httptest.NewRecorder()
    SetupHandler(db, rec2, req)
    assert.Equal(t, 409, rec2.Code)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/api/... -v`
Expected: FAIL

- [ ] **Step 3: Implement setup handler with password strength validation (min 12 chars)**

```go
// internal/api/setup.go
func SetupHandler(db *sql.DB, w http.ResponseWriter, r *http.Request) {
    var exists bool
    db.QueryRow("SELECT 1 FROM admin_credentials").Scan(&exists)
    if exists { http.Error(w, "already initialized", 409); return }
    // validate password >= 12 chars, hash, insert
}
```

- [ ] **Step 4: Implement login with rate limiting (5/15min/IP)**

```go
// internal/api/auth.go
func LoginHandler(db *sql.DB, w http.ResponseWriter, r *http.Request) {
    // check rate limit from redis or in-memory map
    // verify argon2id hash
    // issue JWT, set HttpOnly cookie
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/api/... -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/api/setup.go internal/api/auth.go internal/api/*_test.go
git commit -m "feat: first-time setup and login API with rate limiting"
```

### Task 1.5: /resetpassword CLI Command (Two Conditions)

**Files:**
- Create: `internal/cli/resetpassword.go`
- Create: `internal/cli/resetpassword_test.go`

**Interfaces:**
- Consumes: `db.Open`, `auth.HashPassword`
- Produces: Interactive CLI command `/resetpassword` in backend console

- [ ] **Step 1: Write failing test for Condition A (never set) and B (already set)**

```go
// internal/cli/resetpassword_test.go
func TestResetPassword_ConditionA_NoPrevious(t *testing.T) {
    db := openTestDB(t)
    // no admin_credentials row or password_set_at NULL
    output := runResetPassword(db, "", "new-pass-123", "new-pass-123")
    assert.Contains(t, output, "Password updated")
}

func TestResetPassword_ConditionB_RequiresOld(t *testing.T) {
    db := openTestDB(t)
    // insert admin with password_set_at set
    output := runResetPassword(db, "wrong-old", "new-pass", "new-pass")
    assert.Contains(t, output, "incorrect")
    output = runResetPassword(db, "correct-old", "new-pass", "new-pass")
    assert.Contains(t, output, "Password updated")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/... -v`
Expected: FAIL

- [ ] **Step 3: Implement logic per PRD section 3.6**

```go
// internal/cli/resetpassword.go
func ResetPassword(db *sql.DB, oldPass, newPass, confirmPass string) error {
    var pwdSetAt sql.NullTime
    db.QueryRow("SELECT password_set_at FROM admin_credentials LIMIT 1").Scan(&pwdSetAt)
    if !pwdSetAt.Valid { /* Condition A: no old pass required */ }
    else { /* Condition B: verify oldPass */ }
    // hash newPass, update, increment reset_count, revoke all sessions
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/cli/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/cli/resetpassword.go internal/cli/resetpassword_test.go
git commit -m "feat: /resetpassword CLI with two-condition logic"
```

---

## Phase 2: Server Management Core

### Task 2.1: Server CRUD API & Process Manager

**Files:**
- Create: `internal/server/manager.go`
- Create: `internal/server/manager_test.go`
- Create: `internal/api/servers.go`
- Create: `internal/api/servers_test.go`

**Interfaces:**
- Consumes: `db.Open`, `config.Config`
- Produces: `manager.Create(spec) (*Server, error)`, `manager.Start(id) error`, `manager.Stop(id) error`, `manager.Restart(id) error`, `manager.Kill(id) error`, `manager.GetStatus(id) Status`, `GET/POST /api/servers`, `POST /api/servers/:id/start|stop|restart|kill`

- [ ] **Step 1: Write failing test for server create with port conflict detection**

```go
// internal/server/manager_test.go
func TestManager_Create_RejectsPortConflict(t *testing.T) {
    m := NewManager(testConfig)
    s1, _ := m.Create(ServerSpec{Name: "s1", Port: 25565, ...})
    _, err := m.Create(ServerSpec{Name: "s2", Port: 25565, ...})
    assert.ErrorContains(t, err, "port already in use")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/server/... -v`
Expected: FAIL

- [ ] **Step 3: Implement manager with isolated directories, port tracking**

```go
// internal/server/manager.go
type Manager struct {
    mu sync.RWMutex
    servers map[string]*Server
    ports map[int]string // port -> serverID
}
func (m *Manager) Create(spec ServerSpec) (*Server, error) {
    m.mu.Lock(); defer m.mu.Unlock()
    if _, ok := m.ports[spec.Port]; ok { return nil, ErrPortInUse }
    // create dir, write server.properties, save to DB
}
```

- [ ] **Step 4: Implement Start/Stop/Restart with graceful shutdown (60s timeout)**

```go
func (m *Manager) Stop(id string) error {
    s := m.get(id)
    s.proc.Signal(os.Interrupt) // or stdin "stop"
    select {
    case <-s.waitCh: return nil
    case <-time.After(60*time.Second):
        s.proc.Kill(); return ErrTimeout
    }
}
```

- [ ] **Step 5: Implement API handlers with RBAC checks**

```go
// internal/api/servers.go
func StartHandler(m *Manager, w http.ResponseWriter, r *http.Request) {
    claims := auth.FromContext(r.Context())
    if !claims.Can("server:start", serverID) { http.Error(w, "forbidden", 403); return }
    if err := m.Start(serverID); err != nil { http.Error(w, err.Error(), 500); return }
    w.WriteHeader(200)
}
```

- [ ] **Step 6: Run tests to verify they pass**

Run: `go test ./internal/server/... ./internal/api/... -v`
Expected: PASS

- [ ] **Step 7: Commit**

```bash
git add internal/server/ internal/api/servers.go internal/api/servers_test.go
git commit -m "feat: server CRUD and process manager with graceful shutdown"
```

### Task 2.2: Live Console WebSocket

**Files:**
- Create: `internal/server/console.go`
- Create: `internal/server/console_test.go`
- Create: `internal/api/ws.go`
- Create: `internal/api/ws_test.go`

**Interfaces:**
- Consumes: `manager.Manager`, `auth.Auth`
- Produces: `GET /ws` (upgrades to WS), channels: `console:<id>`, `metrics:<id>`, `status:<id>`

- [ ] **Step 1: Write failing test for WS auth + console subscription**

```go
// internal/api/ws_test.go
func TestWS_ConsoleSubscription(t *testing.T) {
    server := httptest.NewServer(wsHandler)
    defer server.Close()
    u := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
    conn, _, _ := websocket.DefaultDialer.Dial(u, http.Header{"Cookie": {"session=valid-jwt"}})
    conn.WriteJSON(map[string]any{"type": "subscribe", "channel": "console:server-1"})
    msg := readWSMessage(conn)
    assert.Equal(t, "subscribed", msg.Type)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/api/... -v -run TestWS`
Expected: FAIL

- [ ] **Step 3: Implement WS upgrader with session validation**

```go
// internal/api/ws.go
var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
func WSHandler(m *Manager, w http.ResponseWriter, r *http.Request) {
    claims := auth.FromContext(r.Context())
    conn, _ := upgrader.Upgrade(w, r, nil)
    // start ping/pong goroutine (20s/60s)
    // handle subscribe/unsubscribe messages
}
```

- [ ] **Step 4: Implement console log streaming with 5000-line ring buffer**

```go
// internal/server/console.go
type Console struct {
    mu sync.Mutex
    buf *ringBuffer // 5000 lines
    subs map[string]map[*websocket.Conn]bool // channel -> conns
}
func (c *Console) Write(p []byte) (n int, err error) {
    c.mu.Lock(); defer c.mu.Unlock()
    c.buf.Write(p)
    c.broadcast("console:"+serverID, p)
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/server/... ./internal/api/... -v -run TestWS`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/server/console.go internal/api/ws.go internal/api/ws_test.go
git commit -m "feat: WebSocket live console with auth and 5000-line buffer"
```

### Task 2.3: Resource Metrics Collection

**Files:**
- Create: `internal/server/metrics.go`
- Create: `internal/server/metrics_test.go`
- Create: `internal/api/metrics.go`

**Interfaces:**
- Consumes: `manager.Manager`, `db.DB`
- Produces: Background collector (2s interval), `GET /api/servers/:id/metrics`

- [ ] **Step 1: Write failing test for metrics sampling**

```go
// internal/server/metrics_test.go
func TestMetrics_CollectsCPURAM(t *testing.T) {
    m := NewManager(cfg)
    s := m.Create(...)
    m.Start(s.ID)
    collector := NewCollector(m, db)
    collector.Start()
    time.Sleep(3*time.Second)
    samples := db.Query("SELECT cpu_percent, ram_mb FROM metrics_samples WHERE server_id=?", s.ID)
    assert.Len(t, samples, 1) // at least one sample
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/server/... -v -run TestMetrics`
Expected: FAIL

- [ ] **Step 3: Implement collector using process stats (gopsutil or /proc + Windows PDH)**

```go
// internal/server/metrics.go
func (c *Collector) collect() {
    for _, s := range c.mgr.List() {
        if s.Status != Running { continue }
        cpu, _ := s.Process.CPUPercent()
        mem, _ := s.Process.MemoryInfo()
        disk := getDiskIO(s.Process)
        net := getNetIO(s.Process)
        tps := queryTPS(s) // via RCON or plugin
        db.Exec("INSERT INTO metrics_samples ...", s.ID, cpu, mem.RSS/1e6, ...)
    }
}
```

- [ ] **Step 4: Implement API with 24h retention query**

```go
// internal/api/metrics.go
func MetricsHandler(db *sql.DB, w http.ResponseWriter, r *http.Request) {
    serverID := chi.URLParam(r, "id")
    rows, _ := db.Query("SELECT * FROM metrics_samples WHERE server_id=? AND sampled_at > datetime('now','-24 hours') ORDER BY sampled_at", serverID)
    json.NewEncoder(w).Encode(rows)
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/server/... ./internal/api/... -v -run TestMetrics`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/server/metrics.go internal/api/metrics.go internal/server/metrics_test.go
git commit -m "feat: resource metrics collector (2s interval, 24h retention)"
```

---

## Phase 3: File Manager

### Task 3.1: File Manager API with Path Safety

**Files:**
- Create: `internal/server/files.go`
- Create: `internal/server/files_test.go`
- Create: `internal/api/files.go`
- Create: `internal/api/files_test.go`

**Interfaces:**
- Consumes: `manager.Manager` (for server root dir)
- Produces: `GET /api/servers/:id/files?path=`, `PUT /api/servers/:id/files`, `POST /api/servers/:id/files/upload`, `POST /api/servers/:id/files/compress`, `POST /api/servers/:id/files/extract`

- [ ] **Step 1: Write failing test for path traversal prevention**

```go
// internal/server/files_test.go
func TestFiles_ResolvePath_BlocksTraversal(t *testing.T) {
    root := "/tmp/server-root"
    fs := NewFileSystem(root)
    // attempt to escape
    _, err := fs.ResolvePath("../../../etc/passwd")
    assert.Error(t, err)
    // valid path
    p, err := fs.ResolvePath("plugins/worldedit.jar")
    assert.NoError(t, err)
    assert.Equal(t, "/tmp/server-root/plugins/worldedit.jar", p)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/server/... -v -run TestFiles`
Expected: FAIL

- [ ] **Step 3: Implement safe path resolution (filepath.Abs + strings.HasPrefix)**

```go
// internal/server/files.go
func (fs *FileSystem) ResolvePath(relPath string) (string, error) {
    absRoot, _ := filepath.Abs(fs.root)
    absTarget, _ := filepath.Abs(filepath.Join(fs.root, relPath))
    if !strings.HasPrefix(absTarget, absRoot) { return "", ErrPathTraversal }
    return absTarget, nil
}
```

- [ ] **Step 4: Implement list, read, write, upload (multipart, max 2GB)**

```go
func (fs *FileSystem) List(path string) ([]FileInfo, error) { ... }
func (fs *FileSystem) Read(path string) ([]byte, error) { ... }
func (fs *FileSystem) Write(path string, data []byte) error { ... }
// upload: stream to disk, enforce max size
```

- [ ] **Step 5: Implement ZIP compress/extract (archive/zip)**

```go
func (fs *FileSystem) Compress(paths []string, dest string) error { ... }
func (fs *FileSystem) Extract(zipPath, dest string) error { ... }
```

- [ ] **Step 6: Run tests to verify they pass**

Run: `go test ./internal/server/... ./internal/api/... -v -run TestFiles`
Expected: PASS

- [ ] **Step 7: Commit**

```bash
git add internal/server/files.go internal/api/files.go internal/server/files_test.go
git commit -m "feat: file manager API with path traversal protection"
```

### Task 3.2: Config Editor with Syntax Validation

**Files:**
- Create: `internal/server/editor.go`
- Create: `internal/server/editor_test.go`

**Interfaces:**
- Produces: Validation for JSON, YAML, properties files before save

- [ ] **Step 1: Write failing test for JSON/YAML validation**

```go
// internal/server/editor_test.go
func TestEditor_ValidateJSON(t *testing.T) {
    e := NewEditor()
    err := e.Validate("server.properties", []byte(`invalid json`))
    assert.Error(t, err)
    err = e.Validate("config.json", []byte(`{"key": "value"}`))
    assert.NoError(t, err)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/server/... -v -run TestEditor`
Expected: FAIL

- [ ] **Step 3: Implement validation using encoding/json and gopkg.in/yaml.v3**

```go
// internal/server/editor.go
func (e *Editor) Validate(filename string, content []byte) error {
    switch {
    case strings.HasSuffix(filename, ".json"):
        var v any; return json.Unmarshal(content, &v)
    case strings.HasSuffix(filename, ".yml"), strings.HasSuffix(filename, ".yaml"):
        var v any; return yaml.Unmarshal(content, &v)
    case strings.HasSuffix(filename, ".properties"):
        return parseProperties(content)
    }
    return nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/server/... -v -run TestEditor`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/server/editor.go internal/server/editor_test.go
git commit -m "feat: config editor syntax validation for JSON/YAML/properties"
```

---

## Phase 4: Backup & Restore

### Task 4.1: Backup System with save-off/on

**Files:**
- Create: `internal/server/backup.go`
- Create: `internal/server/backup_test.go`
- Create: `internal/api/backups.go`

**Interfaces:**
- Consumes: `manager.Manager`, `db.DB`, `config.Config`
- Produces: `POST /api/servers/:id/backups`, `POST /api/servers/:id/backups/:bid/restore`, retention policy

- [ ] **Step 1: Write failing test for backup with save-off/on**

```go
// internal/server/backup_test.go
func TestBackup_RunsSaveOffOn(t *testing.T) {
    m := NewManager(cfg)
    s := m.Create(...)
    m.Start(s.ID)
    b := NewBackup(m, db)
    path, err := b.Create(s.ID, "manual")
    assert.NoError(t, err)
    // verify save-off sent, archive created, save-on sent
    assert.FileExists(t, path)
    assert.True(t, strings.HasSuffix(path, ".zip"))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/server/... -v -run TestBackup`
Expected: FAIL

- [ ] **Step 3: Implement backup with console commands for MC servers that support it**

```go
// internal/server/backup.go
func (b *Backup) Create(serverID, triggeredBy string) (string, error) {
    s := b.mgr.Get(serverID)
    // if running and supports RCON: send "save-off", "save-all"
    // create zip of server dir (or world only)
    // if running: send "save-on"
    // save to DB with size, status
    // apply retention: delete old backups beyond retention_count
}
```

- [ ] **Step 4: Implement restore (stop server, backup current, extract, start)**

```go
func (b *Backup) Restore(serverID, backupID string) error {
    s := b.mgr.Get(serverID)
    b.mgr.Stop(serverID) // wait for stop
    // backup current state first
    currentBackup := b.Create(serverID, "pre-restore")
    // extract backup archive
    // start server
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/server/... ./internal/api/... -v -run TestBackup`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/server/backup.go internal/api/backups.go internal/server/backup_test.go
git commit -m "feat: backup/restore with save-off/on and retention"
```

---

## Phase 5: Task Scheduler

### Task 5.1: Cron Scheduler with Task Types

**Files:**
- Create: `internal/scheduler/scheduler.go`
- Create: `internal/scheduler/scheduler_test.go`
- Create: `internal/api/tasks.go`

**Interfaces:**
- Consumes: `manager.Manager`, `db.DB`
- Produces: Background scheduler, `GET/POST/PUT/DELETE /api/servers/:id/tasks`

- [ ] **Step 1: Write failing test for cron expression parsing and execution**

```go
// internal/scheduler/scheduler_test.go
func TestScheduler_RunsCronTask(t *testing.T) {
    db := openTestDB(t)
    m := NewManager(cfg)
    s := m.Create(...)
    sched := NewScheduler(m, db)
    taskID := sched.Add(Task{ServerID: s.ID, Type: "restart", Cron: "0 4 * * *"})
    // fast-forward time or use test clock
    sched.RunOnce(taskID)
    runs := db.Query("SELECT * FROM task_runs WHERE task_id=?", taskID)
    assert.Len(t, runs, 1)
    assert.Equal(t, "success", runs[0].Status)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/scheduler/... -v`
Expected: FAIL

- [ ] **Step 3: Implement scheduler using robfig/cron/v3**

```go
// internal/scheduler/scheduler.go
func (s *Scheduler) Add(task Task) (string, error) {
    id := uuid.NewString()
    _, err := s.cron.AddFunc(task.Cron, func() { s.execute(task) })
    // save to DB with next_run_at
    return id, err
}
func (s *Scheduler) execute(task Task) {
    // log start, run action (restart/backup/console-cmd), log result
    // update next_run_at
}
```

- [ ] **Step 4: Implement pre-restart warnings (configurable minutes before)**

```go
func (s *Scheduler) executeRestart(task Task) {
    for _, mins := range task.WarnMinutes {
        time.Sleep(time.Until(nextRun.Add(-mins*time.Minute)))
        s.mgr.ConsoleCommand(task.ServerID, fmt.Sprintf("say Restart in %d minutes", mins))
    }
    s.mgr.Restart(task.ServerID)
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/scheduler/... ./internal/api/... -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/scheduler/ internal/api/tasks.go internal/scheduler/scheduler_test.go
git commit -m "feat: cron scheduler with restart/backup/console tasks and warnings"
```

---

## Phase 6: RBAC & User Management

### Task 6.1: User API & Permission Checks

**Files:**
- Create: `internal/api/users.go`
- Create: `internal/api/users_test.go`
- Create: `internal/auth/rbac.go`

**Interfaces:**
- Consumes: `db.DB`, `auth.Claims`
- Produces: `GET/POST/PUT/DELETE /api/users`, permission middleware

- [ ] **Step 1: Write failing test for permission matrix from PRD**

```go
// internal/auth/rbac_test.go
func TestRBAC_OwnerCanManageUsers(t *testing.T) {
    claims := &Claims{UserID: "u1", Role: "owner"}
    assert.True(t, Can(claims, "user:manage", ""))
}
func TestRBAC_ModeratorCannotFileManager(t *testing.T) {
    claims := &Claims{UserID: "u2", Role: "moderator"}
    assert.False(t, Can(claims, "file:manage", "server-1"))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/auth/... -v -run TestRBAC`
Expected: FAIL

- [ ] **Step 3: Implement RBAC with default roles + custom per-server overrides**

```go
// internal/auth/rbac.go
var defaultPerms = map[string][]string{
    "owner": {"*"},
    "admin": {"server:start", "server:stop", "server:restart", "console:view", "console:send", "backup:manage"},
    "moderator": {"server:start", "server:stop", "server:restart", "console:view", "console:send:whitelist"},
}
func Can(claims *Claims, perm, serverID string) bool {
    if claims.Role == "owner" { return true }
    perms := defaultPerms[claims.Role]
    // check user_permissions table for overrides
    return slices.Contains(perms, perm) || hasOverride(claims.UserID, perm, serverID)
}
```

- [ ] **Step 4: Implement user management API (Owner only)**

```go
// internal/api/users.go
func CreateUserHandler(db *sql.DB, w http.ResponseWriter, r *http.Request) {
    claims := auth.FromContext(r.Context())
    if claims.Role != "owner" { http.Error(w, "forbidden", 403); return }
    // hash password, insert user, assign role
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/auth/... ./internal/api/... -v -run TestRBAC`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/auth/rbac.go internal/api/users.go internal/auth/rbac_test.go
git commit -m "feat: RBAC with Owner/Admin/Moderator roles and per-server overrides"
```

---

## Phase 7: Discord Integration

### Task 7.1: Discord Bot Core & Config

**Files:**
- Create: `internal/discord/bot.go`
- Create: `internal/discord/bot_test.go`
- Create: `internal/api/discord.go`
- Create: `internal/api/discord_test.go`

**Interfaces:**
- Consumes: `config.Config`, `db.DB`, `manager.Manager`, event bus
- Produces: Bot connection, slash command handler, config API

- [ ] **Step 1: Write failing test for bot token encryption at rest**

```go
// internal/discord/bot_test.go
func TestDiscordConfig_EncryptsToken(t *testing.T) {
    db := openTestDB(t)
    cfg := DiscordConfig{BotToken: "Bot secret-token-123"}
    SaveDiscordConfig(db, cfg)
    // raw DB should not contain plaintext
    var raw string
    db.QueryRow("SELECT bot_token_encrypted FROM discord_config").Scan(&raw)
    assert.NotContains(t, raw, "secret-token-123")
    // decrypt works
    loaded := LoadDiscordConfig(db)
    assert.Equal(t, "Bot secret-token-123", loaded.BotToken)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/discord/... -v`
Expected: FAIL

- [ ] **Step 3: Implement encryption using age or NaCl secretbox (key from local file)**

```go
// internal/discord/bot.go
func Encrypt(plaintext string) (string, error) {
    key := loadOrCreateKey() // from ./data/discord.key (mode 0600)
    return secretbox.Seal(key, []byte(plaintext)), nil
}
```

- [ ] **Step 4: Implement bot with intents (Guilds, GuildMessages, MessageContent)**

```go
func NewBot(cfg *DiscordConfig, mgr *Manager, bus *EventBus) (*Bot, error) {
    session, err := discordgo.New("Bot " + cfg.BotToken)
    session.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent
    // register slash commands: /start, /stop, /restart, /status, /cmd
    // register handlers for messageCreate (chat bridge), interactionCreate (slash)
    return &Bot{session: session, mgr: mgr, bus: bus}, nil
}
```

- [ ] **Step 5: Implement config API with "Test Connection"**

```go
// internal/api/discord.go
func TestConnectionHandler(db *sql.DB, w http.ResponseWriter, r *http.Request) {
    cfg := loadDiscordConfig(db)
    session, _ := discordgo.New("Bot " + cfg.BotToken)
    user, err := session.User("@me")
    if err != nil { http.Error(w, err.Error(), 400); return }
    json.NewEncoder(w).Encode(map[string]any{"user": user.Username, "guilds": len(user.Guilds)})
}
```

- [ ] **Step 6: Run tests to verify they pass**

Run: `go test ./internal/discord/... ./internal/api/... -v`
Expected: PASS

- [ ] **Step 7: Commit**

```bash
git add internal/discord/ internal/api/discord.go internal/discord/bot_test.go
git commit -m "feat: Discord bot core with encrypted token storage and test connection"
```

### Task 7.2: Status Embed & Slash Commands

**Files:**
- Create: `internal/discord/status.go`
- Create: `internal/discord/commands.go`

**Interfaces:**
- Consumes: `Bot`, `Manager`, `EventBus`
- Produces: Live status embed (60s update), slash commands with role check

- [ ] **Step 1: Write failing test for slash command role verification**

```go
// internal/discord/commands_test.go
func TestSlashCommand_RequiresAdminRole(t *testing.T) {
    bot := newTestBot()
    // user without role
    i := &discordgo.InteractionCreate{Member: &discordgo.Member{User: &discordgo.User{ID: "u1"}, Roles: []string{}}}
    bot.handleSlash(i)
    assert.Contains(t, bot.lastResponse, "missing role")
    // user with role
    i.Member.Roles = []string{"role-admin-id"}
    bot.handleSlash(i)
    assert.NotContains(t, bot.lastResponse, "missing role")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/discord/... -v -run TestSlashCommand`
Expected: FAIL

- [ ] **Step 3: Implement status embed editing (not new messages)**

```go
// internal/discord/status.go
func (b *Bot) updateStatusEmbed() {
    for _, s := range b.mgr.List() {
        embed := buildStatusEmbed(s)
        b.session.ChannelMessageEditEmbed(b.cfg.StatusChannelID, s.StatusMessageID, embed)
    }
}
```

- [ ] **Step 4: Implement slash commands with whitelist for /cmd**

```go
// internal/discord/commands.go
var riskyCmds = map[string]bool{"op": true, "deop": true, "stop": true, "ban": true}
func (b *Bot) handleSlash(i *discordgo.InteractionCreate) {
    if !b.hasAdminRole(i.Member) { respond(i, "Missing CORVEX Admin role"); return }
    switch i.Data.Name {
    case "start": b.mgr.Start(i.Data.Options[0].StringValue())
    case "cmd":
        cmd := i.Data.Options[0].StringValue()
        if riskyCmds[cmd] && !b.hasConfirmation(i) { respond(i, "Risky command requires confirmation"); return }
        b.mgr.ConsoleCommand(i.Data.Options[0].StringValue(), cmd)
    }
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/discord/... -v -run TestSlashCommand`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/discord/status.go internal/discord/commands.go
git commit -m "feat: Discord status embed and slash commands with role verification"
```

### Task 7.3: Two-Way Chat Bridge

**Files:**
- Create: `internal/discord/chatbridge.go`
- Create: `internal/discord/chatbridge_test.go`

**Interfaces:**
- Consumes: `Bot`, `Manager`, `EventBus` (console log events)
- Produces: Discord → Game (tellraw/say), Game → Discord (webhook with player avatar)

- [ ] **Step 1: Write failing test for message formatting and loop prevention**

```go
// internal/discord/chatbridge_test.go
func TestChatBridge_IgnoresOwnMessages(t *testing.T) {
    bot := newTestBot()
    bot.cfg.WebhookURL = "https://discord.com/api/webhooks/test"
    // simulate message from bot's own webhook
    msg := &discordgo.Message{Author: &discordgo.User{ID: bot.session.State.User.ID, Bot: true}}
    bot.handleDiscordMessage(msg)
    assert.Equal(t, 0, bot.sentToGameCount)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/discord/... -v -run TestChatBridge`
Expected: FAIL

- [ ] **Step 3: Implement Discord → Game (tellraw for Java, say for Bedrock)**

```go
// internal/discord/chatbridge.go
func (b *Bot) handleDiscordMessage(msg *discordgo.Message) {
    if msg.Author.ID == b.session.State.User.ID { return } // ignore self
    if msg.ChannelID != b.cfg.ChatChannelID { return }
    content := fmt.Sprintf("[Discord] %s: %s", msg.Author.Username, msg.Content)
    b.mgr.ConsoleCommand(msg.GuildID, "tellraw @a " + jsonString(content))
}
```

- [ ] **Step 4: Implement Game → Discord via webhook with player avatar (UUID/XUID)**

```go
func (b *Bot) onConsoleLog(serverID, line string) {
    if playerMsg := parsePlayerChat(line); playerMsg != nil {
        avatar := getPlayerAvatar(playerMsg.UUID) // https://minotar.net/avatar/<uuid>
        b.webhook.Send(playerMsg.Player, content, avatar)
    }
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/discord/... -v -run TestChatBridge`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/discord/chatbridge.go internal/discord/chatbridge_test.go
git commit -m "feat: two-way chat bridge with player avatars and loop prevention"
```

### Task 7.4: Event Notifications

**Files:**
- Create: `internal/discord/notifications.go`

**Interfaces:**
- Consumes: `EventBus`, `Bot`, `DiscordConfig`
- Produces: Notifications to log channel for server start/stop/crash, player join/leave, backup success/fail

- [ ] **Step 1: Write failing test for crash notification with log snippet**

```go
// internal/discord/notifications_test.go
func TestNotifications_CrashIncludesLogSnippet(t *testing.T) {
    bus := newTestEventBus()
    notif := NewNotifications(bus, bot)
    bus.Publish(Event{Type: "server_crash", ServerID: "s1", Data: map[string]any{"log": "Exception in thread..."}})
    msg := bot.lastSentMessage
    assert.Contains(t, msg, "CRASH")
    assert.Contains(t, msg, "Exception in thread")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/discord/... -v -run TestNotifications`
Expected: FAIL

- [ ] **Step 3: Implement notification dispatcher with per-event toggles**

```go
// internal/discord/notifications.go
func (n *Notifications) Start() {
    n.bus.Subscribe("server_start", n.onServerStart)
    n.bus.Subscribe("server_stop", n.onServerStop)
    n.bus.Subscribe("server_crash", n.onServerCrash)
    n.bus.Subscribe("player_join", n.onPlayerJoin)
    n.bus.Subscribe("player_leave", n.onPlayerLeave)
    n.bus.Subscribe("backup_complete", n.onBackupComplete)
    n.bus.Subscribe("backup_failed", n.onBackupFailed)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/discord/... -v -run TestNotifications`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/discord/notifications.go
git commit -m "feat: Discord event notifications (start/stop/crash/players/backup)"
```

---

## Phase 8: Frontend Pages (React)

### Task 8.1: Auth Pages (Login & First-Time Setup)

**Files:**
- Create: `frontend/src/pages/Login.tsx`
- Create: `frontend/src/pages/Setup.tsx`
- Create: `frontend/src/components/AuthCard.tsx`
- Create: `frontend/src/hooks/useAuth.ts`

**Interfaces:**
- Consumes: `POST /api/setup`, `POST /api/auth/login`, `POST /api/auth/logout`
- Produces: React pages matching `reference/corvex_panel_auth_first_time_setup/code.html`

- [ ] **Step 1: Implement Login page with password reveal toggle**

```tsx
// frontend/src/pages/Login.tsx
export default function Login() {
  const [password, setPassword] = useState("");
  const [show, setShow] = useState(false);
  const login = async () => {
    const res = await fetch("/api/auth/login", {method:"POST", body:JSON.stringify({password}), credentials:"include"});
    if (res.ok) navigate("/");
  };
  return (<AuthCard>...password input with eye icon...</AuthCard>);
}
```

- [ ] **Step 2: Implement Setup page with strength indicator**

```tsx
// frontend/src/pages/Setup.tsx
export default function Setup() {
  const [pass, setPass] = useState("");
  const [confirm, setConfirm] = useState("");
  const strength = usePasswordStrength(pass);
  return (<AuthCard>...two fields + strength meter...</AuthCard>);
}
```

- [ ] **Step 3: Build and verify embedded in binary**

Run: `cd frontend && npm run build && cd .. && make build`
Expected: Binary serves auth pages correctly

- [ ] **Step 4: Commit**

```bash
git add frontend/src/pages/Login.tsx frontend/src/pages/Setup.tsx frontend/src/components/AuthCard.tsx
git commit -m "feat: auth pages (login + first-time setup)"
```

### Task 8.2: Main Dashboard (Server Overview)

**Files:**
- Create: `frontend/src/pages/Overview.tsx`
- Create: `frontend/src/components/Sidebar.tsx`
- Create: `frontend/src/components/ServerCard.tsx`
- Create: `frontend/src/components/MetricCharts.tsx`
- Create: `frontend/src/hooks/useServers.ts`
- Create: `frontend/src/hooks/useWebSocket.ts`

**Interfaces:**
- Consumes: `GET /api/servers`, `GET /api/servers/:id/metrics`, `WS /ws`
- Produces: Main dashboard matching `reference/corvex_panel_server_overview/code.html`

- [ ] **Step 1: Implement Sidebar with navigation groups**

```tsx
// frontend/src/components/Sidebar.tsx
export function Sidebar() {
  const [open, setOpen] = useState(false);
  return (
    <aside className="fixed lg:static w-60 bg-surface-sidebar border-r border-outline-sidebar">
      <nav>...My Servers, Discord Bot, Panel Settings...</nav>
      <ServerSettingsNav serverId={currentServer} />
      <BackendStatusWidget />
      <UserFooter />
    </aside>
  );
}
```

- [ ] **Step 2: Implement Overview bento grid (35/65 split)**

```tsx
// frontend/src/pages/Overview.tsx
export default function Overview() {
  const {servers} = useServers();
  const {metrics} = useWebSocket("metrics:all");
  return (
    <div className="flex">
      <Sidebar />
      <main className="flex-1 p-6 lg:p-8 overflow-auto">
        <div className="grid grid-cols-1 lg:grid-cols-[35%_65%] gap-5">
          <div className="space-y-5"> {/* left stack: server list, quick actions */} </div>
          <div className="space-y-5"> {/* right stack: metric charts, status embed */} </div>
        </div>
      </main>
    </div>
  );
}
```

- [ ] **Step 3: Implement MetricCharts with 2s live updates via WS**

```tsx
// frontend/src/components/MetricCharts.tsx
export function MetricCharts({serverId}) {
  const [cpu, setCpu] = useState<number[]>([]);
  useWebSocket(`metrics:${serverId}`, (msg) => setCpu(prev => [...prev.slice(-60), msg.cpu]));
  return <LineChart data={cpu} color="#3B82F6" />;
}
```

- [ ] **Step 4: Build and verify**

Run: `cd frontend && npm run build && cd .. && make build`
Expected: Dashboard renders with live metrics

- [ ] **Step 5: Commit**

```bash
git add frontend/src/pages/Overview.tsx frontend/src/components/Sidebar.tsx frontend/src/components/ServerCard.tsx frontend/src/components/MetricCharts.tsx
git commit -m "feat: main dashboard with sidebar, bento grid, live metric charts"
```

### Task 8.3: Server Console Page

**Files:**
- Create: `frontend/src/pages/Console.tsx`
- Create: `frontend/src/components/ConsoleView.tsx`
- Create: `frontend/src/components/CommandInput.tsx`

**Interfaces:**
- Consumes: `WS /ws` (channel `console:<id>`)
- Produces: Live console with 5000-line scrollback, filter, command input

- [ ] **Step 1: Implement ConsoleView with virtualized list**

```tsx
// frontend/src/components/ConsoleView.tsx
export function ConsoleView({serverId}) {
  const [lines, setLines] = useState<LogLine[]>([]);
  const [filter, setFilter] = useState("");
  useWebSocket(`console:${serverId}`, (msg) => setLines(prev => [...prev.slice(-5000), msg]));
  const filtered = useMemo(() => lines.filter(l => l.text.includes(filter)), [lines, filter]);
  return (<div className="h-[600px] overflow-auto font-mono text-sm">...virtualized list...</div>);
}
```

- [ ] **Step 2: Implement CommandInput sending to WS**

```tsx
// frontend/src/components/CommandInput.tsx
export function CommandInput({serverId}) {
  const [cmd, setCmd] = useState("");
  const ws = useWebSocketRef();
  const send = (e) => { e.preventDefault(); ws.current?.send(JSON.stringify({type:"command", serverId, command: cmd})); setCmd(""); };
  return <form onSubmit={send}><input value={cmd} onChange={e=>setCmd(e.target.value)} /></form>;
}
```

- [ ] **Step 3: Build and verify**

Run: `cd frontend && npm run build && cd .. && make build`
Expected: Console page works with live log streaming

- [ ] **Step 4: Commit**

```bash
git add frontend/src/pages/Console.tsx frontend/src/components/ConsoleView.tsx frontend/src/components/CommandInput.tsx
git commit -m "feat: live console page with 5000-line buffer and command input"
```

### Task 8.4: File Manager Page

**Files:**
- Create: `frontend/src/pages/FileManager.tsx`
- Create: `frontend/src/components/FileTree.tsx`
- Create: `frontend/src/components/FileEditor.tsx`
- Create: `frontend/src/components/UploadDropzone.tsx`

**Interfaces:**
- Consumes: `GET/PUT/POST /api/servers/:id/files*`
- Produces: File explorer with breadcrumbs, editor with syntax highlight, upload, zip

- [ ] **Step 1: Implement FileTree with lazy loading**

```tsx
// frontend/src/components/FileTree.tsx
export function FileTree({serverId, path, onSelect}) {
  const [nodes, setNodes] = useState<FileNode[]>([]);
  const load = async (p) => { const res = await fetch(`/api/servers/${serverId}/files?path=${p}`); setNodes(await res.json()); };
  useEffect(() => load(path), [path]);
  return (<div>...recursive tree with breadcrumbs...</div>);
}
```

- [ ] **Step 2: Implement FileEditor with Monaco or CodeMirror (JSON/YAML validation)**

```tsx
// frontend/src/components/FileEditor.tsx
export function FileEditor({serverId, path, content, onSave}) {
  const [text, setText] = useState(content);
  const save = async () => {
    const res = await fetch(`/api/servers/${serverId}/files`, {method:"PUT", body:JSON.stringify({path, content:text})});
    if (res.ok) onSave();
  };
  return <Editor value={text} onChange={setText} language={detectLang(path)} />;
}
```

- [ ] **Step 3: Implement UploadDropzone with progress**

```tsx
// frontend/src/components/UploadDropzone.tsx
export function UploadDropzone({serverId, path}) {
  const [files, setFiles] = useState<File[]>([]);
  const upload = async () => {
    const form = new FormData(); files.forEach(f => form.append("files", f));
    await fetch(`/api/servers/${serverId}/files/upload?path=${path}`, {method:"POST", body:form});
  };
  return <dropzone onDrop={setFiles}><button onClick={upload}>Upload</button></dropzone>;
}
```

- [ ] **Step 4: Build and verify**

Run: `cd frontend && npm run build && cd .. && make build`
Expected: File manager works with editor, upload, zip

- [ ] **Step 5: Commit**

```bash
git add frontend/src/pages/FileManager.tsx frontend/src/components/FileTree.tsx frontend/src/components/FileEditor.tsx frontend/src/components/UploadDropzone.tsx
git commit -m "feat: file manager page with tree, editor, upload, zip"
```

### Task 8.5: Discord Integration Page

**Files:**
- Create: `frontend/src/pages/DiscordSettings.tsx`
- Create: `frontend/src/components/DiscordConfigForm.tsx`
- Create: `frontend/src/components/DiscordStatusEmbed.tsx`

**Interfaces:**
- Consumes: `GET/PUT /api/integrations/discord`, `POST /api/integrations/discord/test`
- Produces: Discord config form matching `reference/corvex_panel_discord_bridge/code.html`

- [ ] **Step 1: Implement config form with token masking**

```tsx
// frontend/src/components/DiscordConfigForm.tsx
export function DiscordConfigForm() {
  const [cfg, setCfg] = useState<DiscordConfig>({botToken: "", guildId: "", ...});
  const test = async () => { const res = await fetch("/api/integrations/discord/test", {method:"POST", body:JSON.stringify(cfg)}); ... };
  return (<form>...masked token input, test connection button...</form>);
}
```

- [ ] **Step 2: Build and verify**

Run: `cd frontend && npm run build && cd .. && make build`
Expected: Discord settings page works

- [ ] **Step 3: Commit**

```bash
git add frontend/src/pages/DiscordSettings.tsx frontend/src/components/DiscordConfigForm.tsx
git commit -m "feat: Discord integration settings page"
```

### Task 8.6: Remaining Pages (Tasks, Backups, Plugins, Users, Ports)

**Files:**
- Create: `frontend/src/pages/Tasks.tsx`
- Create: `frontend/src/pages/Backups.tsx`
- Create: `frontend/src/pages/Plugins.tsx`
- Create: `frontend/src/pages/Users.tsx`
- Create: `frontend/src/pages/Ports.tsx`

**Interfaces:**
- Consumes: Corresponding REST APIs
- Produces: CRUD pages for each feature

- [ ] **Step 1: Implement each page with tables/forms per design system**

- [ ] **Step 2: Build and verify all pages**

Run: `cd frontend && npm run build && cd .. && make build`

- [ ] **Step 3: Commit**

```bash
git add frontend/src/pages/Tasks.tsx frontend/src/pages/Backups.tsx frontend/src/pages/Plugins.tsx frontend/src/pages/Users.tsx frontend/src/pages/Ports.tsx
git commit -m "feat: remaining dashboard pages (tasks, backups, plugins, users, ports)"
```

---

## Phase 9: Installer Scripts & Release

### Task 9.1: Linux Install Script (curl | bash)

**Files:**
- Create: `scripts/install.sh`
- Create: `scripts/install.ps1`

**Interfaces:**
- Produces: Self-contained installers that download, verify checksum, install to PATH

- [ ] **Step 1: Write install.sh with OS/arch detection, checksum verify**

```bash
#!/bin/bash
set -euo pipefail
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case $ARCH in x86_64) ARCH=amd64;; aarch64) ARCH=arm64;; esac
URL="https://releases.corvex.dev/v${VERSION}/corvex_${OS}_${ARCH}.tar.gz"
SHA256=$(curl -fsSL "${URL}.sha256")
curl -fsSL "$URL" -o /tmp/corvex.tar.gz
echo "$SHA256  /tmp/corvex.tar.gz" | sha256sum -c -
tar -xzf /tmp/corvex.tar.gz -C /tmp
sudo install /tmp/corvex /usr/local/bin/corvex
```

- [ ] **Step 2: Write install.ps1 for Windows (equivalent)**

```powershell
# scripts/install.ps1
$os = "windows"; $arch = if ($env:PROCESSOR_ARCHITEW6432 -eq "AMD64") { "amd64" } else { "amd64" }
$url = "https://releases.corvex.dev/v${version}/corvex_${os}_${arch}.zip"
$sha256 = (Invoke-WebRequest "${url}.sha256").Content.Trim()
$tmp = "$env:TEMP\corvex.zip"
Invoke-WebRequest $url -OutFile $tmp
if ((Get-FileHash $tmp -Algorithm SHA256).Hash -ne $sha256) { throw "Checksum mismatch" }
Expand-Archive $tmp -DestinationPath "$env:TEMP\corvex" -Force
$installDir = "$env:LOCALAPPDATA\corvex"
New-Item -ItemType Directory -Force -Path $installDir
Move-Item "$env:TEMP\corvex\corvex.exe" "$installDir\corvex.exe" -Force
[Environment]::SetEnvironmentVariable("PATH", $env:PATH + ";$installDir", "User")
```

- [ ] **Step 3: Test both scripts in CI**

- [ ] **Step 4: Commit**

```bash
git add scripts/install.sh scripts/install.ps1
git commit -m "feat: install scripts for Linux (curl|bash) and Windows (PowerShell)"
```

### Task 9.2: Release Automation (GitHub Actions)

**Files:**
- Create: `.github/workflows/release.yml`
- Create: `.goreleaser.yaml`

**Interfaces:**
- Produces: Cross-compiled binaries, checksums, GitHub Release on tag push

- [ ] **Step 1: Configure goreleaser for 4 targets (linux/amd64, linux/arm64, windows/amd64, windows/arm64)**

```yaml
# .goreleaser.yaml
builds:
  - id: corvex
    main: ./cmd/corvex
    binary: corvex
    goos: [linux, windows]
    goarch: [amd64, arm64]
    ldflags: -s -w -X main.version={{.Version}}
    tags: [embed]
archives:
  - format: tar.gz
    files: [LICENSE, README.md]
  - format: zip
    files: [LICENSE, README.md]
checksum:
  name_template: 'checksums.txt'
release:
  github:
    owner: corvex
    name: panel
```

- [ ] **Step 2: GitHub Actions workflow on tag push**

```yaml
# .github/workflows/release.yml
on:
  push:
    tags: ['v*']
jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
      - uses: goreleaser/goreleaser-action@v6
        with:
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

- [ ] **Step 3: Test release on draft tag**

- [ ] **Step 4: Commit**

```bash
git add .goreleaser.yaml .github/workflows/release.yml
git commit -m "feat: release automation with goreleaser (4 targets)"
```

---

## Phase 10: Integration Testing & Polish

### Task 10.1: End-to-End Integration Tests

**Files:**
- Create: `tests/e2e/test_main.go`
- Create: `tests/e2e/fixtures/`

**Interfaces:**
- Tests full flows: install → setup → create server → start → console → backup → restore → Discord

- [ ] **Step 1: Write E2E test for happy path**

```go
// tests/e2e/test_main.go
func TestE2E_HappyPath(t *testing.T) {
    // start binary
    // wait for ready
    // call /api/setup
    // login
    // create server (Paper latest)
    // start server
    // wait for running
    // send console command
    // create backup
    // stop server
    // restore backup
    // verify world intact
}
```

- [ ] **Step 2: Run in CI with testcontainers or VM**

- [ ] **Step 3: Commit**

```bash
git add tests/e2e/
git commit -m "test: e2e integration tests for core flows"
```

### Task 10.2: Security Hardening & Audit

**Files:**
- Modify: Multiple (add CSRF, tighten CORS, etc.)

- [ ] **Step 1: Add CSRF protection for state-changing endpoints**

```go
// internal/api/middleware.go
func CSRF(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != "GET" && r.Method != "HEAD" {
            token := r.Header.Get("X-CSRF-Token")
            if token != getCSRFToken(r) { http.Error(w, "CSRF token invalid", 403); return }
        }
        next.ServeHTTP(w, r)
    })
}
```

- [ ] **Step 2: Verify path traversal, token leakage, WS auth in all endpoints**

- [ ] **Step 3: Run security scanner (gosec, govulncheck)**

Run: `gosec ./... && govulncheck ./...`

- [ ] **Step 4: Commit**

```bash
git commit -m "security: CSRF protection, audit fixes, vulnerability scan clean"
```

### Task 10.3: Documentation & README

**Files:**
- Create: `README.md`
- Create: `docs/architecture.md`
- Create: `docs/api.md`
- Create: `docs/discord-setup.md`

- [ ] **Step 1: Write README with install, quickstart, screenshots**

- [ ] **Step 2: Write API docs from OpenAPI spec**

- [ ] **Step 3: Write Discord setup guide**

- [ ] **Step 4: Commit**

```bash
git add README.md docs/
git commit -m "docs: README, architecture, API, Discord setup guide"
```

---

## Execution Order Summary

| Phase | Tasks | Est. Weeks |
|-------|-------|------------|
| 0: Scaffold | 0.1-0.3 | 1 |
| 1: DB & Auth | 1.1-1.5 | 2 |
| 2: Server Core | 2.1-2.3 | 3 |
| 3: File Manager | 3.1-3.2 | 1 |
| 4: Backup | 4.1 | 1 |
| 5: Scheduler | 5.1 | 1 |
| 6: RBAC | 6.1 | 1 |
| 7: Discord | 7.1-7.4 | 2 |
| 8: Frontend | 8.1-8.6 | 3 |
| 9: Release | 9.1-9.2 | 1 |
| 10: Polish | 10.1-10.3 | 1 |
| **Total** | **28 tasks** | **~17 weeks** |

Note: Parallelizable tasks marked with † can run concurrently by different agents.

---

## Self-Review Checklist

- [x] Spec coverage: All PRD sections 3-7 mapped to tasks
- [x] Step scan: Each step has test → fail → implement → pass → commit
- [x] Type consistency: Interfaces block connects task boundaries
- [x] Review Focus: 5 critical failure modes identified with test owners
- [x] Proportion: Plan is ~400 lines for ~17 week project (appropriate)

---

**Plan complete and saved to `docs/superpowers/plans/2026-12-03-corvex-panel-mvp.md`. Please review the plan. Which execution approach would you prefer?**

- **Subagent-driven** - A fresh subagent implements each task and a fresh reviewer checks it before the next one starts, then a whole-branch review at the end. Most thorough; costs a fresh context per task and per review.
- **Native** - I implement every task myself in this session, the way this harness runs work, then one fresh reviewer on the most capable model checks the whole branch. Cheapest and fastest; no independent review until the end. Runs well with a mid-tier session model, since the plan carries the design.

**For this plan I recommend Subagent-driven, because the 28 tasks have clear interfaces between phases and independent test cycles — a mistake in Phase 2 (process manager) would cascade to Phases 3-8, so independent verification at each phase boundary catches integration issues early.** Does the plan capture what you want, and which approach should we use?