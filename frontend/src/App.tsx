import { Navigate, Route, Routes } from 'react-router-dom'
import { AppShell } from '@/components/layout/AppShell'
import { AppErrorBoundary } from '@/components/system/AppErrorBoundary'
import Overview from '@/pages/Overview'
import Login from '@/pages/Login'
import Setup from '@/pages/Setup'
import Console from '@/pages/Console'
import DiscordSettings from '@/pages/DiscordSettings'
import FileManager from '@/pages/FileManager'
import { SimplePage } from '@/pages/SimplePage'

function ProtectedRoutes() {
  return (
    <AppShell>
      <Routes>
        <Route path="/" element={<Overview />} />
        <Route path="/console" element={<Console />} />
        <Route path="/discord" element={<DiscordSettings />} />
        <Route path="/files" element={<FileManager />} />
        <Route path="/instances" element={<SimplePage title="Instances" description="Create and manage isolated Minecraft server directories." icon="layers" />} />
        <Route path="/tasks" element={<SimplePage title="Scheduled tasks" description="Automate restarts, backups, and console announcements." icon="calendar" />} />
        <Route path="/users" element={<SimplePage title="Sharing" description="Manage team access and server permissions." icon="users" />} />
        <Route path="/ports" element={<SimplePage title="Ports" description="Review active and reserved network ports." icon="network" />} />
        <Route path="/backups" element={<SimplePage title="Backups" description="Protect worlds before changes happen." icon="archive" />} />
        <Route path="/settings" element={<SimplePage title="Panel settings" description="Configure this CORVEX host." icon="settings" />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </AppShell>
  )
}

export default function App() {
  return (
    <AppErrorBoundary>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/setup" element={<Setup />} />
        <Route path="*" element={<ProtectedRoutes />} />
      </Routes>
    </AppErrorBoundary>
  )
}
