export interface Asset {
  id: string
  symbol: string
  name: string
  category: 'crypto' | 'stock' | 'commodity' | 'currency'
  api_source: string
  price: number
  change_24h: number
  last_update: string
  created_at: string
}

export interface PaginatedAssets {
  data: Asset[]
  meta: {
    total_items: number
    total_pages: number
    current_page: number
    limit: number
  }
}

export interface AuthResponse {
  access_token: string
  token_type: string
  expires_in: number
  user: {
    id: string
    email: string
  }
}
