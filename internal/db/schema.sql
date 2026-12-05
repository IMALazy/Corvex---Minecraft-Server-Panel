-- CORVEX Panel Database Schema
-- 15 tables as per PRD section 7.1

-- Admin credentials (single admin for first-time setup)
CREATE TABLE IF NOT EXISTS admin_credentials (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    username TEXT NOT NULL DEFAULT 'admin',
    password_hash TEXT NOT NULL,
    password_set_at DATETIME,
    password_reset_count INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Users (RBAC)
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY, -- UUID
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('owner', 'admin', 'moderator', 'custom')),
    is_active INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- User permissions (granular, per-server or global)
CREATE TABLE IF NOT EXISTS user_permissions (
    id TEXT PRIMARY KEY, -- UUID
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    server_id TEXT REFERENCES servers(id) ON DELETE CASCADE, -- NULL = global
    permission_key TEXT NOT NULL,
    granted INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, server_id, permission_key)
);

-- Sessions (JWT token hashes for revocation)
CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY, -- UUID
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL,
    expires_at DATETIME NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    revoked_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Servers (Minecraft instances)
CREATE TABLE IF NOT EXISTS servers (
    id TEXT PRIMARY KEY, -- UUID
    name TEXT NOT NULL,
    edition TEXT NOT NULL CHECK (edition IN ('java', 'bedrock')),
    core_type TEXT NOT NULL, -- vanilla, paper, purpur, spigot, forge, fabric
    version TEXT,
    directory_path TEXT NOT NULL,
    port INTEGER NOT NULL UNIQUE,
    memory_min_mb INTEGER NOT NULL DEFAULT 1024,
    memory_max_mb INTEGER NOT NULL DEFAULT 2048,
    auto_start INTEGER NOT NULL DEFAULT 0,
    java_args TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Server states (runtime status)
CREATE TABLE IF NOT EXISTS server_states (
    server_id TEXT PRIMARY KEY REFERENCES servers(id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('offline', 'starting', 'running', 'stopping', 'crashed')),
    pid INTEGER,
    started_at DATETIME,
    last_heartbeat_at DATETIME,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Metrics samples (24h retention)
CREATE TABLE IF NOT EXISTS metrics_samples (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    cpu_percent REAL,
    ram_mb INTEGER,
    disk_io_bytes INTEGER,
    net_rx_bytes INTEGER,
    net_tx_bytes INTEGER,
    tps REAL,
    player_count INTEGER,
    sampled_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_metrics_server_time ON metrics_samples(server_id, sampled_at DESC);

-- Console logs (configurable retention)
CREATE TABLE IF NOT EXISTS console_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    level TEXT NOT NULL, -- info, warn, error, debug
    message TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_console_server_time ON console_logs(server_id, created_at DESC);

-- Scheduled tasks
CREATE TABLE IF NOT EXISTS scheduled_tasks (
    id TEXT PRIMARY KEY, -- UUID
    server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    task_type TEXT NOT NULL CHECK (task_type IN ('restart', 'backup', 'console_command')),
    cron_expression TEXT, -- 5-field cron
    interval_seconds INTEGER, -- alternative to cron
    payload_json TEXT, -- JSON: {"command": "say hello", "warn_minutes": [5,1]}
    is_enabled INTEGER NOT NULL DEFAULT 1,
    next_run_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Task runs history
CREATE TABLE IF NOT EXISTS task_runs (
    id TEXT PRIMARY KEY, -- UUID
    task_id TEXT NOT NULL REFERENCES scheduled_tasks(id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('success', 'failed', 'skipped')),
    started_at DATETIME NOT NULL,
    finished_at DATETIME,
    error_message TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_task_runs_task_time ON task_runs(task_id, started_at DESC);

-- Backups
CREATE TABLE IF NOT EXISTS backups (
    id TEXT PRIMARY KEY, -- UUID
    server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    file_path TEXT NOT NULL,
    size_bytes INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'completed', 'failed')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    triggered_by TEXT NOT NULL CHECK (triggered_by IN ('manual', 'scheduled', 'pre-restore', 'pre-update'))
);

CREATE INDEX IF NOT EXISTS idx_backups_server_time ON backups(server_id, created_at DESC);

-- Backup policies
CREATE TABLE IF NOT EXISTS backup_policies (
    server_id TEXT PRIMARY KEY REFERENCES servers(id) ON DELETE CASCADE,
    retention_count INTEGER NOT NULL DEFAULT 10,
    schedule_id TEXT REFERENCES scheduled_tasks(id) ON DELETE SET NULL
);

-- Discord configuration
CREATE TABLE IF NOT EXISTS discord_config (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    bot_token_encrypted TEXT,
    guild_id TEXT,
    chat_channel_id TEXT,
    status_channel_id TEXT,
    log_channel_id TEXT,
    webhook_url_encrypted TEXT,
    admin_role_id TEXT,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Discord events log
CREATE TABLE IF NOT EXISTS discord_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_type TEXT NOT NULL,
    payload_json TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_discord_events_type_time ON discord_events(event_type, created_at DESC);

-- Audit logs
CREATE TABLE IF NOT EXISTS audit_logs (
    id TEXT PRIMARY KEY, -- UUID
    actor_type TEXT NOT NULL CHECK (actor_type IN ('user', 'discord', 'system')),
    actor_id TEXT NOT NULL,
    action TEXT NOT NULL,
    target TEXT,
    metadata_json TEXT,
    ip_address TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_audit_actor_time ON audit_logs(actor_type, actor_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_action_time ON audit_logs(action, created_at DESC);

-- Triggers for updated_at
CREATE TRIGGER IF NOT EXISTS update_admin_credentials_ts
AFTER UPDATE ON admin_credentials
BEGIN
    UPDATE admin_credentials SET updated_at = CURRENT_TIMESTAMP WHERE id = 1;
END;

CREATE TRIGGER IF NOT EXISTS update_users_ts
AFTER UPDATE ON users
BEGIN
    UPDATE users SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS update_servers_ts
AFTER UPDATE ON servers
BEGIN
    UPDATE servers SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS update_scheduled_tasks_ts
AFTER UPDATE ON scheduled_tasks
BEGIN
    UPDATE scheduled_tasks SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS update_discord_config_ts
AFTER UPDATE ON discord_config
BEGIN
    UPDATE discord_config SET updated_at = CURRENT_TIMESTAMP WHERE id = 1;
END;

-- Auto-cleanup: delete metrics older than 24h (run via scheduled task)
-- DELETE FROM metrics_samples WHERE sampled_at < datetime('now', '-24 hours');
-- DELETE FROM console_logs WHERE created_at < datetime('now', '-7 days'); -- configurable