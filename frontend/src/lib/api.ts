import type { ApiError } from '@/types'

export class ApiRequestError extends Error {
  status: number
  code?: string

  constructor(message: string, status: number, code?: string) {
    super(message)
    this.name = 'ApiRequestError'
    this.status = status
    this.code = code
  }
}

async function parseResponse<T>(response: Response): Promise<T> {
  const contentType = response.headers.get('content-type') ?? ''
  const body = contentType.includes('application/json') ? await response.json() : await response.text()
  if (!response.ok) {
    const error = body as Partial<ApiError>
    throw new ApiRequestError(error.error?.message ?? `Request failed (${response.status})`, response.status, error.error?.code)
  }
  return body as T
}

let csrfTokenPromise: Promise<string> | undefined

async function getCSRFToken() {
  if (!csrfTokenPromise) {
    csrfTokenPromise = fetch('/api/auth/csrf', { credentials: 'include', headers: { Accept: 'application/json' } })
      .then((response) => parseResponse<{ token: string }>(response))
      .then((result) => result.token)
      .catch((error) => {
        csrfTokenPromise = undefined
        throw error
      })
  }
  return csrfTokenPromise
}

export async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const method = (init?.method ?? 'GET').toUpperCase()
  const headers = new Headers(init?.headers)
  headers.set('Accept', 'application/json')
  if (init?.body && !(init.body instanceof FormData)) headers.set('Content-Type', 'application/json')
  if (!['GET', 'HEAD', 'OPTIONS'].includes(method) && path !== '/api/setup' && path !== '/api/auth/login') {
    headers.set('X-CSRF-Token', await getCSRFToken())
  }
  const response = await fetch(path, { ...init, method, credentials: 'include', headers })
  return parseResponse<T>(response)
}

export function apiUrl(path: string) {
  return path.startsWith('/') ? path : `/${path}`
}
