import { useCallback, useEffect, useState } from 'react'
import { serverApi } from '@/lib/api'
import type { MemoryStats } from '@/types/system'

const POLL_INTERVAL_MS = 30_000

export function useMemoryStats() {
  const [stats, setStats] = useState<MemoryStats | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const refresh = useCallback(async () => {
    try {
      setStats(await serverApi.getMemory())
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch memory usage')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void refresh()
    const interval = setInterval(() => { void refresh() }, POLL_INTERVAL_MS)
    return () => clearInterval(interval)
  }, [refresh])

  return { stats, loading, error, refresh }
}
