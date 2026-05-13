# Implementation Checklist & Task Breakdown
## Financial Market Price Aggregator MVP (1 Week)

**Estimated Effort**: 1 Full-Stack Developer | 7 Calendar Days | 45-50 Hours

---

## Pre-Start Checklist

Before you begin, ensure you have:

- [ ] Golang 1.20+ installed
- [ ] Node.js 18+ installed
- [ ] Git configured
- [ ] Docker installed (optional, for local testing)
- [ ] Supabase account created
- [ ] Tencent Cloud account
- [ ] API keys obtained:
  - [ ] CoinGecko API key (free tier)
  - [ ] TwelveData API key
  - [ ] Supabase URL + Keys
- [ ] Project repository created (GitHub/GitLab)
- [ ] Development environment set up
- [ ] Terminal/IDE ready

---

## Day 1: Infrastructure & Database Setup

### Morning (2-3 hours)

#### 1.1 Supabase Project Setup
- [ ] Create Supabase account
- [ ] Create new project
- [ ] Save Project URL
- [ ] Save Anon Key & Service Role Key
- [ ] Enable Email/Password authentication
- [ ] Create demo user (demo@example.com / demo123)
- [ ] Document credentials in .env template

**Task**: [SUPABASE_SETUP_GUIDE.md](./SUPABASE_SETUP_GUIDE.md) - Steps 1-2

**Time**: 15-20 minutes

**Acceptance**: Supabase dashboard accessible, demo user can login via API

---

#### 1.2 Database Schema Creation
- [ ] Copy SQL schema from Supabase Setup Guide
- [ ] Go to Supabase SQL Editor
- [ ] Create tables: assets, price_history, watchlist, asset_requests
- [ ] Create indexes on frequently queried columns
- [ ] Verify all 4 tables exist in Tables menu

**Task**: [SUPABASE_SETUP_GUIDE.md](./SUPABASE_SETUP_GUIDE.md) - Step 3

**Time**: 15-20 minutes

**Acceptance**: All 4 tables visible, no SQL errors

---

### Afternoon (2-3 hours)

#### 1.3 Row Level Security Configuration
- [ ] Enable RLS on watchlist table
- [ ] Create policy: Users can read own watchlist
- [ ] Create policy: Users can insert own watchlist
- [ ] Create policy: Users can delete own watchlist
- [ ] Create public read policies for assets & price_history
- [ ] Test RLS with SQL queries

**Task**: [SUPABASE_SETUP_GUIDE.md](./SUPABASE_SETUP_GUIDE.md) - Step 4

**Time**: 20-30 minutes

**Acceptance**: RLS enforced, policies visible in Auth > Policies

---

#### 1.4 Initial Data Insertion
- [ ] Copy and execute asset insertion SQL
- [ ] Verify 40 assets inserted (10 of each category)
- [ ] Query to confirm: `SELECT COUNT(*), category FROM assets GROUP BY category`
- [ ] Save asset IDs for later use

**Task**: [SUPABASE_SETUP_GUIDE.md](./SUPABASE_SETUP_GUIDE.md) - Step 6

**Time**: 10-15 minutes

**Acceptance**: 40 assets visible, grouped by category

---

#### 1.5 Infrastructure Setup
- [ ] Create Redis instance on Tencent Cloud (or local Docker)
- [ ] Create RabbitMQ instance (or local Docker)
- [ ] Save connection strings (REDIS_URL, RABBITMQ_URL)
- [ ] Test connections from local machine
- [ ] Create .env file with all credentials

**Time**: 45-60 minutes

**Acceptance**: Can connect to Redis & RabbitMQ from local machine

---

### Day 1 Summary
- [ ] Supabase fully configured with schema + data
- [ ] RLS policies in place
- [ ] Redis + RabbitMQ online
- [ ] .env file with all credentials
- [ ] Test: Can query assets and insert test watchlist entry

---

## Day 2: Backend Setup & Authentication

### Morning (3-4 hours)

#### 2.1 Go Project Structure
```bash
mkdir -p financial-price-aggregator/backend
cd backend
go mod init github.com/yourusername/financial-price-aggregator
```

- [ ] Initialize Go module
- [ ] Create directory structure:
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

**Time**: 10-15 minutes

---

#### 2.2 Dependencies Installation
```bash
go get github.com/supabase/supabase-go
go get github.com/redis/go-redis/v9
go get github.com/rabbitmq/amqp091-go
go get github.com/gorilla/mux
go get github.com/golang-jwt/jwt/v4
go get github.com/joho/godotenv
```

- [ ] Install all required packages
- [ ] Verify go.mod updated with all dependencies
- [ ] Check no compilation errors: `go build`

**Time**: 5-10 minutes

---

#### 2.3 Configuration Management (config/config.go)
```go
type Config struct {
    SupabaseURL     string
    SupabaseKey     string
    RedisURL        string
    RabbitMQURL     string
    CoingeckoKey    string
    TwelveDataKey   string
    Port            string
    JWTSecret       string
}
```

- [ ] Create config/config.go
- [ ] Implement LoadConfig() function
- [ ] Load from .env file
- [ ] Add validation checks
- [ ] Test: Print loaded config on startup

**Time**: 15-20 minutes

**Acceptance**: App prints config on startup without errors

---

### Afternoon (2-3 hours)

#### 2.4 Database Connection (config/database.go)
- [ ] Create Supabase client wrapper
- [ ] Implement connection pooling
- [ ] Add health check function
- [ ] Test connection to Supabase

```go
func ConnectSupabase(config *Config) (*SupabaseClient, error) {
    // Initialize Supabase client
    // Test connection
    // Return client
}
```

**Time**: 15-20 minutes

**Acceptance**: Can execute simple queries (e.g., SELECT COUNT(*) FROM assets)

---

#### 2.5 Redis Connection (services/redis.go)
- [ ] Create Redis client
- [ ] Implement Get/Set operations
- [ ] Add error handling & fallback
- [ ] Test: Set and Get a test key

**Time**: 15-20 minutes

**Acceptance**: Can set and retrieve keys from Redis

---

#### 2.6 Authentication Service (services/auth_service.go)
```go
type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type LoginResponse struct {
    Token string `json:"access_token"`
    User  User   `json:"user"`
}
```

- [ ] Implement LoginUser() function
- [ ] Call Supabase Auth API
- [ ] Extract JWT token
- [ ] Return token to client
- [ ] Test with cURL:
  ```bash
  curl -X POST http://localhost:3001/auth/login \
    -H "Content-Type: application/json" \
    -d '{"email":"demo@example.com","password":"demo123"}'
  ```

**Time**: 30-40 minutes

**Acceptance**: Login returns valid JWT token

---

### Day 2 Summary
- [ ] Go project initialized with all dependencies
- [ ] Configuration management working
- [ ] Database & Redis connections working
- [ ] Auth service functional
- [ ] Test: Login returns token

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

- [ ] Create main.go with server initialization
- [ ] Setup router (Gorilla Mux or Chi)
- [ ] Add middleware (CORS, logging, auth)
- [ ] Register all routes
- [ ] Test: Server starts on port 3001

**Time**: 20-30 minutes

**Acceptance**: `go run main.go` starts server without errors

---

#### 3.2 Auth Handlers (handlers/auth.go)
- [ ] POST /auth/login handler
- [ ] POST /auth/logout handler
- [ ] Implement JWT middleware
- [ ] Test login/logout endpoints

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

- [ ] GET /api/assets - List all assets with prices
- [ ] GET /api/assets/:id - Get specific asset
- [ ] Implement caching from Redis
- [ ] Implement fallback to PostgreSQL if cache miss
- [ ] Test endpoints with cURL

**Time**: 45-60 minutes

**Acceptance**: GET /api/assets returns 40 assets with prices

---

### Afternoon (3-4 hours)

#### 3.4 Watchlist Handlers (handlers/watchlist.go)
- [ ] GET /api/watchlist - Get user's watchlist (requires auth)
- [ ] POST /api/watchlist - Add asset (requires auth)
- [ ] DELETE /api/watchlist/:asset_id - Remove asset (requires auth)
- [ ] Implement RLS check via JWT
- [ ] Test all endpoints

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

- [ ] GET /health endpoint
- [ ] Check database connection
- [ ] Check Redis connection
- [ ] Return status JSON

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

- [ ] Implement CoinGecko API integration
- [ ] Implement TwelveData API integration
- [ ] Handle API errors gracefully
- [ ] Convert currencies to base currency if needed
- [ ] Test: Fetch price for BTC, AAPL, GOLD, EURUSD

**Time**: 60-90 minutes

**Acceptance**: Can fetch prices from both APIs without errors

---

### Day 3 Summary
- [ ] All API handlers implemented
- [ ] Auth middleware working
- [ ] Asset endpoints returning cached prices
- [ ] Watchlist endpoints working
- [ ] Price fetcher service ready
- [ ] Test: All API endpoints work with Postman/cURL

---

## Day 4: Scheduler & Workers

### Morning (2-3 hours)

#### 4.1 RabbitMQ Setup (workers/rabbitmq.go)
- [ ] Create RabbitMQ connection
- [ ] Create exchange: `price_fetch`
- [ ] Create queue: `price_fetch_queue`
- [ ] Bind queue to exchange
- [ ] Test: Publish test message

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

- [ ] Implement worker that listens to queue
- [ ] For each message: fetch prices from APIs
- [ ] Store price snapshot in Redis (TTL 5 min)
- [ ] Store price history in PostgreSQL
- [ ] Log errors and retry logic
- [ ] Handle API rate limits gracefully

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

- [ ] Implement 5-minute scheduler
- [ ] Query all unique watched assets from watchlist
- [ ] Publish fetch job to RabbitMQ queue
- [ ] Handle scheduler errors
- [ ] Log execution time and results

**Time**: 30-45 minutes

**Acceptance**: Scheduler triggers every 5 minutes

---

#### 4.4 Integration: main.go Updates
- [ ] Start scheduler in goroutine
- [ ] Start worker in goroutine
- [ ] Handle graceful shutdown
- [ ] Test: Both scheduler and worker running together

**Time**: 20-30 minutes

**Acceptance**: `go run main.go` starts scheduler + worker + API

---

#### 4.5 Monitoring & Logging
- [ ] Add structured logging (JSON format)
- [ ] Log scheduler triggers
- [ ] Log API calls and responses
- [ ] Log errors with stack traces
- [ ] Test: Can tail logs during price fetch

**Time**: 20-30 minutes

**Acceptance**: Logs show scheduler and worker activity

---

### Day 4 Summary
- [ ] RabbitMQ fully integrated
- [ ] Price fetcher worker functional
- [ ] Scheduler running every 5 minutes
- [ ] Prices being cached and stored
- [ ] Logging working
- [ ] Test: Watch logs as prices update every 5 minutes

---

## Day 5: Frontend Setup & UI

### Morning (3-4 hours)

#### 5.1 Next.js Project Setup
```bash
npx create-next-app@latest frontend --typescript --tailwind
cd frontend
npm install @supabase/supabase-js axios
```

- [ ] Initialize Next.js project
- [ ] Install dependencies: Supabase, Axios, UI library
- [ ] Create .env.local with Supabase credentials
- [ ] Test: `npm run dev` on localhost:3000

**Time**: 15-20 minutes

**Acceptance**: Next.js app running on port 3000

---

#### 5.2 Supabase Client Setup (services/supabase.ts)
```typescript
import { createClient } from '@supabase/supabase-js'

const supabase = createClient(
  process.env.NEXT_PUBLIC_SUPABASE_URL,
  process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY
)
```

- [ ] Create Supabase client
- [ ] Setup auth context
- [ ] Implement useAuth hook
- [ ] Test: Can call Supabase from components

**Time**: 15-20 minutes

**Acceptance**: useAuth() hook returns user data

---

#### 5.3 Authentication Pages
- [ ] Create pages/login.tsx
- [ ] Form: email + password inputs
- [ ] Call /auth/login endpoint
- [ ] Store JWT in localStorage
- [ ] Redirect to dashboard on success
- [ ] Handle errors with user-friendly messages
- [ ] Test: Login with demo@example.com / demo123

**Time**: 45-60 minutes

**Acceptance**: Can login and receive JWT token

---

#### 5.4 Protected Routes
- [ ] Create middleware/auth middleware
- [ ] Implement PrivateRoute component
- [ ] Redirect unauthenticated users to login
- [ ] Test: Can't access dashboard without login

**Time**: 20-30 minutes

**Acceptance**: Unauthenticated users redirected to login

---

### Afternoon (3-4 hours)

#### 5.5 Dashboard Page (pages/dashboard.tsx)
- [ ] Create layout: Header + Main content + Sidebar
- [ ] Display "My Watchlist" section
- [ ] Fetch watchlist from /api/watchlist
- [ ] Display assets in table/card format
- [ ] Show: Name | Price | 24h Change% | Action buttons
- [ ] Test: Watchlist displays correctly

**Time**: 60-90 minutes

**Acceptance**: Dashboard shows user's watchlist with prices

---

#### 5.6 Asset List Component (components/AssetList.tsx)
- [ ] Create component to display asset list
- [ ] Props: assets array, onAddClick callback
- [ ] Table columns: Symbol | Name | Price | 24h Change%
- [ ] Format prices (2 decimal places)
- [ ] Color code changes (green for +, red for -)
- [ ] Mobile responsive

**Time**: 45-60 minutes

**Acceptance**: Assets display with formatted prices

---

#### 5.7 Add Asset Modal (components/AssetModal.tsx)
- [ ] Modal component with form
- [ ] Display all available assets (GET /api/assets)
- [ ] Category filter dropdown
- [ ] Search/filter by name or symbol
- [ ] Select button to add to watchlist
- [ ] "Request New Asset" button (placeholder)
- [ ] Test: Can add asset to watchlist

**Time**: 60-90 minutes

**Acceptance**: Can add asset from modal

---

### Day 5 Summary
- [ ] Next.js project created
- [ ] Login page functional
- [ ] Dashboard displays watchlist
- [ ] Can add assets to watchlist
- [ ] Basic UI responsive
- [ ] Test: Complete login → view watchlist → add asset flow

---

## Day 6: Frontend Polish & Integration Testing

### Morning (3-4 hours)

#### 6.1 Filter & Sort Features
- [ ] Filter by category: Crypto / Stock / Commodity / Currency
- [ ] Sort by: Price, Change%, Top Gainer
- [ ] Update UI to reflect filters
- [ ] Test all combinations

**Time**: 45-60 minutes

**Acceptance**: Filters work correctly

---

#### 6.2 Responsive Design
- [ ] Mobile breakpoints: 320px, 768px, 1024px
- [ ] Test on mobile devices (or DevTools)
- [ ] Navigation responsive
- [ ] Tables/cards adapt to screen size
- [ ] Touch-friendly buttons
- [ ] Test: Works on iPhone, Android, iPad

**Time**: 45-60 minutes

**Acceptance**: App works on mobile devices

---

#### 6.3 Error Handling & Loading States
- [ ] Show loading spinner while fetching
- [ ] Handle API errors gracefully
- [ ] Display error messages to user
- [ ] Retry buttons for failed requests
- [ ] Test: Disconnect backend and see error messages

**Time**: 30-45 minutes

**Acceptance**: Errors display nicely, not crash app

---

#### 6.4 Price Updates (Real-time?)
- [ ] Add auto-refresh every 30 seconds (polling)
- [ ] Or: Implement SSE/WebSocket for real-time (optional)
- [ ] Show last update timestamp
- [ ] Loading indicator during refresh
- [ ] Test: Prices update automatically

**Time**: 30-45 minutes

**Acceptance**: Prices refresh automatically

---

### Afternoon (2-3 hours)

#### 6.5 Remove from Watchlist
- [ ] Add delete button to each watchlist item
- [ ] Call DELETE /api/watchlist/:asset_id
- [ ] Remove from UI on success
- [ ] Show confirmation before delete

**Time**: 20-30 minutes

**Acceptance**: Can remove assets from watchlist

---

#### 6.6 Settings/Config Page (Optional)
- [ ] Show configuration options
- [ ] Toggle: Show request asset button
- [ ] Configure auto-refresh interval
- [ ] Dark mode toggle (nice to have)

**Time**: 30-45 minutes

**Acceptance**: Settings page functional

---

#### 6.7 CSS/Styling Improvements
- [ ] Consistent color scheme
- [ ] Typography (fonts, sizes)
- [ ] Spacing (margins, padding)
- [ ] Component animations (fade-in, transitions)
- [ ] Branding (logo, favicon)

**Time**: 45-60 minutes

**Acceptance**: App looks polished and professional

---

### Day 6 Summary
- [ ] All UI features complete
- [ ] Mobile responsive
- [ ] Error handling in place
- [ ] Auto-refresh working
- [ ] App looks professional
- [ ] Test: End-to-end flow on multiple devices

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
