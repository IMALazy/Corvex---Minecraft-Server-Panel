import { Component, type ErrorInfo, type ReactNode } from 'react'
import { AlertTriangle, RefreshCw } from 'lucide-react'

interface Props { children: ReactNode }
interface State { hasError: boolean; error?: Error }

export class AppErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false }

  static getDerivedStateFromError(error: Error): State {
    return { hasError: true, error }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('CORVEX frontend error', error, info)
  }

  render() {
    if (!this.state.hasError) return this.props.children
    return (
      <main className="flex min-h-screen items-center justify-center bg-surface p-6">
        <section className="card-elevated max-w-md p-6 text-center">
          <AlertTriangle className="mx-auto mb-4 h-8 w-8 text-warning" aria-hidden="true" />
          <h1 className="font-headline text-headline-md text-on-surface">Halaman tidak dapat dimuat</h1>
          <p className="mt-2 text-body-sm text-muted">Asset atau modul halaman gagal dimuat. Muat ulang halaman untuk mencoba lagi.</p>
          {this.state.error?.message && <p className="mt-3 break-words font-mono text-mono-sm text-error">{this.state.error.message}</p>}
          <button className="btn-primary mt-5" onClick={() => window.location.reload()}>
            <RefreshCw className="h-4 w-4" aria-hidden="true" />
            Muat ulang
          </button>
        </section>
      </main>
    )
  }
}
