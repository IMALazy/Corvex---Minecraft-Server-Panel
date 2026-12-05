import { Filter, Play, Send, Terminal } from 'lucide-react'
import { useState } from 'react'

const lines = [
  ['14:31:04', 'info', '[Server thread/INFO]: Done (2.184s)! For help, type "help"'],
  ['14:31:08', 'info', '[Async Chat Thread - #8/INFO]: <Alex> Welcome back everyone'],
  ['14:31:12', 'info', '[Server thread/INFO]: There are 8 players online'],
  ['14:31:19', 'info', '[Server thread/INFO]: Saving the game (this may take a moment!)'],
  ['14:31:20', 'warn', '[Server thread/WARN]: Can not keep up! Is the server overloaded?'],
] as const

export default function Console() {
  const [command, setCommand] = useState('')
  const [filter, setFilter] = useState('')
  const filtered = lines.filter(([, , text]) => text.toLowerCase().includes(filter.toLowerCase()))
  return <div className="animate-fade-in"><div className="mb-5 flex flex-wrap items-end justify-between gap-4"><div><p className="mb-2 font-mono text-mono-sm text-primary">SURVIVAL SMP / CONSOLE</p><h2 className="font-headline text-headline-lg text-on-surface">Live console</h2></div><span className="badge-dot badge-success">Connected</span></div><section className="card overflow-hidden"><div className="flex flex-wrap gap-3 border-b border-outline p-4"><label className="relative min-w-[220px] flex-1"><Filter className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" aria-hidden="true" /><input className="input pl-9" placeholder="Filter output" value={filter} onChange={(event) => setFilter(event.target.value)} aria-label="Filter console output" /></label><button className="btn-secondary"><Terminal className="h-4 w-4" aria-hidden="true" />Clear</button></div><div className="console-viewport min-h-[480px] rounded-none">{filtered.map(([time, level, text]) => <div className={`console-line console-line-${level} flex gap-3`} key={`${time}-${text}`}><span className="shrink-0 text-muted">{time}</span><span>{text}</span></div>)}</div><form className="flex gap-2 border-t border-outline bg-surface-card p-3" onSubmit={(event) => { event.preventDefault(); setCommand('') }}><span className="flex items-center pl-2 font-mono text-mono-sm text-primary">$</span><input className="input flex-1 border-0 bg-transparent" value={command} onChange={(event) => setCommand(event.target.value)} placeholder="Send a server command..." aria-label="Server command" /><button className="btn-primary btn-icon" type="submit" disabled={!command.trim()} aria-label="Kirim command"><Send className="h-4 w-4" aria-hidden="true" /></button></form></section><p className="mt-3 flex items-center gap-2 text-body-sm text-muted"><Play className="h-3.5 w-3.5 text-success" aria-hidden="true" />Scrollback menyimpan 5.000 baris terakhir di browser.</p></div>
}
