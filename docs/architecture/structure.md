# CORVEX Panel — Project Structure

```
corvex/
├── .github/
│   └── workflows/
│       └── release.yml              # GitHub Actions release pipeline
├── cmd/
│   └── corvex/
│       └── main.go                  # Entry point, CLI commands, server startup
├── frontend/                        # React + Vite + Tailwind frontend
│   ├── public/
│   ├── src/
│   │   ├── components/              # Reusable UI components
│   │   │   ├── AuthCard.tsx
│   │   │   ├── Badge.tsx
│   │   │   ├── Button.tsx
│   │   │   ├── Card.tsx
│   │   │   ├── CommandInput.tsx
│   │   │   ├── ConsoleView.tsx
│   │   │   ├── DiscordConfigForm.tsx
│   │   │   ├── DiscordStatusEmbed.tsx
│   │   │   ├── FileEditor.tsx
│   │   │   ├── FileTree.tsx
│   │   │   ├── MetricCharts.tsx
│   │   │   ├── ServerCard.tsx
│   │   │   ├── Sidebar.tsx
│   │   │   ├── Table.tsx
│   │   │   ├── Tabs.tsx
│   │   │   └── UploadDropzone.tsx
│   │   ├── hooks/
│   │   │   ├── useAuth.ts
│   │   │   ├── useServers.ts
│   │   │   └── useWebSocket.ts
│   │   ├── lib/
│   │   │   └── utils.ts             # clsx + tailwind-merge
│   │   ├── pages/
│   │   │   ├── Backups.tsx
│   │   │   ├── Console.tsx
│   │   │   ├── DiscordSettings.tsx
│   │   │   ├── FileManager.tsx
│   │   │   ├── Login.tsx
│   │   │   ├── Overview.tsx
│   │   │   ├── Plugins.tsx
│   │   │   ├── Ports.tsx
│   │   │   ├── Setup.tsx
│   │   │   ├── Tasks.tsx
│   │   │   └── Users.tsx
│   │   ├── App.tsx                  # Router + layout
│   │   ├── main.tsx                 # React entry
│   │   └── index.css                # Tailwind + design tokens
│   ├── index.html
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   └── tailwind.config.js
├── internal/
│   ├── api/                         # HTTP handlers
│   │   ├── auth.go                  # POST /api/auth/login, /logout, /me
│   │   ├── backups.go               # POST /api/servers/:id/backups*
│   │   ├── discord.go               # GET/PUT /api/integrations/discord, /test
│   │   ├── files.go                 # GET/PUT/POST /api/servers/:id/files*
│   │   ├── metrics.go               # GET /api/servers/:id/metrics
│   │   ├── servers.go               # GET/POST /api/servers, /:id/start|stop|restart|kill
│   │   ├── setup.go                 # POST /api/setup (first admin)
│   │   ├── tasks.go                 # GET/POST/PUT/DELETE /api/servers/:id/tasks
│   │   ├── users.go                 # GET/POST/PUT/DELETE /api/users (Owner only)
│   │   ├── ws.go                    # GET /ws (WebSocket upgrade)
│   │   └── middleware.go            # Auth, CSRF, RBAC, RateLimit
│   ├── auth/                        # Authentication & authorization
│   │   ├── password.go              # argon2id hash/verify
│   │   ├── session.go               # JWT create/validate/revoke
│   │   ├── middleware.go            # Auth middleware (cookie → context)
│   │   └── rbac.go                  # Permission checks (Owner/Admin/Mod)
│   ├── cli/                         # Interactive backend console commands
│   │   ├── resetpassword.go         # /resetpassword (2-condition logic)
│   │   ├── users.go                 # /users list/create
│   │   └── help.go                  # /help, /exit
│   ├── config/                      # Configuration loading
│   │   ├── config.go                # Config struct + Load/DefaultConfig
│   │   └── config.yaml.example
│   ├── db/                          # Database layer
│   │   ├── db.go                    # Open, connection pool
│   │   ├── migrations.go            # Schema migrations (15 tables)
│   │   └── schema.sql               # Raw SQL schema
│   ├── discord/                     # Discord bot (runs as goroutine)
│   │   ├── bot.go                   # Bot core, connection, intents
│   │   ├── commands.go              # Slash command handlers
│   │   ├── chatbridge.go            # Two-way chat bridge
│   │   ├── notifications.go         # Event notifications
│   │   ├── status.go                # Live status embed (60s edit)
│   │   └── encryption.go            # Token encrypt/decrypt (NaCl secretbox)
│   ├── scheduler/                   # Cron task scheduler
│   │   ├── scheduler.go             # robfig/cron wrapper + execution
│   │   └── tasks.go                 # Task types: restart, backup, console-cmd
│   ├── server/                      # Minecraft server management
│   │   ├── manager.go               # Server CRUD, lifecycle, port tracking
│   │   ├── console.go               # Ring buffer (5000 lines) + WS broadcast
│   │   ├── metrics.go               # Collector (2s interval, gopsutil)
│   │   ├── backup.go                # Backup/restore with save-off/on
│   │   ├── files.go                 # FileSystem with path traversal protection
│   │   ├── editor.go                # Config validation (JSON/YAML/properties)
│   │   ├── embed.go                 # //go:embed frontend/dist
│   │   └── process.go               # Process wrapper (cross-platform)
│   └── eventbus/                    # Internal event bus
│       └── bus.go                   # Pub/sub for server events
├── scripts/
│   ├── install.sh                   # Linux installer (curl | bash)
│   └── install.ps1                  # Windows installer (PowerShell)
├── tests/
│   └── e2e/
│       ├── test_main.go             # End-to-end integration tests
│       └── fixtures/
├── docs/
│   ├── architecture/
│   │   ├── flowchart.mmd            # Mermaid system flowchart
│   │   └── structure.md             # This file
│   ├── superpowers/
│   │   └── plans/
│   │       └── 2026-12-03-corvex-panel-mvp.md
│   ├── api.md                       # OpenAPI spec (generated)
│   ├── architecture.md              # Architecture decision records
│   └── discord-setup.md             # Discord integration guide
├── .gitignore
├── .golangci.yml                    # Linter config
├── .goreleaser.yaml                 # Release config (4 targets)
├── go.mod
├── go.sum
├── Makefile                         # Build, test, frontend-build, release
├── README.md
└── LICENSE
```

## Key Design Decisions

| Area | Decision | Rationale |
|------|----------|-----------|
| **Monorepo** | Single repo with `frontend/` + `internal/` | Single binary output, easier embedding |
| **Package layout** | `internal/` for private Go packages | Prevents external imports, clear boundaries |
| **Frontend build** | `npm run build` → `frontend/dist/` → `//go:embed` | Zero-config embedding, no separate deploy |
| **Database** | SQLite with migrations in `internal/db/` | Embedded, zero-config, portable |
| **Discord bot** | Runs as goroutine in same process | Shared memory, event bus, no IPC complexity |
| **Process mgmt** | Custom wrapper in `internal/server/process.go` | Cross-platform (Windows/Linux), graceful shutdown |
| **WebSocket** | Single `/ws` endpoint with channel subscriptions | Scales to 50+ connections, low overhead |
| **Config** | YAML file + env var overrides | Flexible for containers and bare metal |
| **Secrets** | Discord token encrypted with NaCl secretbox | Key derived from local file (mode 0600) |

## Build Commands

```bash
# Development
make dev              # Runs frontend dev server + Go with air (hot reload)
make frontend-dev     # Frontend only (Vite HMR)

# Production build
make build            # Builds frontend → embeds → compiles binary
make release          # Goreleaser: cross-compile 4 targets + checksums

# Testing
make test             # All Go tests
make test-e2e         # E2E tests (requires running binary)
make lint             # golangci-lint + frontend typecheck
```