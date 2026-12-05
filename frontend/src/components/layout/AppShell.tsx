import { Menu, RefreshCw } from 'lucide-react'
import { useLocation } from 'react-router-dom'
import { useState } from 'react'
import { Sidebar } from '@/components/layout/Sidebar'
import { ConnectionBanner } from '@/components/system/ConnectionBanner'
import { useConnectionStatus } from '@/hooks/useConnectionStatus'

const titles: Record<string, { title: string; description: string }> = {
  '/': { title: 'Server overview', description: 'Monitor instance health and take action fast.' },
  '/console': { title: 'Live console', description: 'Read output and send commands to your server.' },
  '/discord': { title: 'Discord Bot', description: 'Keep your community bridge connected.' },
  '/instances': { title: 'Instances', description: 'Manage Minecraft server instances.' },
  '/tasks': { title: 'Scheduled tasks', description: 'Automate restarts, backups, and announcements.' },
  '/users': { title: 'Sharing', description: 'Control access with granular permissions.' },
  '/ports': { title: 'Ports', description: 'Review network bindings across instances.' },
  '/backups': { title: 'Backups', description: 'Protect worlds before changes happen.' },
  '/settings': { title: 'Panel settings', description: 'Configure CORVEX for this host.' },
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const { pathname } = useLocation()
  const connection = useConnectionStatus()
  const page = titles[pathname] ?? { title: 'CORVEX Panel', description: 'Minecraft and Discord control.' }

  return (
    <div className="page-container">
      <Sidebar open={sidebarOpen} onClose={() => setSidebarOpen(false)} />
      <div className="main-content">
        <header className="sticky top-0 z-20 border-b border-outline/70 bg-surface/95 px-4 py-4 backdrop-blur lg:px-8">
          <div className="flex items-center gap-3">
            <button className="btn-icon lg:hidden" onClick={() => setSidebarOpen(true)} aria-label="Buka navigasi"><Menu className="h-5 w-5" aria-hidden="true" /></button>
            <div className="min-w-0 flex-1">
              <h1 className="font-headline text-headline-lg text-on-surface">{page.title}</h1>
              <p className="mt-1 truncate text-body-sm text-muted">{page.description}</p>
            </div>
            <div className={`hidden items-center gap-2 rounded-full px-2.5 py-1.5 text-body-sm sm:flex ${connection.isOnline ? 'bg-success-container text-on-success-container' : 'bg-warning/10 text-warning'}`}>
              <span className={`h-1.5 w-1.5 rounded-full ${connection.isOnline ? 'bg-success' : 'bg-warning animate-pulse-soft'}`} />
              {connection.isOnline ? 'Connected' : 'Offline'}
            </div>
            <button className="btn-icon" onClick={() => window.location.reload()} aria-label="Muat ulang aplikasi"><RefreshCw className="h-4 w-4" aria-hidden="true" /></button>
          </div>
        </header>
        <main className="page-content">
          {connection.showBanner && <ConnectionBanner onDismiss={connection.dismiss} />}
          {children}
        </main>
      </div>
    </div>
  )
}
