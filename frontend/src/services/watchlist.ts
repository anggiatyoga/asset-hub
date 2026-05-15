import api from './api'
import type { Asset } from '@/types'

export const getWatchlist = async (): Promise<Asset[]> => {
  const { data } = await api.get<Asset[]>('/api/watchlist')
  return data
}

export const addToWatchlist = async (assetId: string): Promise<void> => {
  await api.post('/api/watchlist', { asset_id: assetId })
}

export const removeFromWatchlist = async (assetId: string): Promise<void> => {
  await api.delete(`/api/watchlist/${assetId}`)
}
