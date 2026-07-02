import { useEffect, useState } from 'react'

/**
 * Tracks browser connectivity via the online/offline window events so the UI
 * can show a persistent banner and pre-empt doomed requests when the user is
 * disconnected. Initialised from navigator.onLine, guarded for non-browser
 * (SSR/test) environments.
 */
export function useOnlineStatus(): boolean {
  const [online, setOnline] = useState<boolean>(() =>
    typeof navigator === 'undefined' ? true : navigator.onLine,
  )

  useEffect(() => {
    const handleOnline = () => setOnline(true)
    const handleOffline = () => setOnline(false)
    window.addEventListener('online', handleOnline)
    window.addEventListener('offline', handleOffline)
    return () => {
      window.removeEventListener('online', handleOnline)
      window.removeEventListener('offline', handleOffline)
    }
  }, [])

  return online
}
