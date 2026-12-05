import { useEffect } from 'react'
import { NavLink } from 'react-router-dom'
import { Archive, Bot, CalendarClock, ChevronRight, FileCode2, LayoutDashboard, Layers, Network, Server, SlidersHorizontal, Users, X } from 'lucide-react'
import { BrandMark } from '@/components/brand/BrandMark'

interface SidebarProps {
  open: boolean
  onClose: () => void
}

const primaryLinks = [
  { to: '/', label: 'My Servers', icon: Server },
  { to: '/discord', label: 'Discord Bot', icon: Bot, status: true },
  { to: '/settings', label: 'Panel Settings', icon: SlidersHorizontal },
]

const serverLinks = [
  { to: '/', label: 'Overview', icon: LayoutDashboard },
  { to: '/console', label: 'Console', icon: FileCode2 },
  { to: '/instances', label: 'Instances', icon: Layers },
  { to: '/tasks', label: 'Tasks', icon: CalendarClock },
  { to: '/users', label: 'Sharing', icon: Users },
  { to: '/ports', label: 'Ports', icon: Network },
  { to: '/backups', label: 'Backups', icon: Archive },
]

export function Sidebar({ open, onClose }: SidebarProps) {
  useEffect(() => {
    const handleKey = (event: KeyboardEvent) => event.key === 'Escape' && onClose()
    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [onClose])

  return (
    <>
      {open && <button className="sidebar-backdrop !block" onClick={onClose} aria-label="Tutup navigasi" />}
      <aside className={`sidebar transform transition-transform duration-surface-enter ease-surface-enter lg:translate-x-0 ${open ? 'translate-x-0' : '-translate-x-full'}`}>
        <div className="flex flex-1 flex-col gap-6 overflow-y-auto p-4">
          <div className="flex items-center justify-between px-2 pt-1">
            <NavLink to="/" className="flex items-center gap-2.5" onClick={onClose} aria-label="CORVEX Panel beranda">
              <BrandMark />
              <span className="font-headline text-title-md tracking-tight text-on-surface">CORVEX PANEL</span>
            </NavLink>
            <button type="button" className="btn-icon lg:hidden" onClick={onClose} aria-label="Tutup navigasi">
              <X className="h-4 w-4" aria-hidden="true" />
            </button>
          </div>

          <nav aria-label="Navigasi utama" className="flex flex-col gap-6">
            <NavGroup label="Menu">
              {primaryLinks.map(({ to, label, icon: Icon, status }) => (
                <NavItem key={to} to={to} label={label} icon={<Icon className="h-4 w-4" aria-hidden="true" />} onClick={onClose} status={status} end={to === '/'} />
              ))}
            </NavGroup>
            <NavGroup label="Server settings">
              {serverLinks.map(({ to, label, icon: Icon }) => (
                <NavItem key={to} to={to} label={label} icon={<Icon className="h-4 w-4" aria-hidden="true" />} onClick={onClose} end={to === '/'} />
              ))}
            </NavGroup>
          </nav>
        </div>

        <div className="flex flex-col gap-3 border-t border-outline-sidebar p-4">
          <div className="rounded-md border border-outline bg-surface-card p-3">
            <div className="flex items-center justify-between gap-2">
              <span className="label-sm mb-0">Backend status</span>
              <span className="font-mono text-mono-sm text-muted">v1.0.0</span>
            </div>
            <div className="badge-dot badge-success mt-2 w-fit">Backend running</div>
            <div className="mt-3 flex flex-col gap-1 border-t border-outline pt-2 text-body-sm">
              <div className="flex justify-between"><span className="text-muted">Host OS</span><span className="text-on-surface-card">Windows / Linux</span></div>
              <div className="flex justify-between"><span className="text-muted">Bind</span><span className="font-mono text-mono-sm text-on-surface-card">0.0.0.0:8080</span></div>
            </div>
          </div>
          <button className="flex items-center gap-3 rounded p-2 text-left hover:bg-surface-elevated" aria-label="Buka profil admin">
            <span className="flex h-8 w-8 items-center justify-center rounded-full bg-primary-container font-headline text-title-md text-on-primary-container">A</span>
            <span className="min-w-0 flex-1"><span className="block truncate font-label text-label-lg text-on-surface">Admin</span><span className="block text-body-sm text-muted">Owner</span></span>
            <ChevronRight className="h-4 w-4 text-muted" aria-hidden="true" />
          </button>
        </div>
      </aside>
    </>
  )
}

function NavGroup({ label, children }: { label: string; children: React.ReactNode }) {
  return <div className="flex flex-col gap-1"><span className="label-sm px-2.5 pb-1">{label}</span>{children}</div>
}

function NavItem({ to, label, icon, status, onClick, end }: { to: string; label: string; icon: React.ReactNode; status?: boolean; onClick: () => void; end?: boolean }) {
  return (
    <NavLink to={to} end={end} onClick={onClick} className={({ isActive }) => `flex items-center justify-between gap-3 rounded px-2.5 py-2 text-on-surface-sidebar transition-colors duration-state-change ${isActive ? 'bg-surface-elevated text-on-surface' : 'hover:bg-surface-elevated hover:text-on-surface'}`}>
      <span className="flex items-center gap-3">{icon}<span className="font-label text-label-lg">{label}</span></span>
      {status && <span className="h-2 w-2 rounded-full bg-success" title="Bot connected" />}
    </NavLink>
  )
}
