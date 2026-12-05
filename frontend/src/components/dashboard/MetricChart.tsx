import { Area, AreaChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import type { MetricSample } from '@/types'

interface MetricChartProps {
  data: MetricSample[]
  dataKey: 'cpu_percent' | 'ram_mb'
  color: string
  label: string
  unit: string
}

export function MetricChart({ data, dataKey, color, label, unit }: MetricChartProps) {
  return (
    <div className="card p-4">
      <div className="mb-2 flex items-center justify-between"><span className="font-label text-label-lg text-on-surface-card">{label}</span><span className="font-mono text-mono-sm text-muted">live</span></div>
      <div className="chart-container">
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={data} margin={{ top: 10, right: 4, bottom: 0, left: -24 }}>
            <defs><linearGradient id={`fill-${dataKey}`} x1="0" y1="0" x2="0" y2="1"><stop offset="5%" stopColor={color} stopOpacity={0.3} /><stop offset="95%" stopColor={color} stopOpacity={0} /></linearGradient></defs>
            <XAxis dataKey="sampled_at" hide /><YAxis hide domain={['auto', 'auto']} /><Tooltip contentStyle={{ background: '#252B3B', border: '1px solid #2A3042', borderRadius: 8, fontFamily: 'Fira Code', fontSize: 12 }} formatter={(value: number) => [`${value.toFixed(1)} ${unit}`, label]} labelFormatter={() => ''} />
            <Area type="monotone" dataKey={dataKey} stroke={color} strokeWidth={2} fill={`url(#fill-${dataKey})`} isAnimationActive={false} />
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </div>
  )
}
