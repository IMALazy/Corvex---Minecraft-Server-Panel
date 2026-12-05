interface MetricBarProps {
  label: string
  value: number
  detail: string
  color?: 'blue' | 'green' | 'amber'
}

export function MetricBar({ label, value, detail, color = 'blue' }: MetricBarProps) {
  const colorClass = color === 'green' ? 'bg-success' : color === 'amber' ? 'bg-warning' : 'bg-primary'
  return (
    <div>
      <div className="mb-1 flex items-center justify-between text-body-sm">
        <span className="text-muted">{label}</span>
        <span className="font-mono text-mono-sm text-on-surface-card tabular-nums">{detail}</span>
      </div>
      <div className="h-1.5 overflow-hidden rounded-full bg-surface-console">
        <div className={`h-full rounded-full ${colorClass} transition-[width] duration-state-change`} style={{ width: `${Math.min(100, Math.max(0, value))}%` }} />
      </div>
    </div>
  )
}
