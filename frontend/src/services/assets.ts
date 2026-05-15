import api from './api'
import type { Asset, PaginatedAssets } from '@/types'

export const getAssets = async (params?: {
  category?: string
  sort_by?: string
  page?: number
  limit?: number
}): Promise<Asset[]> => {
  // Filter out 'all' category and 'none' sort
  const filteredParams = {
    ...params,
    category: params?.category === 'all' ? undefined : params?.category,
    sort_by: params?.sort_by === 'none' ? undefined : params?.sort_by,
  }
  
  const { data } = await api.get<Asset[] | PaginatedAssets>('/api/assets', { 
    params: filteredParams 
  })
  // Handle both array and paginated response
  if (Array.isArray(data)) return data
  return (data as PaginatedAssets).data
}
