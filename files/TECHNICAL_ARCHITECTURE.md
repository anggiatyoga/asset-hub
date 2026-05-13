# Technical Architecture & System Flow

## Financial Market Price Aggregator MVP

---

## 1. High-Level System Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        END USER (Browser)                       │
│                                                                 │
│  Device Types:                                                  │
│  • Desktop (Chrome, Firefox)                                    │
│  • Mobile (iOS Safari, Android Chrome)                          │
└──────────────────────────────┬──────────────────────────────────┘
                               │
                    ┌──────────▼───────────┐
                    │   NEXT.JS FRONTEND   │
                    │   (Client-Side)      │
                    │  ────────────────    │
                    │  • Auth UI           │
                    │  • Asset List        │
                    │  • Watchlist Mgmt    │
                    │  • Filters/Sort      │
                    │  • Mobile Responsive │
                    └──────────────┬───────┘
                                   │ HTTPS
                                   │
                    ┌──────────────▼────────────────┐
                    │   GOLANG REST API BACKEND     │
                    │   (Port 3001)                 │
                    │  ──────────────────────────   │
                    │  • Auth Endpoints             │
                    │  • Asset Endpoints (GET)      │
                    │  • Watchlist Endpoints        │
                    │  • Health Check               │
                    └──────────────┬────────┬───────┘
                                   │        │
                    ┌──────────────┘        └─────────────┐
                    │                                     │
        ┌───────────▼──────────┐            ┌─────────────▼──────┐
        │   REDIS CACHE        │            │  SUPABASE POSTGRES │
        │   (In-Memory)        │            │   (Database)       │
        │  ────────────────    │            │  ───────────────── │
        │  • Price Snapshots   │            │  • Users (Auth)    │
        │    (5-min TTL)       │            │  • Assets Table    │
        │  • Session Store     │            │  • Price History   │
        │  • Rate Limiting     │            │  • Watchlist       │
        │                      │            │  • Asset Requests  │
        └──────────┬───────────┘            └────────────────────┘
                   │
        ┌──────────▼──────────┐
        │   RABBITMQ QUEUE     │
        │   (Message Broker)   │
        │  ────────────────    │
        │  • price_fetch_queue │
        │  • Scheduled jobs    │
        │  • Worker pool       │
        └──────────┬───────────┘
                   │
        ┌──────────▼──────────────────┐
        │  PRICE FETCH WORKER         │
        │  (Golang Scheduled Task)    │
        │  ────────────────────────── │
        │  Runs every 5 minutes:      │
        │  1. Read watchlist assets   │
        │  2. Fetch from APIs         │
        │  3. Store in Redis          │
        │  4. Store in PostgreSQL     │
        └──────────┬──────────────────┘
                   │
        ┌──────────┴─────────────┬──────────────┐
        │                        │              │
 ┌──────▼───────┐      ┌──────────▼───────┐     │
 │  COINGECKO   │      │  TWELVEDATA API  │     │
 │   API        │      │                  │     │
 │ ──────────   │      │ ──────────────── │     │
 │ • 10k/month  │      │ • 800/day        │     │
 │ • Crypto     │      │ • Stock/Commodity│     │
 │ • Free tier  │      │   /Currency      │     │
 └──────────────┘      └──────────────────┘     │
                                                │
                                    (Fallback)  │
                                    Last cache──┘
```

---

## 2. Data Flow Sequence

### 2.1 User Login Flow

```
User              Frontend              Backend              Supabase
│                   │                     │                       │
├─ Enter creds ────>│                     │                       │
│                   │                     │                       │
│                   ├─ POST /auth/login ─>│                       │
│                   │                     │                       │
│                   │                     ├─ Verify password ────>│
│                   │                     │<─ Return JWT token ───│
│                   │                     │                       │
│                   │<─ Return token ─────│                       │
│                   │                     │                       │
├─ Store JWT ───────│                     │                       │
│                   │                     │                       │
│ (Token now used   │                     │                       │
│  in all requests) │                     │                       │
```

### 2.2 Display Asset List Flow

```
User              Frontend              Backend              Redis            PostgreSQL
│                   │                     │                    │                 │
├─ Visit Home ─────>│                     │                    │                 │
│                   │                     │                    │                 │
│                   ├─ GET /api/assets ──>│                    │                 │
│                   │                     │                    │                 │
│                   │                     ├─ Check Redis ─────>│                 │
│                   │                     │<─ Return prices ───│                 │
│                   │                     │  (or empty)        │                 │
│                   │                     │                    │                 │
│                   │                     │ If MISS:           │                 │
│                   │                     ├─────────────── Query latest ────────>│
│                   │                     │<────────────── Price data ───────────│
│                   │                     │                    │                 │
│                   │<─ JSON response ────│                    │                 │
│                   │                     │                    │                 │
│<─ Render list ────│                     │                    │                 │
│  with prices      │                     │                    │                 │
│                   │                     │                    │                 │
```

### 2.3 Price Fetch Scheduler Flow (Every 5 Minutes)

```
RabbitMQ            Golang Worker       CoinGecko/          Redis              PostgreSQL
Queue               Consumer            TwelveData
│                      │                  API                  │                 │
│                      │                     │                 │                 │
├─ Trigger ───────────>│ Wake up             │                 │                 │
│  price_fetch         │                     │                 │                 │
│  message             │                     │                 │                 │
│                      │                     │                 │                 │
│                      ├─ Get watched ──────────────────────────────────────────>│
│                      │  assets from DB     │                 │                 │
│                      │<───────────────────────────────────────────────────────>│
│                      │                     │                 │                 │
│                      ├─ For each asset:    │                 │                 │
│                      │  Call API ─────────>│                 │                 │
│                      │<────────────── Price│                 │                 │
│                      │                     │                 │                 │
│                      ├─ Store in Redis ─────────────────────>│                 │
│                      │  (TTL: 5 min)       │                 │                 │
│                      │                     │                 │                 │
│                      ├─ Save to History ──────────────────────────────────────>│
│                      │  (PostgreSQL)       │                 │                 │
│                      │                     │                 │                 │
│                      │ (Repeat for all)    │                 │                 │
│                      │                     │                 │                 │
│<─ Done ──────────────│                     │                 │                 │
│  (Mark ACK)          │                     │                 │                 │
```

### 2.4 Add Asset to Watchlist Flow

```
User              Frontend              Backend              Supabase
│                   │                     │                        │
├─ Click add ──────>│                     │                        │
│  asset modal      │                     │                        │
│                   │                     │                        │
├─ Select asset ───>│                     │                        │
│                   │                     │                        │
│                   ├─ POST /watchlist ──>│                        │
│                   │   {asset_id}        │                        │
│                   │                     │                        │
│                   │                     ├─ Check RLS auth ──────>│
│                   │                     │  (user_id match)       │
│                   │                     │<─ OK ──────────────────│
│                   │                     │                        │
│                   │                     ├─ INSERT watchlist ────>│
│                   │                     │<─ Confirm ─────────────│
│                   │                     │                        │
│                   │<─ Success response ─│                        │
│                   │                     │                        │
├─ Refresh list ───>│                     │                        │
│                   │                     │                        │
│                   ├─ GET /watchlist ───>│                        │
│                   │   (new data)        │                        │
│                   │                     │                        │
│                   │<─ Return items ─────│                        │
│                   │                     │                        │
│<─ Show in list ───│                     │                        │
│  (new asset)      │                     │                        │
```

---

## 3. Component Architecture

### 3.1 Frontend (Next.js)

```
┌─────────────────────────────────────────────┐
│          Next.js App (React)                │
├─────────────────────────────────────────────┤
│                                             │
│  Pages/                                     │
│  ├── login.tsx         [Auth Page]          │
│  ├── dashboard.tsx     [Main Dashboard]     │
│  ├── _app.tsx          [App Wrapper]        │
│  └── api/auth/[...].ts [Auth API routes]    │
│                                             │
│  Components/                                │
│  ├── AssetList.tsx                          │
│  ├── AssetCard.tsx                          │
│  ├── AssetModal.tsx                         │
│  ├── FilterBar.tsx                          │
│  ├── WatchlistManager.tsx                   │
│  └── Navigation.tsx                         │
│                                             │
│  Services/                                  │
│  ├── api.ts            [API calls]          │
│  ├── supabase.ts       [Supabase client]    │
│  └── auth.ts           [Auth logic]         │
│                                             │
│  Styles/                                    │
│  ├── globals.css                            │
│  └── *.module.css      [Responsive]         │
│                                             │
│  Utils/                                     │
│  ├── format.ts         [Price formatting]   │
│  └── constants.ts      [Config/constants]   │
│                                             │
└─────────────────────────────────────────────┘
```

### 3.2 Backend (Go)

```
┌─────────────────────────────────────────────┐
│        Go REST API Server                   │
├─────────────────────────────────────────────┤
│                                             │
│  main.go                                    │
│  ├── Initialize server                      │
│  ├── Setup routes                           │
│  └── Start on port 3001                     │
│                                             │
│  handlers/                                  │
│  ├── auth.go           [Login/Logout]       │
│  ├── assets.go         [GET assets]         │
│  ├── watchlist.go      [Watchlist CRUD]     │
│  └── health.go         [Health check]       │
│                                             │
│  services/                                  │
│  ├── supabase.go       [DB operations]      │
│  ├── redis.go          [Cache ops]          │
│  ├── price_fetch.go    [API integration]    │
│  └── auth_service.go   [Auth logic]         │
│                                             │
│  workers/                                   │
│  ├── price_fetcher.go  [Scheduler worker]   │
│  └── rabbitmq.go       [Queue consumer]     │
│                                             │
│  models/                                    │
│  ├── asset.go                               │
│  ├── price.go                               │
│  ├── watchlist.go                           │
│  └── user.go                                │
│                                             │
│  middleware/                                │
│  ├── auth.go           [JWT verification]   │
│  ├── cors.go           [CORS headers]       │
│  └── logging.go        [Request logs]       │
│                                             │
│  config/                                    │
│  ├── config.go         [Load .env]          │
│  └── database.go       [DB connections]     │
│                                             │
└─────────────────────────────────────────────┘
```

---

## 4. Database Schema

### 4.1 Relationships

```
┌──────────────┐
│   Users      │ (via Supabase Auth)
│──────────────│
│ id (UUID) PK │
│ email        │
│ password     │
│ created_at   │
└──────┬───────┘
       │ 1:N
       │
       ├─────────────────────────┐
       │                         │
       │        ┌────────────────┴───────────┐
       │        │                            │
       ▼        ▼                            ▼
    ┌──────────────────┐         ┌──────────────────────┐
    │   Watchlist      │         │   Asset Requests     │
    │──────────────────│         │──────────────────────│
    │ id (UUID) PK     │         │ id (UUID) PK         │
    │ user_id FK       │         │ user_id FK           │
    │ asset_id FK      │         │ symbol               │
    │ created_at       │         │ category             │
    └────────┬─────────┘         │ status               │
             │                   │ created_at           │
             │ N:1               └──────────────────────┘
             │
             └────────────────────────┐
                                      ▼
                           ┌──────────────────┐
                           │   Assets         │
                           │──────────────────│
                           │ id (UUID) PK     │
                           │ symbol (UNIQUE)  │
                           │ name             │
                           │ category         │
                           │ api_source       │
                           │ created_at       │
                           └────────┬─────────┘
                                    │ 1:N
                                    │
                                    ▼
                           ┌──────────────────────┐
                           │   Price History      │
                           │──────────────────────│
                           │ id (UUID) PK         │
                           │ asset_id FK          │
                           │ price (DECIMAL)      │
                           │ change_24h           │
                           │ timestamp (indexed)  │
                           └──────────────────────┘
```

### 4.2 Table Details

**Assets Table:**

- Stores reference data for all available assets
- 40 pre-loaded rows (10 of each category)
- Updated dynamically from external APIs (post-MVP enhancement)
- Used to populate "available assets" list for user selection

**Price History Table:**

- Records every price update from scheduler
- 1 month retention (older records should be archived/deleted)
- Indexed by timestamp for fast range queries
- Used for historical analysis (post-MVP feature)

**Watchlist Table:**

- User-specific asset selections
- RLS prevents users from seeing other users' lists
- Used to fetch prices for authenticated user

**Asset Requests Table:**

- Placeholder for feature request system
- Enables users to request new assets (post-MVP)
- Approval workflow: pending → approved/rejected

---

## 5. API Endpoints Specification

### 5.1 Authentication Endpoints

**POST /auth/login**

```
Request:
{
  "email": "demo@example.com",
  "password": "demo123"
}

Response (200):
{
  "access_token": "eyJhbGc...",
  "user": {
    "id": "uuid",
    "email": "demo@example.com"
  }
}

Response (401):
{
  "error": "Invalid credentials"
}
```

**POST /auth/logout**

```
Request Headers:
Authorization: Bearer {access_token}

Response (200):
{ "message": "Logged out successfully" }
```

### 5.2 Asset Endpoints

**GET /api/assets**

```
Query Parameters:
- category (optional): crypto|stock|commodity|currency
- sort_by (optional): price_asc|price_desc|change_asc|change_desc|top_gainer
- limit (optional): default 20
- offset (optional): default 0

Response (200):
{
  "data": [
    {
      "id": "uuid",
      "symbol": "BTC",
      "name": "Bitcoin",
      "category": "crypto",
      "price": 45250.50,
      "change_24h": 2.5,
      "last_updated": "2024-01-01T12:00:00Z"
    }
    // ... more assets
  ],
  "total": 40
}

Response (500):
{
  "error": "Failed to fetch assets",
  "details": "Redis connection error"
}
```

**GET /api/assets/:id**

```
Response (200):
{
  "id": "uuid",
  "symbol": "BTC",
  "name": "Bitcoin",
  "category": "crypto",
  "api_source": "coingecko",
  "price": 45250.50,
  "change_24h": 2.5,
  "last_updated": "2024-01-01T12:00:00Z",
  "price_history": [
    { "price": 45100, "timestamp": "2024-01-01T11:55:00Z" },
    { "price": 45200, "timestamp": "2024-01-01T12:00:00Z" }
  ]
}
```

### 5.3 Watchlist Endpoints

**GET /api/watchlist**

```
Request Headers:
Authorization: Bearer {access_token}

Response (200):
{
  "data": [
    {
      "id": "watchlist-uuid",
      "asset": {
        "id": "asset-uuid",
        "symbol": "BTC",
        "name": "Bitcoin",
        "price": 45250.50,
        "change_24h": 2.5
      },
      "added_at": "2024-01-01T10:00:00Z"
    }
  ]
}

Response (401):
{ "error": "Unauthorized" }
```

**POST /api/watchlist**

```
Request Headers:
Authorization: Bearer {access_token}

Request Body:
{
  "asset_id": "uuid"
}

Response (201):
{
  "id": "watchlist-uuid",
  "asset_id": "uuid",
  "created_at": "2024-01-01T12:00:00Z"
}

Response (409):
{
  "error": "Asset already in watchlist"
}
```

**DELETE /api/watchlist/:asset_id**

```
Request Headers:
Authorization: Bearer {access_token}

Response (200):
{ "message": "Removed from watchlist" }

Response (404):
{ "error": "Not in watchlist" }
```

---

## 6. Redis Cache Schema

### Key Naming Convention

```
price:{symbol}:{timestamp}  -> DECIMAL (latest price)
price_meta:{symbol}        -> JSON (metadata: last_updated, source)
assets_list                -> SET (all available symbol keys)
```

### Example Redis Keys

```
price:BTC                  -> "45250.50"
price_meta:BTC             -> {
                              "last_updated": "2024-01-01T12:00:00Z",
                              "change_24h": 2.5,
                              "source": "coingecko"
                            }

price:AAPL                 -> "185.25"
price_meta:AAPL            -> {
                              "last_updated": "2024-01-01T12:00:00Z",
                              "change_24h": 1.2,
                              "source": "twelvedata"
                            }

session:{token_hash}       -> {
                              "user_id": "uuid",
                              "email": "demo@example.com"
                            }
```

### TTL Strategy

- Price data: 5 minutes (auto-refresh on fetch)
- Session data: 24 hours
- Cache eviction: LRU (Least Recently Used)

---

## 7. Error Handling Flow

```
┌─────────────────┐
│  API Request    │
└────────┬────────┘
         │
         ▼
    ┌──────────────┐
    │ Try-Catch?   │
    └──────┬───────┘
           │
    ┌──────▼──────────────┐
    │ Check Redis first   │
    └──────┬──────────────┘
           │
    ┌──────▼──────────┐
    │ Cache hit? YES  │─► Return cached data
    │        NO       │
    └──────┬──────────┘
           │
    ┌──────▼──────────────┐
    │ Query PostgreSQL    │
    └──────┬──────────────┘
           │
    ┌──────▼──────────────┐
    │ Found? YES          │─► Return + cache
    │        NO           │
    └──────┬──────────────┘
           │
    ┌──────▼──────────────┐
    │ Return error with   │
    │ last cached price + │
    │ error message       │
    └─────────────────────┘
```

---

## 8. Security Architecture

### 8.1 Authentication Layer

```
Request ──> JWT Verification ──> Extract user_id ──> Pass to handler
            (via middleware)

JWT Format: Bearer {token}
Token Source: Supabase (signed with JWT secret)
Token Usage: Every API request (except /assets which is public)
```

### 8.2 Authorization Layer (RLS)

```
Watchlist Access ──> Check: auth.uid() == watchlist.user_id
Assets Access    ──> Public read (RLS not needed)
Price History    ──> Public read
```

### 8.3 API Rate Limiting

```
Per IP address:
- 1000 requests per hour (GET /api/assets)
- 100 requests per hour (POST /api/watchlist)

Via Redis:
- Track request count per IP
- Reject if exceeded limit
```

---

## 9. Deployment Architecture

```
Developer Laptop
     ├── Code (Git)
     └── Push to GitHub
           │
           ▼
    GitHub Repository
           │
           ├─► Pull to Tencent Cloud
           │
           ▼
    Tencent Cloud
    ├── Container Registry
    │   ├── backend-image:latest
    │   └── frontend-image:latest
    │
    ├── Kubernetes (TKE) or CVM
    │   ├── Pod 1: Go Backend + RabbitMQ Consumer
    │   └── Pod 2: Next.js Frontend
    │
    ├── Database
    │   ├── Supabase PostgreSQL (managed)
    │   ├── Redis Cache
    │   └── RabbitMQ Broker
    │
    └── CDN/LB
        └── Serves frontend + proxies backend

DNS:
api.yourdomain.com  ──> Backend URL
app.yourdomain.com  ──> Frontend URL
```

---

## 10. Monitoring & Logging

### Metrics to Track

```
Backend:
- Request latency (API response time)
- Error rate (4xx, 5xx responses)
- Cache hit/miss ratio
- Database query time
- Queue depth (RabbitMQ)

Frontend:
- Page load time
- Time to Interactive (TTI)
- Error logs
- User actions

Infrastructure:
- CPU/Memory usage
- Network bandwidth
- Disk storage (PostgreSQL)
- Uptime
```

### Logging Strategy

```
Format: JSON (easy to parse)
Levels: DEBUG, INFO, WARN, ERROR
Destinations:
- Local file (development)
- CloudWatch/Tencent Cloud Logs (production)
- Sentry (error tracking)
```

---

## Configuration Management

### Environment Variables

**Frontend (.env.local)**

```
NEXT_PUBLIC_SUPABASE_URL=https://xxxxx.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=eyJhbGc...
NEXT_PUBLIC_API_URL=http://localhost:3001
NEXT_PUBLIC_SHOW_REQUEST_ASSET_BUTTON=false
```

**Backend (.env)**

```
SUPABASE_URL=https://xxxxx.supabase.co
SUPABASE_ANON_KEY=eyJhbGc...
SUPABASE_SERVICE_KEY=eyJhbGc...
REDIS_URL=redis://localhost:6379
RABBITMQ_URL=amqp://guest:guest@localhost:5672/
COINGECKO_API_KEY=xxxx (if using paid tier)
TWELVEDATA_API_KEY=xxxx
PORT=3001
ENVIRONMENT=development
```

---

**End of Technical Architecture Document**

For implementation details, refer to:

- PRD Document: Functional Requirements section
- Supabase Setup Guide: Database initialization
- Implementation Checklist: Day-by-day tasks
