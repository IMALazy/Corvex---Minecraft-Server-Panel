import { useCallback, useEffect, useState } from 'react'
import { apiFetch } from '@/lib/api'

interface ApiState<T> {
  data: T | null
  loading: boolean
  error: Error | null
  retry: () => void
}

export function useApi<T>(path: string, fallback: T, enabled = true): ApiState<T> {
  const [data, setData] = useState<T | null>(fallback)
  const [loading, setLoading] = useState(enabled)
  const [error, setError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0)

  const retry = useCallback(() => setAttempt((current) => current + 1), [])

  useEffect(() => {
    if (!enabled) {
      setLoading(false)
      return
    }
    let active = true
    setLoading(true)
    setError(null)
    apiFetch<T>(path)
      .then((result) => {
        if (active) setData(result)
      })
      .catch((reason: unknown) => {
        if (active) setError(reason instanceof Error ? reason : new Error('Request failed'))
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [attempt, enabled, path])

  return { data, loading, error, retry }
}
