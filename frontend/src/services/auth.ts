import api from './api'
import type { AuthResponse } from '@/types'

export const login = async (email: string, password: string): Promise<AuthResponse> => {
  const { data } = await api.post<AuthResponse>('/auth/login', { email, password })
  return data
}

export const register = async (email: string, password: string): Promise<AuthResponse> => {
  const { data } = await api.post<AuthResponse>('/auth/register', { email, password })
  return data
}

export const logout = () => {
  localStorage.removeItem('access_token')
  document.cookie = 'access_token=; Max-Age=0; path=/'
  window.location.href = '/login'
}
