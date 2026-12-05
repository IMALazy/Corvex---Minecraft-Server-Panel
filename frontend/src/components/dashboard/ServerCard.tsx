import { Activity, ExternalLink, MoreHorizontal, Play, RotateCcw, Square } from 'lucide-react'
import type { Server } from '@/types'
import { StatusBadge } from '@/components/ui/StatusBadge'

interface ServerCardProps {
  server: Server
  selected: boolean
  onSelect: () => void
  onAction: (action: 'start' | 'stop' | 'restart') => void
}

export function ServerCard({ server, selected, onSelect, onAction }: ServerCardProps) {
  const isRunning = server.status === 'running'
  return (
    <article className={`card-interactive p-4 ${selected ? 'border-primary bg-surface-elevated' : ''}`}>
      <button className="w-full text-left" onClick={onSelect} aria-pressed={selected}>
        <div className="flex items-start justify-between gap-3">
          <div className="flex min-w-0 items-center gap-3">
            <span className={`flex h-9 w-9 shrink-0 items-center justify-center rounded bg-primary-container text-on-primary-container ${isRunning ? 'animate-pulse-soft' : ''}`}><Activity className="h-4 w-4" aria-hidden="true" /></span>
            <div className="min-w-0"><h3 className="truncate font-headline text-title-md text-on-surface">{server.name}</h3><p className="mt-0.5 font-mono text-mono-sm text-muted">{server.core_type} · {server.version}</p></div>
          </div>
          <MoreHorizontal className="h-4 w-4 shrink-0 text-muted" aria-hidden="true" />
        </div>
        <div className="mt-4 flex items-center justify-between"><StatusBadge status={server.status} /><span className="font-mono text-mono-sm text-muted">:{server.port}</span></div>
      </button>
      <div className="mt-4 grid grid-cols-2 gap-2 border-t border-outline pt-3 text-body-sm">
        <div><span className="block text-muted">Players</span><span className="font-mono text-mono-sm text-on-surface-card">{server.players}/{server.max_players}</span></div>
        <div><span className="block text-muted">TPS</span><span className="font-mono text-mono-sm text-on-surface-card">{server.tps?.toFixed(1) ?? 'N/A'}</span></div>
      </div>
      <div className="mt-3 flex gap-2">
        {!isRunning ? <button className="btn-primary flex-1 py-2" onClick={() => onAction('start')}><Play className="h-3.5 w-3.5" aria-hidden="true" />Start</button> : <button className="btn-secondary flex-1 py-2" onClick={() => onAction('stop')}><Square className="h-3.5 w-3.5" aria-hidden="true" />Stop</button>}
        <button className="btn-icon bg-surface-elevated" onClick={() => onAction('restart')} aria-label={`Restart ${server.name}`}><RotateCcw className="h-3.5 w-3.5" aria-hidden="true" /></button>
        <button className="btn-icon bg-surface-elevated" onClick={onSelect} aria-label={`Buka ${server.name}`}><ExternalLink className="h-3.5 w-3.5" aria-hidden="true" /></button>
      </div>
    </article>
  )
}
