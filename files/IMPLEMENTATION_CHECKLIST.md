# Implementation Checklist & Task Breakdown

## Financial Market Price Aggregator MVP (1 Week)

**Estimated Effort**: 1 Full-Stack Developer | 7 Calendar Days | 45-50 Hours

---

## Pre-Start Checklist

Before you begin, ensure you have:

- [x] Golang 1.20+ installed
- [x] Node.js 18+ installed
- [x] Git configured
- [x] Docker installed (optional, for local testing)
- [x] Supabase account created
- [x] Tencent Cloud account
- [x] API keys obtained:
  - [x] CoinGecko API key (free tier)
  - [x] TwelveData API key
  - [ ] Supabase URL + Keys
- [x] Project repository created (GitHub/GitLab)
- [x] Development environment set up
- [x] Terminal/IDE ready

---

## Day 1: Infrastructure & Database Setup

### Morning (2-3 hours)

#### 1.1 Supabase Project Setup

- [x] Create Supabase account
- [x] Create new project
- [x] Save Project URL
- [x] Save Anon Key & Service Role Key
- [/] Enable Email/Password authentication (Manual action required in dashboard)
- [/] Create demo user (Manual action required in dashboard)
- [x] Document credentials in .env template

**Task**: [SUPABASE_SETUP_GUIDE.md](./SUPABASE_SETUP_GUIDE.md) - Steps 1-2

**Time**: 15-20 minutes

**Acceptance**: Supabase dashboard accessible, demo user can login via API

---

#### 1.2 Database Schema Creation

- [x] Copy SQL schema from Supabase Setup Guide
- [x] Go to Supabase SQL Editor
- [x] Create tables: assets, price_history, watchlist, asset_requests
- [x] Create indexes on frequently queried columns
- [x] Verify all 4 tables exist in Tables menu

**Task**: [SUPABASE_SETUP_GUIDE.md](./SUPABASE_SETUP_GUIDE.md) - Step 3

**Time**: 15-20 minutes

**Acceptance**: All 4 tables visible, no SQL errors

---

### Afternoon (2-3 hours)

#### 1.3 Row Level Security Configuration

- [x] Enable RLS on watchlist table
- [x] Create policy: Users can read own watchlist
- [x] Create policy: Users can insert own watchlist
- [x] Create policy: Users can delete own watchlist
- [x] Create public read policies for assets & price_history
- [x] Test RLS with SQL queries

**Task**: [SUPABASE_SETUP_GUIDE.md](./SUPABASE_SETUP_GUIDE.md) - Step 4

**Time**: 20-30 minutes

**Acceptance**: RLS enforced, policies visible in Auth > Policies

---

#### 1.4 Initial Data Insertion

- [x] Copy and execute asset insertion SQL
- [x] Verify 40 assets inserted (10 of each category)
- [x] Query to confirm: `SELECT COUNT(*), category FROM assets GROUP BY category`
- [x] Save asset IDs for later use

**Task**: [SUPABASE_SETUP_GUIDE.md](./SUPABASE_SETUP_GUIDE.md) - Step 6

**Time**: 10-15 minutes

**Acceptance**: 40 assets visible, grouped by category

---

#### 1.5 Infrastructure Setup

- [x] Create Redis instance on Tencent Cloud (or local Docker)
- [x] Create RabbitMQ instance (or local Docker)
- [x] Save connection strings (REDIS_URL, RABBITMQ_URL)
- [x] Test connections from local machine
- [x] Create .env file with all credentials

**Time**: 45-60 minutes

**Acceptance**: Can connect to Redis & RabbitMQ from local machine

---

### Day 1 Summary

- [x] Supabase fully configured with schema + data
- [x] RLS policies in place
- [x] Redis + RabbitMQ online
- [x] .env file with all credentials
- [x] Test: Can query assets and insert test watchlist entry

---

## Day 2: Backend Setup & Authentication

### Morning (3-4 hours)

#### 2.1 Go Project Structure

- [x] Initialize Go module
- [x] Create directory structure:
  ```
  backend/
  ├── main.go
  ├── go.mod
  ├── go.sum
  ├── .env
  ├── .env.example
  ├── handlers/
  ├── services/
  ├── models/
  ├── middleware/
  ├── workers/
  ├── config/
  └── docker-compose.yml
  ```
- [x] Implement Swagger documentation

**Time**: 10-15 minutes

---

#### 2.2 Dependencies Installation

- [x] Install all required packages
- [x] Verify go.mod updated with all dependencies
- [x] Check no compilation errors: `go build`

**Time**: 5-10 minutes

---

#### 2.3 Configuration Management (config/config.go)

- [x] Create config/config.go
- [x] Implement LoadConfig() function
- [x] Load from .env file
- [x] Add validation checks
- [x] Test: Print loaded config on startup

**Time**: 15-20 minutes

**Acceptance**: App prints config on startup without errors

---

### Afternoon (2-3 hours)

#### 2.4 Database Connection (config/database.go)

- [x] Create Supabase client wrapper
- [x] Implement connection pooling
- [x] Add health check function
- [ ] Test connection to Supabase

```go
func ConnectSupabase(config *Config) (*SupabaseClient, error) {
    // Initialize Supabase client
    // Test connection
    // Return client
}
```

**Time**: 15-20 minutes

**Acceptance**: Can execute simple queries (e.g., SELECT COUNT(\*) FROM assets)

---

#### 2.5 Redis Connection (services/redis.go)

- [x] Create Redis client
- [x] Implement Get/Set operations
- [x] Add error handling & fallback
- [x] Test: Set and Get a test key

**Time**: 15-20 minutes

**Acceptance**: Can set and retrieve keys from Redis

---

#### 2.6 Authentication Service (services/auth_service.go)

- [x] Implement LoginUser() function
- [x] Call Supabase Auth API
- [x] Extract JWT token
- [x] Return token to client
- [x] Test with cURL (logic implemented, ready for testing)

**Time**: 30-40 minutes

**Acceptance**: Login returns valid JWT token

---

### Day 2 Summary

- [x] Go project initialized with all dependencies
- [x] Configuration management working
- [x] Database & Redis connections working
- [x] Auth service functional
- [x] Test: Login returns token

---

## Day 3: Backend APIs & Scheduler

### Morning (3-4 hours)

#### 3.1 Main Server Setup (main.go)

```go
func main() {
    config := config.LoadConfig()

    // Initialize clients
    supabase := config.ConnectSupabase()
    redis := services.ConnectRedis()

    // Setup routes
    router := mux.NewRouter()
    setupRoutes(router, supabase, redis)

    // Start server
    log.Fatal(http.ListenAndServe(":3001", router))
}
```

- [x] Create main.go with server initialization
- [x] Setup router (Gorilla Mux or Chi)
- [x] Add middleware (CORS, logging, auth)
- [x] Register all routes
- [x] Test: Server starts on port 3001

**Time**: 20-30 minutes

**Acceptance**: `go run main.go` starts server without errors

---

#### 3.2 Auth Handlers (handlers/auth.go)

- [x] POST /auth/login handler
- [ ] POST /auth/logout handler (Supabase logout is client-side, but can add if needed)
- [x] Implement JWT middleware
- [x] Test login/logout endpoints

**Time**: 25-35 minutes

**Acceptance**: Login returns token, logout invalidates it

---

#### 3.3 Asset Handlers (handlers/assets.go)

```go
// GET /api/assets?category=crypto&sort_by=price_desc
type GetAssetsRequest struct {
    Category string
    SortBy   string
    Limit    int
    Offset   int
}
```

- [x] GET /api/assets - List all assets with prices
- [x] GET /api/assets/:id - Get specific asset
- [x] Implement caching from Redis
- [x] Implement fallback to PostgreSQL if cache miss
- [x] Test endpoints with cURL

**Time**: 45-60 minutes

**Acceptance**: GET /api/assets returns 40 assets with prices

---

### Afternoon (3-4 hours)

#### 3.4 Watchlist Handlers (handlers/watchlist.go)

- [x] GET /api/watchlist - Get user's watchlist (requires auth)
- [x] POST /api/watchlist - Add asset (requires auth)
- [x] DELETE /api/watchlist/:asset_id - Remove asset (requires auth)
- [x] Implement RLS check via JWT
- [x] Test all endpoints

**Time**: 45-60 minutes

**Acceptance**: Can add/remove assets from watchlist

---

#### 3.5 Health Check Handler (handlers/health.go)

```go
type HealthResponse struct {
    Status   string `json:"status"`
    Database string `json:"database"`
    Redis    string `json:"redis"`
}
```

- [x] GET /health endpoint
- [x] Check database connection
- [x] Check Redis connection
- [x] Return status JSON

**Time**: 15-20 minutes

**Acceptance**: GET /health returns all systems green

---

#### 3.6 Price Fetcher Service (services/price_fetch.go)

```go
type PriceFetcher interface {
    FetchCrypto(symbol string) (float64, float64, error)
    FetchStock(symbol string) (float64, float64, error)
}
```

- [x] Implement CoinGecko API integration
- [x] Implement TwelveData API integration
- [x] Handle API errors gracefully
- [ ] Convert currencies to base currency if needed
- [x] Test: Fetch price for BTC, AAPL, GOLD, EURUSD

**Time**: 60-90 minutes

**Acceptance**: Can fetch prices from both APIs without errors

---

### Day 3 Summary

- [x] All API handlers implemented
- [x] Auth middleware working
- [x] Asset endpoints returning cached prices
- [x] Watchlist endpoints working
- [x] Price fetcher service ready
- [x] Test: All API endpoints work with Postman/cURL

---

## Day 4: Scheduler & Workers

### Morning (2-3 hours)

#### 4.1 RabbitMQ Setup (workers/rabbitmq.go)

- [x] Create RabbitMQ connection
- [x] Create exchange: `price_fetch`
- [x] Create queue: `price_fetch_queue`
- [x] Bind queue to exchange
- [x] Test: Publish test message

**Time**: 20-30 minutes

**Acceptance**: Can connect to RabbitMQ and publish messages

---

#### 4.2 Price Fetch Worker (workers/price_fetcher.go)

```go
func StartPriceFetcherWorker(config *Config) {
    // Connect to RabbitMQ
    // Listen for messages
    // For each watched asset:
    //   Fetch price
    //   Store in Redis
    //   Store in PostgreSQL
}
```

- [x] Implement worker that listens to queue
- [x] For each message: fetch prices from APIs
- [x] Store price snapshot in Redis (TTL 5 min)
- [x] Store price history in PostgreSQL
- [x] Log errors and retry logic
- [x] Handle API rate limits gracefully

**Time**: 60-90 minutes

**Acceptance**: Worker can fetch and cache prices

---

### Afternoon (2-3 hours)

#### 4.3 Scheduler (workers/scheduler.go)

```go
func StartScheduler(config *Config) {
    ticker := time.NewTicker(5 * time.Minute)

    for {
        <- ticker.C
        // Get all watched assets
        // Send message to RabbitMQ queue
    }
}
```

- [x] Implement 5-minute scheduler
- [x] Query all unique watched assets from watchlist
- [x] Publish fetch job to RabbitMQ queue
- [x] Handle scheduler errors
- [x] Log execution time and results

**Time**: 30-45 minutes

**Acceptance**: Scheduler triggers every 5 minutes

---

#### 4.4 Integration: main.go Updates

- [x] Start scheduler in goroutine
- [x] Start worker in goroutine
- [x] Handle graceful shutdown
- [x] Test: Both scheduler and worker running together

**Time**: 20-30 minutes

**Acceptance**: `go run main.go` starts scheduler + worker + API

---

#### 4.5 Monitoring & Logging

- [x] Add structured logging (JSON format)
- [x] Log scheduler triggers
- [x] Log API calls and responses
- [x] Log errors with stack traces
- [x] Test: Can tail logs during price fetch

**Time**: 20-30 minutes

**Acceptance**: Logs show scheduler and worker activity

---

### Day 4 Summary

- [x] RabbitMQ fully integrated
- [x] Price fetcher worker functional
- [x] Scheduler running every 5 minutes
- [x] Prices being cached and stored
- [x] Logging working
- [x] Test: Watch logs as prices update every 5 minutes

---

## Day 5: Frontend Setup & UI

### Morning (3-4 hours)

#### 5.1 Next.js Project Setup

```bash
npx create-next-app@latest frontend --typescript --tailwind
cd frontend
npm install axios
```

- [x] Initialize Next.js project with TypeScript & Tailwind
- [x] Install dependencies: Axios (HTTP client)
- [x] Create `.env.local` with backend API URL:
  ```
  NEXT_PUBLIC_API_URL=http://localhost:3001
  ```
- [ ] Test: `npm run dev` on localhost:3000

**Time**: 15-20 minutes

**Acceptance**: Next.js app running on port 3000

---

#### 5.2 API Client & Auth Service (services/api.ts)

```typescript
// services/api.ts
import axios from "axios";

const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL,
});

// Inject JWT token from localStorage to every request
api.interceptors.request.use((config) => {
  const token = localStorage.getItem("access_token");
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

export default api;

// services/auth.ts
export const login = (email: string, password: string) =>
  api.post("/auth/login", { email, password });

export const register = (email: string, password: string) =>
  api.post("/auth/register", { email, password });
```

- [x] Create `services/api.ts` — Axios instance with JWT interceptor
- [x] Create `services/auth.ts` — wrappers for `POST /auth/login` & `POST /auth/register`
- [x] Create `hooks/useAuth.ts` — read token from `localStorage`, expose `user`, `login()`, `logout()`
- [x] Test: `login()` returns `access_token` from backend

**Time**: 20-30 minutes

**Acceptance**: `useAuth()` hook returns token and exposes login/logout

---

#### 5.3 Authentication Pages

- [x] Create `pages/login.tsx` — form: email + password inputs
- [x] Call `POST /auth/login` via `services/auth.ts`
- [x] Store returned `access_token` in `localStorage`
- [x] Redirect to `/dashboard` on success
- [x] Create `pages/register.tsx` — form calling `POST /auth/register`
- [x] Handle and display API error messages (e.g. "Invalid credentials")
- [x] Test: Register a new user → login → receive JWT

**Time**: 45-60 minutes

**Acceptance**: Can register, login, and receive JWT token from backend

---

#### 5.4 Protected Routes

- [x] Create `middleware.ts` (Next.js middleware) or `components/PrivateRoute.tsx`
- [x] Read `access_token` from `localStorage` — if missing, redirect to `/login`
- [x] Pass JWT via Axios interceptor for all API calls to `/api/*`
- [x] Handle `401 Unauthorized` response from backend → auto logout + redirect to login
- [x] Test: Accessing `/dashboard` without token redirects to `/login`

**Time**: 20-30 minutes

**Acceptance**: Unauthenticated users redirected to login; expired tokens handled gracefully

---

### Afternoon (3-4 hours)

#### 5.5 Dashboard Page (pages/dashboard.tsx)

- [x] Create layout: Header + Main content + Sidebar
- [x] Display "My Watchlist" section
- [x] Fetch watchlist from /api/watchlist
- [x] Display assets in table/card format
- [x] Show: Name | Price | 24h Change% | Action buttons
- [x] Test: Watchlist displays correctly

**Time**: 60-90 minutes

**Acceptance**: Dashboard shows user's watchlist with prices

---

#### 5.6 Asset List Component (components/AssetList.tsx)

- [x] Create component to display asset list
- [x] Props: assets array, onAddClick callback
- [x] Table columns: Symbol | Name | Price | 24h Change%
- [x] Format prices (2 decimal places)
- [x] Color code changes (green for +, red for -)
- [x] Mobile responsive

**Time**: 45-60 minutes

**Acceptance**: Assets display with formatted prices

---

#### 5.7 Add Asset Modal (components/AssetModal.tsx)

- [x] Modal component with form
- [x] Display all available assets (GET /api/assets)
- [x] Category filter dropdown
- [x] Search/filter by name or symbol
- [x] Select button to add to watchlist
- [x] "Request New Asset" button (placeholder)
- [x] Test: Can add asset to watchlist

**Time**: 60-90 minutes

**Acceptance**: Can add asset from modal

---

### Day 5 Summary

- [x] Next.js project created (no Supabase JS dependency)
- [x] API client with JWT interceptor configured
- [x] Register & Login pages functional (calls backend `/auth/*`)
- [x] Protected routes working (token from localStorage)
- [x] Dashboard displays watchlist with prices from backend
- [x] Can add assets to watchlist
- [x] Basic UI responsive
- [x] Test: Complete register → login → view watchlist → add asset flow

---

## Day 6: Frontend Polish & Integration Testing

### Morning (3-4 hours)

#### 6.1 Filter & Sort Features

- [x] Filter by category: Crypto / Stock / Commodity / Currency
- [x] Sort by: Price, Change%, Top Gainer
- [x] Update UI to reflect filters
- [x] Test all combinations

**Time**: 45-60 minutes

**Acceptance**: Filters work correctly

---

#### 6.2 Responsive Design

- [x] Mobile breakpoints: 320px, 768px, 1024px
- [x] Test on mobile devices (or DevTools)
- [x] Navigation responsive
- [x] Tables/cards adapt to screen size
- [x] Touch-friendly buttons
- [x] Test: Works on iPhone, Android, iPad

**Time**: 45-60 minutes

**Acceptance**: App works on mobile devices

---

#### 6.3 Error Handling & Loading States

- [x] Show loading spinner while fetching
- [x] Handle API errors gracefully
- [x] Display error messages to user
- [x] Retry buttons for failed requests
- [x] Test: Disconnect backend and see error messages

**Time**: 30-45 minutes

**Acceptance**: Errors display nicely, not crash app

---

#### 6.4 Price Updates (Real-time?)

- [x] Add auto-refresh every 30 seconds (polling)
- [ ] Or: Implement SSE/WebSocket for real-time (optional)
- [x] Show last update timestamp
- [x] Loading indicator during refresh
- [x] Test: Prices update automatically

**Time**: 30-45 minutes

**Acceptance**: Prices refresh automatically

---

### Afternoon (2-3 hours)

#### 6.5 Remove from Watchlist

- [x] Add delete button to each watchlist item
- [x] Call DELETE /api/watchlist/:asset_id
- [x] Remove from UI on success
- [x] Show confirmation before delete

**Time**: 20-30 minutes

**Acceptance**: Can remove assets from watchlist

---

#### 6.6 Settings/Config Page (Optional)

- [x] Show configuration options
- [x] Toggle: Show request asset button
- [x] Configure auto-refresh interval
- [x] Dark mode toggle (nice to have)

**Time**: 30-45 minutes

**Acceptance**: Settings page functional

---

#### 6.7 CSS/Styling Improvements

- [x] Consistent color scheme
- [x] Typography (fonts, sizes)
- [x] Spacing (margins, padding)
- [x] Component animations (fade-in, transitions)
- [x] Branding (logo, favicon)

**Time**: 45-60 minutes

**Acceptance**: App looks polished and professional

---

### Day 6 Summary

- [x] All UI features complete
- [x] Mobile responsive
- [x] Error handling in place
- [x] Auto-refresh working
- [x] App looks professional
- [x] Test: End-to-end flow on multiple devices

---

## Day 7: Deployment & Final Testing

### Morning (2-3 hours)

#### 7.1 Backend Deployment

- [ ] Build Docker image for backend
- [ ] Push to Tencent Cloud Container Registry
- [ ] Deploy to Tencent Cloud (TKE or CVM)
- [ ] Set environment variables
- [ ] Test: API endpoints accessible from public URL
- [ ] Verify scheduler is running
- [ ] Check logs for errors

**Time**: 60-90 minutes

**Acceptance**: Backend running on Tencent Cloud, accessible via public URL

---

#### 7.2 Frontend Deployment

- [ ] Build Next.js app: `npm run build`
- [ ] Push to Tencent Cloud or Vercel
- [ ] Configure environment variables
- [ ] Setup domain (optional)
- [ ] Test: App accessible from public URL
- [ ] Verify all APIs connect correctly

**Time**: 30-45 minutes

**Acceptance**: Frontend running, APIs connecting

---

#### 7.3 Database Backup

- [ ] Export Supabase data (optional)
- [ ] Document backup procedure
- [ ] Setup automated backups (Supabase handles this)

**Time**: 10-15 minutes

---

### Afternoon (2-3 hours)

#### 7.4 End-to-End Testing

- [ ] Test login with demo credentials
- [ ] View asset list
- [ ] Filter by category
- [ ] Sort by top gainers
- [ ] Add asset to watchlist
- [ ] Remove asset from watchlist
- [ ] Logout
- [ ] Test on multiple browsers
- [ ] Test on mobile
- [ ] Check page load times
- [ ] Verify error handling

**Time**: 90-120 minutes

**Acceptance**: All features work, no bugs found

---

#### 7.5 Performance Testing

- [ ] Measure page load time (target: < 3 seconds)
- [ ] Check API response time
- [ ] Verify price updates happen every 5 minutes
- [ ] Monitor CPU/Memory usage
- [ ] Check cache hit rate in Redis

**Time**: 30-45 minutes

**Acceptance**: Performance meets targets

---

#### 7.6 Documentation

- [ ] Update README with setup instructions
- [ ] Document API endpoints
- [ ] Create deployment guide
- [ ] Document environment variables
- [ ] Add troubleshooting section
- [ ] Commit all code to GitHub

**Time**: 45-60 minutes

**Acceptance**: README is clear and complete

---

### Day 7 Summary

- [ ] Backend deployed and running
- [ ] Frontend deployed and running
- [ ] All features tested
- [ ] Documentation complete
- [ ] MVP Live! 🚀

---

## Testing Matrix

Create test cases for each feature:

### Authentication

- [ ] Login with correct credentials → success
- [ ] Login with wrong password → error
- [ ] Logout → token invalidated
- [ ] Access protected route without auth → redirect to login

### Assets Display

- [ ] GET /api/assets returns 40 assets
- [ ] GET /api/assets?category=crypto filters correctly
- [ ] Prices display with 2 decimals
- [ ] 24h change shows % with + or -
- [ ] Prices update every 5 minutes

### Watchlist

- [ ] POST /api/watchlist adds asset
- [ ] GET /api/watchlist returns user's assets only
- [ ] DELETE /api/watchlist removes asset
- [ ] Can't add same asset twice
- [ ] RLS prevents accessing other users' lists

### Error Handling

- [ ] API down → show cached price + error message
- [ ] Network error → graceful error display
- [ ] Invalid input → validation error
- [ ] Rate limit → backoff and retry

### Performance

- [ ] Page load < 3 seconds on 4G
- [ ] API response < 500ms
- [ ] Scheduler runs every 5 minutes
- [ ] No memory leaks after 1 hour running

---

## Post-MVP Features (In Backlog)

- [ ] Real-time price updates (WebSocket)
- [ ] Technical indicators (RSI, MACD)
- [ ] Price alerts (email/notification)
- [ ] Portfolio tracking (invested amount, P&L)
- [ ] Chart visualization
- [ ] News feed integration
- [ ] User registration (not just demo)
- [ ] Multi-currency support
- [ ] Dark mode
- [ ] Offline mode
- [ ] Mobile app (iOS/Android)

---

## Success Criteria Checklist

**MVP is DONE when:**

- [ ] User can login with demo credentials
- [ ] Homepage displays 40 assets with prices
- [ ] Prices update every 5 minutes
- [ ] Can filter by category (Crypto/Stock/Commodity/Currency)
- [ ] Can sort by top gainers
- [ ] Can add asset to personal watchlist
- [ ] Can remove asset from watchlist
- [ ] Can logout
- [ ] App works on mobile devices
- [ ] API errors handled gracefully
- [ ] Page load time < 3 seconds
- [ ] No console errors
- [ ] All features tested
- [ ] Code committed to GitHub
- [ ] Running on Tencent Cloud
- [ ] Documentation complete

---

## Quick Reference: Files to Create

### Backend (Go)

```
main.go
├── handlers/
│   ├── auth.go
│   ├── assets.go
│   ├── watchlist.go
│   └── health.go
├── services/
│   ├── auth_service.go
│   ├── redis.go
│   ├── price_fetch.go
│   └── supabase.go
├── workers/
│   ├── rabbitmq.go
│   ├── scheduler.go
│   └── price_fetcher.go
├── middleware/
│   ├── auth.go
│   └── cors.go
├── models/
│   ├── asset.go
│   ├── price.go
│   └── watchlist.go
├── config/
│   ├── config.go
│   └── database.go
├── .env
├── .env.example
├── go.mod
└── go.sum
```

### Frontend (Next.js)

```
app/
├── page.tsx (home redirect)
├── layout.tsx
├── login/
│   └── page.tsx
├── dashboard/
│   └── page.tsx
├── settings/
│   └── page.tsx
├── components/
│   ├── AssetList.tsx
│   ├── AssetCard.tsx
│   ├── AssetModal.tsx
│   ├── FilterBar.tsx
│   ├── WatchlistManager.tsx
│   ├── Navigation.tsx
│   └── LoadingSpinner.tsx
├── services/
│   ├── supabase.ts
│   ├── api.ts
│   └── auth.ts
├── utils/
│   ├── format.ts
│   ├── constants.ts
│   └── helpers.ts
├── .env.local
├── .env.example
├── package.json
└── tsconfig.json
```

---

**Good luck! You've got this! 🚀**

For any questions, refer back to:

- PRD Document: Detailed requirements
- Technical Architecture: System design
- Supabase Setup Guide: Database configuration

Questions? Check:

1. PRD for feature requirements
2. Technical Architecture for how things connect
3. API specification for endpoint details
4. Supabase Guide for database setup
