import { useCallback, useEffect, useState } from 'react'

export function useConnectionStatus() {
  const [isOnline, setIsOnline] = useState(() => navigator.onLine)
  const [dismissed, setDismissed] = useState(false)

  useEffect(() => {
    const handleOnline = () => {
      setIsOnline(true)
      setDismissed(false)
    }
    const handleOffline = () => {
      setIsOnline(false)
      setDismissed(false)
    }
    window.addEventListener('online', handleOnline)
    window.addEventListener('offline', handleOffline)
    return () => {
      window.removeEventListener('online', handleOnline)
      window.removeEventListener('offline', handleOffline)
    }
  }, [])

  const dismiss = useCallback(() => setDismissed(true), [])
  return { isOnline, showBanner: !isOnline && !dismissed, dismiss }
}
