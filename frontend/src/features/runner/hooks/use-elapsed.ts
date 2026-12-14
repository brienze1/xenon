import { useEffect, useState } from 'react'

/** Milliseconds since `startedAt`, re-rendering once a second; 0 when `startedAt` is empty. */
export function useElapsed(startedAt: string): number {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    if (!startedAt) {
      return
    }
    const timer = window.setInterval(() => setNow(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [startedAt])
  if (!startedAt) {
    return 0
  }
  return Math.max(0, now - Date.parse(startedAt))
}
