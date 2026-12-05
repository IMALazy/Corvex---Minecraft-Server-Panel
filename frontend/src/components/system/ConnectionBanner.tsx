import { WifiOff, X } from 'lucide-react'

interface ConnectionBannerProps {
  onDismiss: () => void
}

export function ConnectionBanner({ onDismiss }: ConnectionBannerProps) {
  return (
    <div className="mb-5 flex items-start gap-3 rounded border border-warning/40 bg-warning/10 px-4 py-3 text-warning" role="status">
      <WifiOff className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
      <p className="flex-1 text-body-sm">Tidak terhubung ke internet. Beberapa data live dan integrasi Discord mungkin tidak tersedia.</p>
      <button className="rounded p-1 hover:bg-warning/20" onClick={onDismiss} aria-label="Tutup peringatan koneksi">
        <X className="h-4 w-4" aria-hidden="true" />
      </button>
    </div>
  )
}
