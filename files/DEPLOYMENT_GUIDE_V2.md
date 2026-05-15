# Deployment Guide - Tencent Cloud Lighthouse
## Asset Hub — Financial Market Price Aggregator

**Target Platform**: Tencent Cloud Lighthouse  
**Access Method**: Browser Console (no SSH required)  
**Deployment Strategy**: Docker Compose  
**Services**: Frontend (Next.js), Backend (Go), Redis, RabbitMQ  

---

## Arsitektur Deployment

```
Internet (Port 80)
        │
        ▼
┌───────────────────────────────────────────┐
│         Docker Container: frontend        │
│         Next.js — node server.js :3000    │
│         (host port 80 → container 3000)   │
└───────────────────────────────────────────┘
        │  internal Docker network (app-network)
        ▼
┌───────────────────────────────────────────┐
│         Docker Container: backend         │
│         Go API Server — :3001             │
└───────────────────────────────────────────┘
        │                   │
        ▼                   ▼
┌──────────────┐   ┌──────────────────────┐
│    redis     │   │      rabbitmq        │
│   :6379      │   │  :5672 / :15672      │
└──────────────┘   └──────────────────────┘
        │
        ▼
┌───────────────────────────────────────────┐
│         Supabase (Cloud — External)       │
│         PostgreSQL + Auth                 │
└───────────────────────────────────────────┘
```

> **Catatan penting**: Nginx host (bawaan Tencent Lighthouse) HARUS dimatikan sebelum deployment karena akan konflik di port 80 dengan container frontend.

---

## Estimasi Total Waktu

| Phase | Deskripsi | Estimasi |
|-------|-----------|----------|
| Phase 0 | Pre-deployment checklist | 5 menit |
| Phase 1 | Server preparation | 15–20 menit |
| Phase 2 | Stop Nginx host & bebaskan port | 5 menit |
| Phase 3 | Setup environment & credentials | 10 menit |
| Phase 4 | Clone repo & build Docker | 15–20 menit |
| Phase 5 | Verifikasi semua service | 10 menit |
| Phase 6 | Final testing | 15–20 menit |
| **Total** | | **~75–90 menit** |

---

## Phase 0: Pre-Deployment Checklist

Pastikan semua item ini sudah siap sebelum mulai:

- [ ] Tencent Cloud Lighthouse instance sudah aktif (min. 2 CPU, 4GB RAM)
- [ ] Public IP instance sudah diketahui
- [ ] Security group sudah membuka port: `80`, `3001`, `5672`, `15672`
- [ ] Repository sudah di-push ke GitHub/GitLab (termasuk `docker-compose.yml`, semua `Dockerfile`)
- [ ] Credentials Supabase sudah disiapkan (URL, service key, JWT secret, anon key)
- [ ] API keys sudah disiapkan (CoinGecko, TwelveData)
- [ ] Sudah tahu public IP server untuk diisi di `frontend/.env.production`

---

## Phase 1: Server Preparation

### 1.1 Akses Browser Console

1. Login ke [Tencent Cloud Console](https://console.cloud.tencent.com/lighthouse)
2. Pilih instance Lighthouse yang akan digunakan
3. Klik tombol **Console** — browser terminal akan terbuka
4. Semua perintah di bawah dijalankan di terminal ini

---

### 1.2 Update System & Install Docker

```bash
# Update package list
apt update && apt upgrade -y

# Install Docker, Docker Compose, dan tools pendukung
apt install -y docker.io docker-compose git curl

# Start dan enable Docker agar auto-start saat reboot
systemctl start docker
systemctl enable docker

# Verifikasi instalasi
docker --version
docker-compose --version
```

**Acceptance**: Output `docker --version` dan `docker-compose --version` muncul tanpa error.

---

### 1.3 Konfigurasi Security Group (Tencent Cloud Console)

Buka tab baru di browser, masuk ke:  
**Lighthouse** → **Instances** → pilih instance → **Security Group** → **Modify Rules**

Tambahkan Inbound Rules berikut:

| Port | Protocol | Source | Keterangan |
|------|----------|--------|------------|
| 80 | TCP | 0.0.0.0/0 | Frontend (HTTP) |
| 3001 | TCP | 0.0.0.0/0 | Backend API |
| 15672 | TCP | 0.0.0.0/0 | RabbitMQ Management UI |

> Port `5672` dan `6379` tidak perlu dibuka ke publik — hanya diakses internal antar container.

---

## Phase 2: Stop Nginx Host & Bebaskan Port 80

> **Ini adalah langkah kritis.** Tencent Lighthouse secara default menginstall dan menjalankan Nginx di host. Jika tidak dimatikan, container frontend tidak bisa bind ke port 80 dan akan gagal start.

### 2.1 Cek Status Nginx

```bash
systemctl status nginx
```

Jika output menunjukkan `active (running)`, lanjut ke langkah berikutnya.

### 2.2 Stop & Disable Nginx Host

```bash
# Stop Nginx
systemctl stop nginx

# Disable agar tidak auto-start saat reboot
systemctl disable nginx
```

### 2.3 Verifikasi Port 80 Sudah Bebas

```bash
# Cek semua port yang sedang digunakan
netstat -tlnp | grep ':80'
```

Pastikan **tidak ada output** yang muncul. Jika masih ada proses lain di port 80:

```bash
# Lihat PID proses yang menggunakan port 80
netstat -tlnp | grep ':80'

# Kill proses tersebut (ganti <PID> dengan angka yang muncul)
kill -9 <PID>
```

### 2.4 Cek Semua Port yang Dibutuhkan Docker

```bash
netstat -tlnp | grep -E ':80|:3001|:5672|:15672|:6379'
```

Semua port harus kosong (tidak ada output) sebelum melanjutkan.

**Acceptance**: Tidak ada proses yang menempati port 80, 3001, 5672, 15672, 6379.

---

## Phase 3: Setup Environment & Credentials

### 3.1 Clone Repository

```bash
cd ~
git clone https://github.com/<your-username>/<your-repo>.git asset-hub
cd asset-hub

# Verifikasi struktur project
ls -la
```

Pastikan file-file berikut ada setelah clone:
```
asset-hub/
├── docker-compose.yml
├── backend/
│   ├── Dockerfile
│   └── .env.production     ← perlu diisi credentials
└── frontend/
    ├── Dockerfile
    └── .env.production     ← perlu diisi server IP
```

---

### 3.2 Isi Credentials Backend

```bash
cd ~/asset-hub
nano backend/.env.production
```

Isi file dengan nilai production yang sebenarnya:

```env
# Supabase
NEXT_PUBLIC_SUPABASE_URL=https://<your-project>.supabase.co
SUPABASE_SERVICE_KEY=<your-service-role-key>
SUPABASE_JWT_SECRET=<your-jwt-secret>

# API Keys
COINGECKO_API_KEY=<your-coingecko-key>
TWELVEDATA_API_KEY=<your-twelvedata-key>

# Infrastructure (Docker service names — jangan diubah)
REDIS_URL=redis://redis:6379
RABBITMQ_URL=amqp://guest:guest@rabbitmq:5672

# Server
PORT=3001
LOG_LEVEL=info
```

Simpan: `Ctrl+O` → `Enter` → `Ctrl+X`

---

### 3.3 Isi Environment Frontend

> **Penting**: `NEXT_PUBLIC_*` di-embed saat build time oleh Next.js. Nilai ini harus sudah benar sebelum `docker-compose up --build` dijalankan.

```bash
nano frontend/.env.production
```

```env
# Ganti <server-ip> dengan public IP Tencent Lighthouse instance kamu
NEXT_PUBLIC_API_URL=http://<server-ip>
NEXT_PUBLIC_SUPABASE_URL=https://<your-project>.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=<your-anon-key>
```

Simpan: `Ctrl+O` → `Enter` → `Ctrl+X`

---

### 3.4 Verifikasi File Environment

```bash
# Pastikan tidak ada placeholder yang tersisa
grep '<' backend/.env.production
grep '<' frontend/.env.production
```

Jika ada output, berarti masih ada nilai yang belum diisi. Kembali ke langkah 3.2 / 3.3.

---

## Phase 4: Build & Deploy Docker Compose

### 4.1 Build Semua Image & Start Services

```bash
cd ~/asset-hub

# Build semua image dan jalankan semua container di background
docker-compose up -d --build
```

Proses ini akan:
1. Build image `backend` dari `./backend/Dockerfile` (Go binary)
2. Build image `frontend` dari `./frontend/Dockerfile` (Next.js standalone)
3. Pull image `redis:7-alpine` dan `rabbitmq:3-management-alpine`
4. Start semua 4 container dalam network `app-network`

> Estimasi waktu build: 10–15 menit (tergantung kecepatan internet server)

---

### 4.2 Monitor Proses Build

```bash
# Lihat log build secara real-time (opsional, jalankan di terminal lain)
docker-compose logs -f
```

Tanda build berhasil:
- `backend` → log menampilkan `Server starting` dengan port `3001`
- `frontend` → log menampilkan `Ready in` atau `Listening on port 3000`
- `redis` → log menampilkan `Ready to accept connections`
- `rabbitmq` → log menampilkan `Server startup complete`

---

## Phase 5: Verifikasi Semua Service

### 5.1 Cek Status Container

```bash
docker-compose ps
```

Expected output — semua service harus `Up`:

```
Name                      Command                  State           Ports
---------------------------------------------------------------------------------
asset-hub-backend    ./main                   Up      0.0.0.0:3001->3001/tcp
asset-hub-frontend   node server.js           Up      0.0.0.0:80->3000/tcp
asset-hub-redis      docker-entrypoint...     Up      0.0.0.0:6379->6379/tcp
asset-hub-rabbitmq   docker-entrypoint...     Up      0.0.0.0:5672->5672/tcp
                                                       0.0.0.0:15672->15672/tcp
```

Jika ada service dengan status `Exit` atau `Restarting`, lihat Phase 7 (Troubleshooting).

---

### 5.2 Test Backend Health

```bash
# Health check endpoint
curl http://localhost:3001/health

# Expected response:
# {"status":"up","database":"connected","redis":"connected"}
```

---

### 5.3 Test Frontend

```bash
curl -I http://localhost

# Expected: HTTP/1.1 200 OK
```

---

### 5.4 Test RabbitMQ Management UI

```bash
curl -I http://localhost:15672

# Expected: HTTP/1.1 200 OK
```

Atau buka di browser: `http://<server-ip>:15672`  
Login: `guest` / `guest`

---

### 5.5 Test Redis

```bash
docker-compose exec redis redis-cli ping

# Expected: PONG
```

---

### 5.6 Test Konektivitas Antar Container

```bash
# Pastikan frontend bisa reach backend via Docker network
docker-compose exec frontend wget -qO- http://backend:3001/health

# Expected: {"status":"up","database":"connected","redis":"connected"}
```

**Acceptance**: Semua 5 test di atas berhasil.

---

## Phase 6: Final Testing (End-to-End)

### 6.1 Test via Browser

Buka `http://<server-ip>` di browser:

- [ ] Halaman login muncul tanpa error
- [ ] Bisa register akun baru
- [ ] Bisa login dengan akun yang dibuat
- [ ] Dashboard menampilkan daftar asset
- [ ] Bisa tambah asset ke watchlist
- [ ] Bisa hapus asset dari watchlist
- [ ] Filter dan sorting berfungsi
- [ ] Tidak ada error di browser console (F12 → Console)

---

### 6.2 Test API Endpoints

```bash
# Test public endpoint — daftar asset
curl http://<server-ip>:3001/api/assets | head -c 500

# Test auth — login
curl -X POST http://<server-ip>:3001/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"<test-email>","password":"<test-password>"}'
```

---

### 6.3 Verifikasi Background Workers

```bash
# Cek scheduler berjalan
docker-compose logs backend | grep -i "scheduler"

# Cek price fetcher aktif
docker-compose logs backend | grep -i "fetch"

# Cek antrian RabbitMQ
docker-compose exec rabbitmq rabbitmqctl list_queues

# Cek data di Redis cache
docker-compose exec redis redis-cli KEYS "*"
```

**Acceptance**: Scheduler aktif, antrian RabbitMQ terbentuk, Redis menyimpan cache harga.

---

## Phase 7: Troubleshooting

### Container langsung Exit setelah start

```bash
# Lihat log error container yang bermasalah
docker-compose logs backend
docker-compose logs frontend
```

Penyebab umum:
- **backend**: credentials di `.env.production` salah atau kosong → cek Phase 3.2
- **frontend**: `NEXT_PUBLIC_API_URL` salah → cek Phase 3.3, lalu rebuild: `docker-compose up -d --build frontend`

---

### Port already in use

```bash
# Cek proses yang masih menempati port
netstat -tlnp | grep ':80'

# Jika Nginx host masih jalan
systemctl stop nginx
systemctl disable nginx
```

---

### Container restart loop

```bash
# Lihat log detail
docker-compose logs --tail=50 <service-name>

# Cek apakah dependencies (redis, rabbitmq) sudah healthy
docker-compose ps
```

---

### Frontend tidak bisa connect ke backend

```bash
# Pastikan keduanya dalam network yang sama
docker network inspect asset-hub_app-network

# Test koneksi dari dalam container frontend
docker-compose exec frontend wget -qO- http://backend:3001/health
```

---

### Rebuild setelah perubahan kode

```bash
cd ~/asset-hub

# Pull perubahan terbaru dari git
git pull

# Rebuild dan restart hanya service yang berubah
docker-compose up -d --build backend
# atau
docker-compose up -d --build frontend
```

---

## Quick Commands Reference

```bash
# Navigasi ke project
cd ~/asset-hub

# Start semua service (tanpa rebuild)
docker-compose up -d

# Start semua service dengan rebuild image
docker-compose up -d --build

# Stop semua service (data volume tetap ada)
docker-compose down

# Stop semua service + hapus volumes (data hilang!)
docker-compose down -v

# Restart satu service
docker-compose restart backend

# Lihat log semua service
docker-compose logs -f

# Lihat log satu service
docker-compose logs -f backend

# Cek status semua container
docker-compose ps

# Masuk ke shell container
docker-compose exec backend sh
docker-compose exec frontend sh

# Update deployment (pull + rebuild)
git pull && docker-compose up -d --build
```

---

## URLs Setelah Deployment

| Service | URL | Keterangan |
|---------|-----|------------|
| Frontend | `http://<server-ip>` | Aplikasi utama |
| Backend API | `http://<server-ip>:3001` | REST API |
| Health Check | `http://<server-ip>:3001/health` | Status service |
| Swagger Docs | `http://<server-ip>:3001/swagger/` | API documentation |
| RabbitMQ UI | `http://<server-ip>:15672` | Message queue monitor (guest/guest) |

---

## Catatan Penting

1. **Nginx host vs container** — Setelah deployment, Nginx host sudah dimatikan permanen. Semua traffic port 80 ditangani oleh container `frontend`. Jangan jalankan `systemctl start nginx` lagi.

2. **`NEXT_PUBLIC_*` adalah build-time variable** — Jika server IP berubah, harus update `frontend/.env.production` dan rebuild: `docker-compose up -d --build frontend`.

3. **Data persistence** — Redis dan RabbitMQ menggunakan Docker volumes (`redis-data`, `rabbitmq-data`). Data tetap ada meski container di-restart. Hanya hilang jika `docker-compose down -v` dijalankan.

4. **`.env.production` tidak di-commit ke git** — File ini berisi credentials sensitif. Harus dibuat manual di server setiap kali clone repository baru (lihat Phase 3).

5. **Backend graceful shutdown** — Backend Go sudah handle `SIGTERM`, sehingga `docker-compose down` akan menunggu request yang sedang berjalan selesai sebelum container berhenti.
