import { Eye, EyeOff, ShieldCheck } from 'lucide-react'
import { useState } from 'react'
import { AuthCard } from '@/components/auth/AuthCard'

export default function Login() {
  const [show, setShow] = useState(false)
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const submit = (event: React.FormEvent) => { event.preventDefault(); setError(password ? 'Backend login belum terhubung. Gunakan panel saat API aktif.' : 'Password admin wajib diisi.') }
  return <AuthCard><form onSubmit={submit} className="flex flex-col gap-4"><div><h2 className="font-headline text-headline-md text-on-surface">Masuk ke panel</h2><p className="mt-1 text-body-sm text-muted">Gunakan kredensial admin untuk mengelola instance server.</p></div><div><label className="label" htmlFor="login-password">Password admin</label><div className="relative"><input id="login-password" className="input pr-11" type={show ? 'text' : 'password'} value={password} onChange={(event) => setPassword(event.target.value)} autoComplete="current-password" /><button className="absolute right-2 top-1/2 -translate-y-1/2 p-2 text-muted hover:text-on-surface" type="button" onClick={() => setShow((value) => !value)} aria-label={show ? 'Sembunyikan password' : 'Tampilkan password'}>{show ? <EyeOff className="h-4 w-4" aria-hidden="true" /> : <Eye className="h-4 w-4" aria-hidden="true" />}</button></div></div>{error && <p className="rounded border border-warning/40 bg-warning/10 p-3 text-body-sm text-warning" role="alert">{error}</p>}<button className="btn-primary w-full" type="submit"><ShieldCheck className="h-4 w-4" aria-hidden="true" />Masuk ke panel</button><p className="text-center text-body-sm text-muted">Belum ada admin? <a className="text-primary hover:text-on-primary-container" href="/setup">Buat password pertama</a></p></form></AuthCard>
}
