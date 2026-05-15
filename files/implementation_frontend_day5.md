# Frontend Development Planning — Day 5: Frontend Setup & UI

**Project**: Financial Market Price Aggregator (FMPA)
**Stack**: Next.js 14 + TypeScript + Tailwind CSS + Axios
**Backend**: Go API running on `http://localhost:3001`
**Auth**: Custom JWT (HS256) — No Supabase JS SDK dependency

---

## Overview

Halaman frontend yang dibangun pada Day 5 bertujuan memberikan pengalaman monitoring harga aset keuangan secara real-time. Pengguna dapat login, melihat watchlist pribadi mereka beserta harga terkini, serta menambah/menghapus aset dari watchlist.

> **Penting**: Autentikasi **tidak** menggunakan `@supabase/supabase-js`. Semua auth dilakukan via endpoint backend Go (`POST /auth/login`, `POST /auth/register`). Token JWT disimpan di `localStorage` dan disertakan pada setiap request API melalui Axios interceptor.

---

## Struktur Proyek

```
frontend/
├── public/
├── src/
│   ├── app/                    # Next.js App Router
│   │   ├── layout.tsx          # Root layout (font, global style)
│   │   ├── page.tsx            # Root redirect → /login atau /dashboard
│   │   ├── login/
│   │   │   └── page.tsx        # Halaman Login
│   │   ├── register/
│   │   │   └── page.tsx        # Halaman Register
│   │   └── dashboard/
│   │       └── page.tsx        # Halaman Dashboard (protected)
│   ├── components/
│   │   ├── ui/
│   │   │   ├── Spinner.tsx     # Loading spinner
│   │   │   ├── Badge.tsx       # Category badge (crypto, stock, dll)
│   │   │   └── Modal.tsx       # Base modal wrapper
│   │   ├── layout/
│   │   │   ├── Header.tsx      # Navbar: logo, user email, logout
│   │   │   └── PageWrapper.tsx # Container layout
│   │   ├── AssetTable.tsx      # Tabel aset watchlist dengan harga
│   │   ├── AssetModal.tsx      # Modal pencarian & tambah aset
│   │   └── PriceChange.tsx     # Komponen badge perubahan harga (+/-)
│   ├── services/
│   │   ├── api.ts              # Axios instance + JWT interceptor
│   │   ├── auth.ts             # login(), register(), logout()
│   │   ├── assets.ts           # getAssets(), getAsset()
│   │   └── watchlist.ts        # getWatchlist(), addToWatchlist(), remove()
│   ├── hooks/
│   │   ├── useAuth.ts          # Baca token, expose user info + logout
│   │   └── useWatchlist.ts     # Fetch & mutate watchlist state
│   ├── types/
│   │   └── index.ts            # TypeScript interfaces: Asset, AuthResponse, dll
│   └── middleware.ts           # Next.js middleware — redirect unauthenticated
├── .env.local
├── tailwind.config.ts
└── package.json
```

---

## Environment Variables

Buat file `.env.local` di root folder `frontend/`:

```env
NEXT_PUBLIC_API_URL=http://localhost:3001
```

---

## Tipe Data (types/index.ts)

```typescript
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
```

---

## Step 5.1 — Project Setup

### Perintah Instalasi

```bash
npx create-next-app@latest frontend \
  --typescript \
  --tailwind \
  --eslint \
  --app \
  --src-dir \
  --import-alias "@/*" \
  --no-git

cd frontend
npm install axios
```

### Catatan Penting

- Gunakan **App Router** (folder `src/app/`) bukan Pages Router
- **Jangan** install `@supabase/supabase-js`
- Tailwind CSS sudah termasuk dari `create-next-app`

---

## Step 5.2 — API Client & Auth Service

### `src/services/api.ts`

```typescript
import axios from 'axios'

const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL,
  headers: { 'Content-Type': 'application/json' },
})

// Inject JWT token dari localStorage ke setiap request
api.interceptors.request.use((config) => {
  if (typeof window !== 'undefined') {
    const token = localStorage.getItem('access_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
  }
  return config
})

// Auto logout jika menerima 401
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('access_token')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export default api
```

### `src/services/auth.ts`

```typescript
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
  window.location.href = '/login'
}
```

### `src/services/assets.ts`

```typescript
import api from './api'
import type { Asset, PaginatedAssets } from '@/types'

export const getAssets = async (params?: {
  category?: string
  page?: number
  limit?: number
}): Promise<PaginatedAssets> => {
  const { data } = await api.get<PaginatedAssets>('/api/assets', { params })
  return data
}
```

### `src/services/watchlist.ts`

```typescript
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
```

### `src/hooks/useAuth.ts`

```typescript
'use client'
import { useState, useEffect } from 'react'
import { jwtDecode } from 'jwt-decode' // npm install jwt-decode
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
```

---

## Step 5.3 — Halaman Autentikasi

### `src/app/login/page.tsx` — Spesifikasi UI

**Layout**:
- Halaman centered (full viewport height)
- Card putih dengan shadow, lebar maksimal 400px
- Logo / nama aplikasi di bagian atas card
- Form: input email, input password (toggle show/hide), tombol "Login"
- Link ke `/register` di bawah form
- Tampilkan pesan error dari API (contoh: "Invalid email or password")
- Tombol loading state saat request sedang berlangsung

**Logika**:
1. Submit form → panggil `login(email, password)` dari `services/auth.ts`
2. Simpan `access_token` ke `localStorage`
3. Redirect ke `/dashboard`
4. Jika error: tampilkan pesan error dari response

### `src/app/register/page.tsx` — Spesifikasi UI

**Layout**: Sama seperti login, tambahkan field konfirmasi password
- Validasi client-side: password harus cocok sebelum submit
- Setelah register sukses: redirect ke `/login` dengan pesan sukses

---

## Step 5.4 — Protected Routes (Middleware)

### `src/middleware.ts`

```typescript
import { NextResponse } from 'next/server'
import type { NextRequest } from 'next/server'

const PUBLIC_ROUTES = ['/login', '/register']

export function middleware(request: NextRequest) {
  const token = request.cookies.get('access_token')?.value
  const pathname = request.nextUrl.pathname

  const isPublic = PUBLIC_ROUTES.some((r) => pathname.startsWith(r))

  if (!token && !isPublic) {
    return NextResponse.redirect(new URL('/login', request.url))
  }

  if (token && isPublic) {
    return NextResponse.redirect(new URL('/dashboard', request.url))
  }

  return NextResponse.next()
}

export const config = {
  matcher: ['/((?!api|_next/static|_next/image|favicon.ico).*)'],
}
```

> **Catatan**: Next.js middleware tidak bisa membaca `localStorage`. Gunakan **cookie** `access_token` untuk redirect di server-side. Saat login, simpan token ke **keduanya**: `localStorage` dan cookie (`document.cookie`).

---

## Step 5.5 — Dashboard Page

### `src/app/dashboard/page.tsx` — Spesifikasi UI

**Layout keseluruhan**:
```
┌─────────────────────────────────────────────────┐
│  HEADER: Logo | "My Watchlist" | user@email | [Logout] │
├─────────────────────────────────────────────────┤
│  [+ Add Asset]                         [Refresh] │
│                                                  │
│  ┌────────────────────────────────────────────┐  │
│  │ ASSET TABLE                                │  │
│  │ Symbol | Name | Category | Price | 24h%   │  │
│  │  BTC   | Bitcoin | Crypto | $79,898 | +2.1%│  │
│  │  ...                                       │  │
│  │                                            │  │
│  │ [Empty state jika watchlist kosong]        │  │
│  └────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────┘
```

**Fitur**:
- Fetch watchlist dari `GET /api/watchlist` saat mount
- Tampilkan loading skeleton saat fetching
- Tombol **"+ Add Asset"** membuka `AssetModal`
- Tombol **"Remove"** (ikon trash) di setiap baris → hapus dari watchlist
- Harga ditampilkan dengan format USD 2 desimal
- `change_24h` positif → teks hijau dengan ikon ▲, negatif → merah dengan ▼
- `last_update` ditampilkan sebagai waktu relatif (e.g., "2 menit lalu")

---

## Step 5.6 — Komponen AssetTable

### `src/components/AssetTable.tsx` — Spesifikasi

**Props**:
```typescript
interface AssetTableProps {
  assets: Asset[]
  onRemove: (assetId: string) => void
  isLoading?: boolean
}
```

**Kolom tabel**:
| Kolom | Konten | Format |
|---|---|---|
| Symbol | Badge dengan warna per kategori | `BTC` |
| Nama | Nama lengkap aset | `Bitcoin` |
| Kategori | Badge warna: Crypto=ungu, Stock=biru, Commodity=kuning, Currency=hijau | |
| Harga | USD dengan 2 desimal | `$79,898.00` |
| 24h Change | % dengan ikon dan warna | `▲ +2.1%` hijau / `▼ -1.3%` merah |
| Last Update | Waktu relatif | `5 mnt lalu` |
| Aksi | Tombol remove | Ikon trash merah |

**Empty State** (saat watchlist kosong):
```
🔍 Watchlist Anda masih kosong.
Klik "+ Add Asset" untuk mulai memantau aset.
```

**Mobile Responsive**:
- Di layar kecil (<768px), tampilkan sebagai **card** bukan tabel
- Setiap card menampilkan: Symbol, Name, Price (besar), Change%

---

## Step 5.7 — Komponen AssetModal

### `src/components/AssetModal.tsx` — Spesifikasi

**Props**:
```typescript
interface AssetModalProps {
  isOpen: boolean
  onClose: () => void
  onAdd: (assetId: string) => void
  watchlistIds: string[]  // Untuk disable aset yang sudah di watchlist
}
```

**Layout modal**:
```
┌────────────────────────────────────────┐
│ Tambah Aset ke Watchlist          [✕]  │
├────────────────────────────────────────┤
│ [🔍 Cari nama atau simbol...]          │
│ Filter: [Semua] [Crypto] [Stock]       │
│         [Commodity] [Currency]         │
├────────────────────────────────────────┤
│ Bitcoin         BTC   $79,898  [+ Add] │
│ Ethereum        ETH   $3,200   [+ Add] │
│ Apple Inc.      AAPL  $175.20  [Added] │  ← disabled jika sudah di watchlist
│ ...                                    │
├────────────────────────────────────────┤
│ [Request Aset Baru] (placeholder btn)  │
└────────────────────────────────────────┘
```

**Logika**:
1. Saat modal dibuka: fetch `GET /api/assets?limit=40`
2. Filter client-side berdasarkan input pencarian dan kategori yang dipilih
3. Tombol "Add" → panggil `addToWatchlist(assetId)` → refresh watchlist → close modal
4. Aset yang sudah ada di watchlist ditampilkan tombol "Added" (disabled, abu-abu)
5. Tombol "Request Aset Baru" hanya placeholder (tidak ada backend action di MVP)

---

## Alur Kerja Lengkap (End-to-End Flow)

```
1. User buka /login
   └→ Isi email + password → POST /auth/login
      └→ Simpan access_token di localStorage + cookie
         └→ Redirect ke /dashboard

2. Dashboard load
   └→ GET /api/watchlist (dengan Bearer token di header)
      └→ Render AssetTable dengan data harga dari Redis

3. User klik "+ Add Asset"
   └→ Modal terbuka → GET /api/assets
      └→ Filter/cari aset
         └→ Klik "Add" → POST /api/watchlist
            └→ Refresh watchlist → Modal tutup

4. User klik Remove
   └→ DELETE /api/watchlist/{asset_id}
      └→ Update state lokal

5. User klik Logout
   └→ Hapus localStorage + cookie
      └→ Redirect ke /login
```

---

## Checklist Implementasi

- [ ] **5.1** Setup Next.js + TypeScript + Tailwind, buat `.env.local`
- [ ] **5.2** Buat `services/api.ts` (Axios + JWT interceptor + 401 handler)
- [ ] **5.2** Buat `services/auth.ts`, `services/assets.ts`, `services/watchlist.ts`
- [ ] **5.2** Buat `hooks/useAuth.ts`
- [ ] **5.3** Buat halaman `/login` — form + error handling + redirect
- [ ] **5.3** Buat halaman `/register` — form + validasi password + redirect
- [ ] **5.4** Buat `middleware.ts` — redirect unauthenticated ke `/login`
- [ ] **5.5** Buat halaman `/dashboard` — layout + fetch watchlist + loading state
- [ ] **5.6** Buat komponen `AssetTable` — harga + 24h change + format + mobile card
- [ ] **5.6** Buat komponen `PriceChange` — badge +/- dengan warna
- [ ] **5.7** Buat komponen `AssetModal` — search + filter + add + placeholder request btn
- [ ] **Test E2E**: Register → Login → Dashboard → Add Asset → Remove Asset → Logout

---

## Acceptance Criteria (Definition of Done)

| Fitur | Kriteria |
|---|---|
| Login | Token JWT tersimpan, redirect ke dashboard, error ditampilkan |
| Register | User baru terdaftar di backend, redirect ke login |
| Protected Route | `/dashboard` tanpa token → redirect ke `/login` |
| Dashboard | Watchlist ditampilkan dengan harga & 24h change dari backend |
| Add Asset | Modal terbuka, aset bisa dicari, ditambahkan ke watchlist |
| Remove Asset | Aset hilang dari tabel setelah dihapus |
| Logout | Token terhapus, redirect ke login |
| Responsive | Tampilan kartu yang benar di layar ≤768px |

---

## Referensi API Backend

| Method | Endpoint | Auth | Deskripsi |
|---|---|---|---|
| POST | `/auth/login` | No | Login, return JWT |
| POST | `/auth/register` | No | Register user baru |
| GET | `/api/assets` | No | Daftar semua aset + harga |
| GET | `/api/watchlist` | Bearer | Watchlist user + harga dari Redis |
| POST | `/api/watchlist` | Bearer | Tambah aset ke watchlist |
| DELETE | `/api/watchlist/{asset_id}` | Bearer | Hapus aset dari watchlist |
| GET | `/health` | No | Health check backend |
