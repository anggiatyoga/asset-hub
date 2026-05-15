# Pagination & Category Filter for Assets API Plan

Goal: Membuat API endpoint untuk menampilkan seluruh aset yang tersedia (yang bisa ditambahkan ke watchlist) dengan fitur **Paginasi** (Pagination) dan **Filter Kategori** (Category Filter). 

## Open Questions

> [!IMPORTANT]
> 1. **Endpoint Name**: Apakah Anda ingin saya memodifikasi endpoint `GET /api/assets` yang sudah ada agar mendukung parameter `page` dan `limit`, **ATAU** membuat endpoint baru yang benar-benar terpisah (contoh: `GET /api/assets/explore`)? (Saran saya: modifikasi yang sudah ada agar lebih rapi).
> 2. **Response Format**: Saat menambahkan paginasi, biasanya response dibungkus menjadi sebuah object yang memiliki metadata paginasi. Apakah format response di bawah ini dapat diterima?
> ```json
> {
>   "data": [ ... list of assets ... ],
>   "meta": {
>     "total_items": 100,
>     "total_pages": 10,
>     "current_page": 1,
>     "limit": 10
>   }
> }
> ```

## Proposed Changes

---

### Backend Handlers

#### [MODIFY] `backend/handlers/assets.go`
- **Logika Paginasi**: 
  - Menerima query parameter `page` (default: 1) dan `limit` (default: 10).
  - Menghitung `offset` = `(page - 1) * limit`.
  - Menggunakan metode `.Range(offset, offset+limit-1, "")` pada query builder `supabase-go` untuk mengambil data terbatas.
- **Logika Filter (Sudah ada, tapi akan disempurnakan)**:
  - Menerima query parameter `category` (opsional). Jika ada, tambahkan `.Eq("category", category)`.
- **Menghitung Total Item (Count)**:
  - Melakukan query tambahan (atau memanfaatkan fitur count Supabase) untuk mendapatkan total aset berdasarkan filter, sehingga kita bisa mengembalikan `total_items` dan `total_pages` di response metadata.
- **Data Response**:
  - Memodifikasi response dari yang sebelumnya berupa raw JSON Array menjadi object JSON yang terstruktur (mengandung `data` dan `meta`).

#### [MODIFY] `backend/models/models.go`
- **Model Response Paginasi**: Menambahkan struct baru seperti `PaginatedAssetsResponse` untuk mempermudah Swagger documentation dan standardisasi output.

### Swagger Documentation

#### [MODIFY] Dokumentasi OpenAPI (`docs.go`)
- Memperbarui anotasi `@Param` untuk menyertakan `page` dan `limit`.
- Memperbarui anotasi `@Success` untuk menunjuk ke struct response baru (`PaginatedAssetsResponse`).
- Menjalankan `swag init` untuk memperbarui spesifikasi Swagger secara otomatis.

---

## Verification Plan

### Automated Tests
1. **API Testing via cURL / Swagger**:
   - Hit `GET /api/assets?page=1&limit=5`. Harapannya mengembalikan 5 aset pertama dengan metadata paginasi yang benar.
   - Hit `GET /api/assets?page=2&limit=5`. Harapannya mengembalikan 5 aset selanjutnya.
   - Hit `GET /api/assets?category=crypto&page=1&limit=10`. Harapannya mengembalikan maksimal 10 aset yang hanya memiliki kategori `crypto`.

### Manual Verification
1. Cek di Swagger UI (URL `/swagger/index.html`) untuk memastikan parameter `page` dan `limit` sudah terdaftar dan dokumentasi response sesuai dengan struktur baru.
