# Custom Backend Authentication Migration Plan

Goal: Migrasi sistem autentikasi dari Supabase Auth (`auth.users`) ke implementasi kustom di backend Go menggunakan JSON Web Tokens (JWT) dan hashing password dengan `bcrypt`. Hal ini bertujuan untuk menghindari masalah algoritma JWT eksternal dan memberikan kontrol penuh atas manajemen user di dalam aplikasi.

## User Review Required

> [!WARNING]
> **Database Schema Changes**
> Saat ini tabel `watchlist` merujuk ke tabel internal Supabase `auth.users`. Kita harus membuat tabel `public.users` sendiri dan mengubah relasi pada tabel `watchlist`. Data user lama di Supabase Auth tidak akan terbawa secara otomatis, sehingga user harus mendaftar ulang (register). Apakah ini dapat diterima?

## Decisions Made

- **Endpoint `/auth/register`**: Akan diimplementasikan untuk pendaftaran user baru.
- **Token Expiry**: Ditetapkan selama 24 jam.

## Proposed Changes

---

### Database Schema

Kita perlu menambahkan tabel user dan memperbarui relasi foreign key pada tabel yang sudah ada.

#### [NEW] Custom Users Table & Migration
- Membuat tabel `public.users` yang berisi:
  - `id` (UUID)
  - `email` (VARCHAR, UNIQUE)
  - `password_hash` (VARCHAR)
  - `created_at` (TIMESTAMP)
- Mengubah foreign key `user_id` di tabel `watchlist` dari `auth.users(id)` ke `public.users(id)`.

---

### Backend Logic & Dependencies

Kita akan menggunakan library standar untuk hashing dan mengelola JWT secara mandiri.

#### [MODIFY] `backend/go.mod`
- Menambahkan dependensi `golang.org/x/crypto/bcrypt` untuk melakukan proses hashing dan verifikasi password.

#### [NEW] `backend/models/user.go`
- Mendefinisikan struct `User` untuk representasi data dari tabel `public.users`.
- Mendefinisikan struct `RegisterRequest` dan `LoginRequest`.

#### [MODIFY] `backend/handlers/auth.go`
- **LoginHandler**: Mengubah logika dari pemanggilan `supabase-go` menjadi query langsung ke tabel `public.users`. Kemudian memverifikasi password dengan `bcrypt.CompareHashAndPassword`. Jika valid, men-generate JWT baru dengan algoritma `HS256` menggunakan secret dari `.env`.
- **RegisterHandler (New)**: Membuat fungsi baru untuk menerima email dan password, melakukan hashing menggunakan `bcrypt.GenerateFromPassword`, lalu menyimpan user baru ke tabel `public.users`.

#### [MODIFY] `backend/middleware/auth.go`
- Kode verifikasi JWT sebenarnya hampir tidak perlu diubah karena sudah menggunakan `jwt.ParseWithClaims`. Namun, kita akan memastikan bahwa kita secara eksplisit menetapkan metode `HS256` dan membaca secret dari environment variable dengan benar.

---

### Infrastructure / Environment

#### [MODIFY] `.env`
- Memastikan `SUPABASE_JWT_SECRET` yang ada digunakan khusus untuk JWT backend kita sendiri, atau kita bisa menggunakan nama baru seperti `BACKEND_JWT_SECRET` agar tidak bingung.

## Verification Plan

### Automated Tests
1. **API Testing via Swagger/cURL**:
   - Hit `POST /auth/register` dengan email dan password. Harapannya mengembalikan respon sukses.
   - Hit `POST /auth/login` dengan kredensial tersebut. Harapannya mengembalikan JWT dengan format `HS256`.
   - Hit `GET /api/watchlist` dengan menyertakan JWT tersebut. Harapannya berhasil divalidasi oleh middleware dan mengembalikan array kosong atau data watchlist.

### Manual Verification
1. Mengecek isi tabel `public.users` di database Supabase untuk memastikan `password_hash` tersimpan dengan format bcrypt (tidak plain-text).
2. Memasukkan password yang salah saat login untuk memastikan mekanisme `bcrypt.CompareHashAndPassword` menolak akses.
