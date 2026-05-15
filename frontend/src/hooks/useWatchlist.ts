'use client'
import { useState, useCallback } from 'react'
import type { Asset } from '@/types'
import { getWatchlist, addToWatchlist, removeFromWatchlist } from '@/services/watchlist'

export function useWatchlist() {
  const [watchlist, setWatchlist] = useState<Asset[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const fetchWatchlist = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await getWatchlist()
      setWatchlist(data)
    } catch {
      setError('Gagal memuat watchlist')
    } finally {
      setLoading(false)
    }
  }, [])

  const add = useCallback(async (assetId: string) => {
    await addToWatchlist(assetId)
    await fetchWatchlist()
  }, [fetchWatchlist])

  const remove = useCallback(async (assetId: string) => {
    await removeFromWatchlist(assetId)
    setWatchlist((prev) => prev.filter((a) => a.id !== assetId))
  }, [])

  return { watchlist, loading, error, fetchWatchlist, add, remove }
}
