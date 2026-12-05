import { KeyRound } from 'lucide-react'
import { useMemo, useState } from 'react'
import { AuthCard } from '@/components/auth/AuthCard'

export default function Setup() {
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [saved, setSaved] = useState(false)
  const strength = useMemo(() => password.length >= 16 ? 'Strong' : password.length >= 12 ? 'Good' : 'Use 12+ characters', [password])
  const submit = (event: React.FormEvent) => { event.preventDefault(); if (password.length >= 12 && password === confirm) setSaved(true) }
  return <AuthCard eyebrow="FIRST-TIME SETUP"><form onSubmit={submit} className="flex flex-col gap-4"><div><h2 className="font-headline text-headline-md text-on-surface">Buat password admin</h2><p className="mt-1 text-body-sm text-muted">Password ini melindungi seluruh kontrol server CORVEX.</p></div><div><label className="label" htmlFor="setup-password">Password baru</label><input id="setup-password" className="input" type="password" value={password} onChange={(event) => setPassword(event.target.value)} minLength={12} autoComplete="new-password" placeholder="Minimal 12 karakter" /><p className={`mt-1 text-body-sm ${password.length >= 12 ? 'text-success' : 'text-muted'}`}>{strength}</p></div><div><label className="label" htmlFor="setup-confirm">Konfirmasi password</label><input id="setup-confirm" className="input" type="password" value={confirm} onChange={(event) => setConfirm(event.target.value)} minLength={12} autoComplete="new-password" /></div>{saved && <p className="rounded border border-success/40 bg-success-container p-3 text-body-sm text-on-success-container" role="status">Password siap disimpan saat backend terhubung.</p>}<button className="btn-primary w-full" type="submit"><KeyRound className="h-4 w-4" aria-hidden="true" />Simpan dan masuk</button></form></AuthCard>
}
