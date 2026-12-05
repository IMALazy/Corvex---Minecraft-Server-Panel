import type { ServerStatus } from '@/types'

const statusMap: Record<ServerStatus, { label: string; className: string }> = {
  running: { label: 'Online', className: 'badge-dot badge-success' },
  starting: { label: 'Starting', className: 'badge-dot badge-warning' },
  stopping: { label: 'Stopping', className: 'badge-dot badge-warning' },
  crashed: { label: 'Crashed', className: 'badge-dot badge-error' },
  offline: { label: 'Offline', className: 'badge-dot badge-primary' },
}

export function StatusBadge({ status }: { status: ServerStatus }) {
  const item = statusMap[status]
  return <span className={item.className}>{item.label}</span>
}
