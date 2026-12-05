export type ServerStatus = 'offline' | 'starting' | 'running' | 'stopping' | 'crashed'
export type ServerEdition = 'java' | 'bedrock'
export type ServerCore = 'vanilla' | 'paper' | 'purpur' | 'spigot' | 'forge' | 'fabric'

export interface Server {
  id: string
  name: string
  edition: ServerEdition
  core_type: ServerCore
  version: string
  directory_path: string
  port: number
  memory_min_mb: number
  memory_max_mb: number
  auto_start: boolean
  status: ServerStatus
  pid?: number
  started_at?: string
  last_heartbeat_at?: string
  players: number
  max_players: number
  tps?: number
  cpu_percent?: number
  ram_mb?: number
}

export interface MetricSample {
  sampled_at: string
  cpu_percent: number
  ram_mb: number
  disk_io_bytes: number
  net_rx_bytes: number
  net_tx_bytes: number
  tps?: number
  player_count: number
}

export interface ConsoleLog {
  id: number
  server_id: string
  level: 'info' | 'warn' | 'error' | 'debug'
  message: string
  created_at: string
}

export interface User {
  id: string
  username: string
  role: 'owner' | 'admin' | 'moderator' | 'custom'
  is_active: boolean
  created_at: string
}

export interface DiscordConfig {
  guild_id: string
  chat_channel_id: string
  status_channel_id: string
  log_channel_id: string
  admin_role_id: string
  has_bot_token: boolean
  has_webhook_url: boolean
  updated_at?: string
}

export interface ScheduledTask {
  id: string
  server_id: string
  name: string
  task_type: 'restart' | 'backup' | 'console_command'
  cron_expression?: string
  interval_seconds?: number
  payload_json?: string
  is_enabled: boolean
  next_run_at?: string
}

export interface Backup {
  id: string
  server_id: string
  file_path: string
  size_bytes: number
  status: 'pending' | 'completed' | 'failed'
  created_at: string
  triggered_by: 'manual' | 'scheduled' | 'pre-restore' | 'pre-update'
}

export interface ApiError {
  error: {
    code: string
    message: string
  }
}

export interface ApiResponse<T> {
  data: T
  message?: string
}
