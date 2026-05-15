'use client'
import { useState, useEffect } from 'react'
import { jwtDecode } from 'jwt-decode'
import { logout } from '@/services/auth'

interface JWTPayload {
  sub: string
  email: string
  exp: number
}

export function useAuth() {
  const [user, setUser] = useState<JWTPayload | null>(null)

  useEffect(() => {
    const token = localStorage.getItem('access_token')
    if (!token) return
    try {
      const decoded = jwtDecode<JWTPayload>(token)
      if (decoded.exp * 1000 < Date.now()) {
        logout()
      } else {
        setUser(decoded)
      }
    } catch {
      logout()
    }
  }, [])

  return { user, logout }
}
