import { useMemo, useState } from 'react'
import { ArrowUpRight, Cpu, HardDrive, Plus, Radio, Users, Zap } from 'lucide-react'
import { MetricBar } from '@/components/ui/MetricBar'
import { SectionHeader } from '@/components/ui/SectionHeader'
import { ServerCard } from '@/components/dashboard/ServerCard'
import { MetricChart } from '@/components/dashboard/MetricChart'
import type { MetricSample, Server } from '@/types'

const demoServers: Server[] = [
  { id: 'survival', name: 'Survival SMP', edition: 'java', core_type: 'paper', version: '1.21.1', directory_path: './servers/survival', port: 25565, memory_min_mb: 2048, memory_max_mb: 4096, auto_start: true, status: 'running', players: 8, max_players: 20, tps: 19.8, cpu_percent: 34, ram_mb: 2840 },
  { id: 'creative', name: 'Creative Lab', edition: 'java', core_type: 'purpur', version: '1.21.1', directory_path: './servers/creative', port: 25566, memory_min_mb: 1024, memory_max_mb: 2048, auto_start: false, status: 'offline', players: 0, max_players: 10, tps: undefined, cpu_percent: 0, ram_mb: 0 },
]

const demoMetrics: MetricSample[] = Array.from({ length: 20 }, (_, index) => ({ sampled_at: `${index}`, cpu_percent: 25 + Math.sin(index / 2) * 8 + index / 5, ram_mb: 2600 + Math.cos(index / 3) * 160 + index * 7, disk_io_bytes: 0, net_rx_bytes: 0, net_tx_bytes: 0, player_count: 8 }))

export default function Overview() {
  const [servers, setServers] = useState(demoServers)
  const [selectedId, setSelectedId] = useState('survival')
  const selected = useMemo(() => servers.find((server) => server.id === selectedId) ?? servers[0], [selectedId, servers])
  const runningCount = servers.filter((server) => server.status === 'running').length

  const handleAction = (id: string, action: 'start' | 'stop' | 'restart') => {
    setServers((current) => current.map((server) => server.id === id ? { ...server, status: action === 'start' ? 'running' : action === 'stop' ? 'offline' : 'running', players: action === 'stop' ? 0 : server.players } : server))
  }

  return (
    <div className="animate-fade-in">
      <div className="mb-6 flex flex-wrap items-end justify-between gap-4"><div><p className="mb-2 font-mono text-mono-sm text-primary">HOST / OVERVIEW</p><h2 className="font-headline text-display-lg-mobile text-on-surface sm:text-display-lg">Your servers, at a glance.</h2></div><button className="btn-primary"><Plus className="h-4 w-4" aria-hidden="true" />Add server</button></div>

      <div className="mb-5 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Summary icon={<ServerMetricIcon />} label="Instances" value={`${servers.length}`} detail={`${runningCount} online`} />
        <Summary icon={<Users className="h-4 w-4" aria-hidden="true" />} label="Players online" value="8" detail="across all servers" accent="green" />
        <Summary icon={<Cpu className="h-4 w-4" aria-hidden="true" />} label="CPU load" value="34%" detail="host average" />
        <Summary icon={<HardDrive className="h-4 w-4" aria-hidden="true" />} label="Storage" value="128 GB" detail="42% used" accent="amber" />
      </div>

      <div className="bento-grid">
        <div className="space-y-5">
          <section><SectionHeader title="Instances" description="Select a server to inspect its live state." action={<button className="btn-icon" aria-label="Tambah instance"><Plus className="h-4 w-4" aria-hidden="true" /></button>} /><div className="space-y-3">{servers.map((server) => <ServerCard key={server.id} server={server} selected={server.id === selectedId} onSelect={() => setSelectedId(server.id)} onAction={(action) => handleAction(server.id, action)} />)}</div></section>
          <section className="card p-4"><SectionHeader title="Host resources" description="Current machine capacity." /><div className="space-y-4"><MetricBar label="CPU" value={34} detail="34%" /><MetricBar label="Memory" value={58} detail="4.7 / 8 GB" color="green" /><MetricBar label="Disk" value={42} detail="128 / 304 GB" color="amber" /></div></section>
        </div>
        <div className="space-y-5">
          <section className="card-elevated overflow-hidden"><div className="flex items-start justify-between border-b border-outline p-5"><div><div className="mb-2 flex items-center gap-2"><span className="h-2 w-2 rounded-full bg-success" /><span className="font-mono text-mono-sm text-success">RUNNING</span></div><h2 className="font-headline text-headline-lg text-on-surface">{selected?.name ?? 'No server selected'}</h2><p className="mt-1 font-mono text-mono-sm text-muted">{selected?.edition} / {selected?.core_type} / {selected?.version}</p></div><button className="btn-ghost btn-icon" aria-label="Lihat detail server"><ArrowUpRight className="h-4 w-4" aria-hidden="true" /></button></div><div className="grid grid-cols-3 divide-x divide-outline p-5"><Stat label="Address" value={`:${selected?.port ?? '—'}`} mono /><Stat label="Players" value={`${selected?.players ?? 0}/${selected?.max_players ?? 0}`} /><Stat label="TPS" value={selected?.tps?.toFixed(1) ?? 'N/A'} /></div></section>
          <div className="grid gap-5 md:grid-cols-2"><MetricChart data={demoMetrics} dataKey="cpu_percent" color="#3B82F6" label="CPU usage" unit="%" /><MetricChart data={demoMetrics} dataKey="ram_mb" color="#22C55E" label="Memory" unit="MB" /></div>
          <section className="card"><div className="flex items-center justify-between border-b border-outline p-4"><div className="flex items-center gap-2"><Radio className="h-4 w-4 text-primary" aria-hidden="true" /><h2 className="font-headline text-headline-md text-on-surface">Recent console</h2></div><a href="/console" className="font-label text-label-lg text-primary hover:text-on-primary-container">Open console</a></div><div className="console-viewport max-h-56 rounded-none"><ConsoleLine time="14:31:04" text={'[Server thread/INFO]: Done (2.184s)! For help, type "help"'} /><ConsoleLine time="14:31:08" text="[Async Chat Thread - #8/INFO]: &lt;Alex&gt; Welcome back everyone" /><ConsoleLine time="14:31:12" text="[Server thread/INFO]: There are 8 players online" /><ConsoleLine time="14:31:19" text="[Server thread/INFO]: Saving the game (this may take a moment!)" /></div></section>
        </div>
      </div>
    </div>
  )
}

function Summary({ icon, label, value, detail, accent = 'blue' }: { icon: React.ReactNode; label: string; value: string; detail: string; accent?: 'blue' | 'green' | 'amber' }) { return <div className="card p-4"><div className={`mb-3 flex h-7 w-7 items-center justify-center rounded ${accent === 'green' ? 'bg-success-container text-success' : accent === 'amber' ? 'bg-warning/10 text-warning' : 'bg-primary-container text-primary'}`}>{icon}</div><p className="text-body-sm text-muted">{label}</p><p className="mt-1 font-headline text-headline-md text-on-surface tabular-nums">{value}</p><p className="mt-1 text-body-sm text-muted">{detail}</p></div> }
function Stat({ label, value, mono = false }: { label: string; value: string; mono?: boolean }) { return <div className="min-w-0 px-3 first:pl-0 last:pr-0"><span className="block text-body-sm text-muted">{label}</span><span className={`mt-1 block truncate text-title-md text-on-surface-card ${mono ? 'font-mono text-mono-sm' : ''}`}>{value}</span></div> }
function ConsoleLine({ time, text }: { time: string; text: string }) { return <div className="console-line flex gap-3"><span className="shrink-0 text-muted">{time}</span><span>{text}</span></div> }
function ServerMetricIcon() { return <Zap className="h-4 w-4" aria-hidden="true" /> }
