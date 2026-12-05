import { Archive, CalendarClock, Layers, Network, Settings2, Users } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { SectionHeader } from '@/components/ui/SectionHeader'

const icons: Record<string, LucideIcon> = { layers: Layers, calendar: CalendarClock, users: Users, network: Network, archive: Archive, settings: Settings2 }

export function SimplePage({ title, description, icon }: { title: string; description: string; icon: string }) {
  const Icon = icons[icon] ?? Settings2
  return <div className="animate-fade-in"><SectionHeader title={title} description={description} action={<button className="btn-primary">Tambah</button>} /><section className="card-elevated flex min-h-72 flex-col items-center justify-center p-8 text-center"><span className="mb-4 flex h-12 w-12 items-center justify-center rounded bg-primary-container text-primary"><Icon className="h-6 w-6" aria-hidden="true" /></span><h2 className="font-headline text-headline-md text-on-surface">Belum ada data tersambung</h2><p className="mt-2 max-w-sm text-body-sm text-muted">Hubungkan backend CORVEX untuk memuat data {title.toLowerCase()}. Tampilan ini tetap aman saat API offline.</p><button className="btn-secondary mt-5">Coba lagi</button></section></div>
}
