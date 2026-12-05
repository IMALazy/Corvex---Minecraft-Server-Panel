import type { ReactNode } from 'react'
import { BrandMark } from '@/components/brand/BrandMark'

export function AuthCard({ children, eyebrow }: { children: ReactNode; eyebrow?: string }) {
  return (
    <main className="flex min-h-screen items-center justify-center bg-surface p-4 sm:p-6">
      <div className="w-full max-w-md">
        <div className="mb-6 flex flex-col items-center gap-3 text-center"><BrandMark size="lg" /><div><h1 className="font-headline text-headline-lg text-on-surface">CORVEX PANEL</h1><p className="mt-1 text-body-sm text-muted">Minecraft & Discord control daemon</p></div></div>
        <section className="card-elevated p-6">{eyebrow && <span className="badge badge-primary mb-3">{eyebrow}</span>}{children}</section>
        <p className="mt-4 text-center font-mono text-mono-sm text-muted">Backend status · <span className="text-success">Running</span></p>
      </div>
    </main>
  )
}
