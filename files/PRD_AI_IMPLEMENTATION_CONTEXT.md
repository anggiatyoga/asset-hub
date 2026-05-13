# Financial Market Price Aggregator - PRD & Implementation Context

**Version**: 1.0 | **Date**: 2024 | **Status**: MVP | **Timeline**: 1 Week

---

## SECTION 1: PRODUCT OVERVIEW

### 1.1 Product Name & Purpose

- **Name**: Financial Market Price Aggregator (FMPA)
- **Type**: Web-based real-time price monitoring platform
- **Purpose**: Monitor and aggregate price movements across multiple financial asset classes
- **Target Users**: All user segments (retail investors, traders, finance enthusiasts)

### 1.2 Value Proposition

1. **Ease of Use**: Simple, intuitive interface focused on quick price monitoring without complexity
2. **Speed**: Fast load times and 5-minute update intervals for timely price information
3. **Asset Diversity**: Single platform for stocks, crypto, commodities, currencies
4. **Accessibility**: Mobile-first responsive design for access from any device

### 1.3 MVP Features

- Display real-time (5-min interval) prices with 24h % change
- 40 pre-loaded assets (10 crypto, 10 stocks, 10 commodities, 10 currencies)
- Personal watchlist management (add/remove assets)
- Simple login system (demo credentials)
- Mobile-responsive UI
- Category filtering and "Top Gainer" sorting

### 1.4 Non-MVP Features (Post-Launch)

- Request new asset feature (placeholder for MVP)
- Real-time charts and technical indicators
- Price alerts and notifications
- Portfolio tracking
- News feed integration
- User registration system
- Dark mode

---

## SECTION 2: TECHNICAL STACK

### 2.1 Technology Choices

| Layer           | Technology            | Rationale                                          |
| --------------- | --------------------- | -------------------------------------------------- |
| Frontend        | Next.js (React)       | SSR, good DX, TypeScript support                   |
| Backend         | Go (Golang)           | Fast, lightweight, great for concurrent operations |
| Database        | PostgreSQL (Supabase) | Relational, RLS support, managed service           |
| Cache           | Redis                 | In-memory, perfect for price caching               |
| Queue/Scheduler | RabbitMQ              | Message broker for async price fetching            |
| Deployment      | Tencent Cloud         | Regional availability in Asia                      |
| Auth            | Supabase Auth         | Native PostgreSQL, JWT-based                       |

### 2.2 External API Integrations

```
CoinGecko API:
  - Asset Type: Cryptocurrencies
  - Rate Limit: 10,000 calls/month
  - Update Frequency: Every 5 minutes
  - Cost: Free tier available
  - Endpoint: https://api.coingecko.com/api/v3

TwelveData API:
  - Asset Types: Stocks, Commodities, Currencies
  - Rate Limit: 800 calls/day
  - Update Frequency: Every 5 minutes
  - Cost: Free tier available (limited data)
  - Endpoint: https://api.twelvedata.com
```

### 2.3 Deployment Infrastructure

```
Tencent Cloud Components:
- Container Registry: Store Docker images
- Kubernetes/CVM: Run backend & frontend
- PostgreSQL (Supabase): Managed database
- Redis Cache: Tencent Cloud or Docker
- RabbitMQ: Message broker (Tencent Cloud or Docker)
- CDN/Load Balancer: Distribute requests
```

---

## SECTION 3: REQUIREMENTS SPECIFICATION

### 3.1 Functional Requirements

#### Authentication (FR-1)

```
ID: FR-1
Title: User Authentication
Description: Simple login system for MVP
Requirements:
  - Fixed demo user (no registration)
  - Demo credentials: email=demo@example.com, password=demo123
  - JWT-based session management
  - Supabase native authentication
  - Logout functionality
Priority: HIGH
Scope: MVP
```

#### Asset Display (FR-2)

```
ID: FR-2
Title: Display Asset Prices
Description: Show current prices and 24h changes
Requirements:
  - List all 40 assets with name, symbol, price, 24h % change
  - Support 4 categories: crypto, stock, commodity, currency
  - Update prices every 5 minutes
  - Format prices with appropriate decimals (2-8 decimal places)
  - Show positive change in green, negative in red
  - Display last update timestamp
Priority: HIGH
Scope: MVP
```

#### Filtering & Sorting (FR-3)

```
ID: FR-3
Title: Filter and Sort Assets
Description: Allow users to find specific assets
Requirements:
  - Filter by category (crypto/stock/commodity/currency)
  - Sort by: price ascending/descending, change ascending/descending
  - "Top Gainer" sort (highest % change first)
  - Filter and sort work together
Priority: MEDIUM
Scope: MVP
```

#### Watchlist Management (FR-4)

```
ID: FR-4
Title: Personal Watchlist
Description: Users can create custom asset lists
Requirements:
  - Add asset to watchlist (authenticated)
  - Remove asset from watchlist (authenticated)
  - Display only watched assets on homepage
  - Watchlist persists across sessions
  - Prevent duplicate entries
  - Show watchlist count
Priority: HIGH
Scope: MVP
```

#### Add Asset Feature (FR-5)

```
ID: FR-5
Title: Add Asset Modal
Description: Allow users to select and add assets
Requirements:
  - Modal with available assets list
  - Search/filter by name or symbol
  - Category filter in modal
  - Select button to add to watchlist
  - "Request New Asset" button (placeholder, no backend logic)
  - Button can be hidden via configuration flag
Priority: MEDIUM
Scope: MVP
```

#### Price Fetching (FR-6)

```
ID: FR-6
Title: Automated Price Fetching
Description: Background service to fetch and cache prices
Requirements:
  - RabbitMQ scheduler triggers every 5 minutes
  - Fetch only watched assets (not all 40)
  - Query CoinGecko for crypto assets
  - Query TwelveData for stocks/commodities/currencies
  - Store prices in Redis (TTL: 5 minutes)
  - Store price history in PostgreSQL
  - Handle API failures gracefully (use cached prices)
Priority: HIGH
Scope: MVP
```

#### Error Handling (FR-7)

```
ID: FR-7
Title: Error Handling & Fallback
Description: Graceful degradation on failures
Requirements:
  - If API unavailable: Show last cached price + error message
  - Network errors: User-friendly error display
  - Invalid input: Show validation error
  - Rate limit hit: Queue and retry
  - Database error: Show friendly error, log details
Priority: MEDIUM
Scope: MVP
```

### 3.2 Non-Functional Requirements

#### Performance (NFR-1)

```
ID: NFR-1
Title: Performance Requirements
Target Metrics:
  - Initial page load: < 3 seconds on 4G connection
  - API response time: < 500ms average
  - Price data latency: 5-minute interval maximum
  - Concurrent users: 2 minimum (MVP), 100+ scalable
  - Cache hit ratio: > 95% after first fetch
```

#### Scalability (NFR-2)

```
ID: NFR-2
Title: Scalability
Requirements:
  - Architecture supports horizontal scaling
  - Stateless API design (can run multiple instances)
  - Database connection pooling
  - Redis clustering support (future)
  - Queue-based processing (no blocking operations)
Target: Handle 100+ concurrent users post-MVP
```

#### Responsiveness (NFR-3)

```
ID: NFR-3
Title: Mobile Responsiveness
Requirements:
  - Mobile-first design approach
  - Support: iOS Safari, Android Chrome, Desktop Chrome/Firefox
  - Breakpoints: 320px (mobile), 768px (tablet), 1024px (desktop)
  - Touch-friendly buttons (minimum 44px)
  - Auto-layout adjustment for screen size
```

#### Reliability (NFR-4)

```
ID: NFR-4
Title: Reliability & Uptime
Requirements:
  - Cache fallback mechanism (serve last price if API fails)
  - Graceful error messages
  - Health check endpoints (/health)
  - Automatic retry on transient failures
  - Database backups (Supabase handles)
Target: 99% uptime SLA
```

#### Security (NFR-5)

```
ID: NFR-5
Title: Security
Requirements:
  - JWT-based authentication
  - HTTPS only (TLS encryption)
  - Row Level Security (RLS) on database
  - API rate limiting per IP
  - Input validation & sanitization
  - No API keys exposed in frontend
  - Environment variables for secrets
```

---

## SECTION 4: DATA MODEL & DATABASE SCHEMA

### 4.1 Database Tables

#### Users Table (via Supabase Auth)

```sql
-- Managed by Supabase Authentication
Columns:
  - id (UUID) PRIMARY KEY
  - email (VARCHAR) UNIQUE
  - password_hash (hashed)
  - created_at (TIMESTAMP)
  - last_sign_in_at (TIMESTAMP)
  - email_confirmed_at (TIMESTAMP)
```

#### Assets Table

```sql
CREATE TABLE assets (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  symbol VARCHAR(20) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  category VARCHAR(50) NOT NULL,
  api_source VARCHAR(50) NOT NULL,
  created_at TIMESTAMP DEFAULT NOW()
);

Columns Explained:
  - id: Unique identifier (UUID)
  - symbol: Ticker (BTC, AAPL, GOLD, EURUSD)
  - name: Display name (Bitcoin, Apple Inc., etc.)
  - category: ENUM(crypto, stock, commodity, currency)
  - api_source: ENUM(coingecko, twelvedata)
  - created_at: When asset was added

Indexes:
  - UNIQUE(symbol)
  - INDEX(category)
  - INDEX(api_source)

Initial Data: 40 rows
  - 10 Cryptocurrencies (Bitcoin, Ethereum, etc.)
  - 10 Stocks (AAPL, MSFT, GOOGL, etc.)
  - 10 Commodities (Gold, Oil, Silver, etc.)
  - 10 Currencies (EUR/USD, GBP/USD, etc.)
```

#### Price History Table

```sql
CREATE TABLE price_history (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
  price DECIMAL(20, 8) NOT NULL,
  change_24h DECIMAL(8, 4),
  timestamp TIMESTAMP DEFAULT NOW()
);

Columns Explained:
  - id: Unique record identifier
  - asset_id: Foreign key to assets table
  - price: Current price (e.g., 45250.50 for BTC)
  - change_24h: 24-hour percentage change (e.g., 2.5 for +2.5%)
  - timestamp: When price was recorded

Indexes:
  - INDEX(asset_id, timestamp DESC) - for queries by asset
  - INDEX(timestamp DESC) - for cleanup queries

Retention: 1 month (older records deleted via scheduled job)
Growth: ~288 rows per day (40 assets × 7.2 updates/day at 5-min interval)
```

#### Watchlist Table

```sql
CREATE TABLE watchlist (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
  asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
  created_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(user_id, asset_id)
);

Columns Explained:
  - id: Unique watchlist entry
  - user_id: Owner of watchlist entry
  - asset_id: Asset in watchlist
  - created_at: When added to watchlist

Constraints:
  - UNIQUE(user_id, asset_id) - prevent duplicates
  - Foreign keys with CASCADE delete

Indexes:
  - INDEX(user_id) - for fetching user's watchlist
  - INDEX(asset_id) - for finding asset in all watchlists

Security:
  - RLS Policy: Users can only see/edit own entries
  - Only authenticated users can access
```

#### Asset Requests Table (Post-MVP)

```sql
CREATE TABLE asset_requests (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES auth.users(id),
  symbol VARCHAR(20) NOT NULL,
  name VARCHAR(255),
  category VARCHAR(50),
  status VARCHAR(50) DEFAULT 'pending',
  created_at TIMESTAMP DEFAULT NOW()
);

Note: MVP has placeholder button only, no backend processing
```

### 4.2 Data Relationships

```
┌─────────────────┐
│   auth.users    │ (Supabase managed)
└────────┬────────┘
         │ 1:N
         │
    ┌────┴─────────────────────────┐
    │                              │
    ▼                              ▼
┌──────────────┐          ┌──────────────────┐
│  watchlist   │          │ asset_requests   │
│ (user_id FK) │          │ (user_id FK)     │
└──────────────┘          └──────────────────┘
    │
    │ N:1
    │
    ▼
┌──────────────┐
│   assets     │ (1:N with price_history)
│ (id PK)      │
└──────┬───────┘
       │ 1:N
       │
       ▼
┌──────────────────┐
│ price_history    │
│ (asset_id FK)    │
└──────────────────┘
```

### 4.3 Sample Data (Assets)

```json
{
  "cryptocurrencies": [
    {
      "symbol": "BTC",
      "name": "Bitcoin",
      "category": "crypto",
      "api_source": "coingecko"
    },
    {
      "symbol": "ETH",
      "name": "Ethereum",
      "category": "crypto",
      "api_source": "coingecko"
    },
    {
      "symbol": "BNB",
      "name": "Binance Coin",
      "category": "crypto",
      "api_source": "coingecko"
    },
    {
      "symbol": "XRP",
      "name": "Ripple",
      "category": "crypto",
      "api_source": "coingecko"
    },
    {
      "symbol": "ADA",
      "name": "Cardano",
      "category": "crypto",
      "api_source": "coingecko"
    },
    {
      "symbol": "SOL",
      "name": "Solana",
      "category": "crypto",
      "api_source": "coingecko"
    },
    {
      "symbol": "DOGE",
      "name": "Dogecoin",
      "category": "crypto",
      "api_source": "coingecko"
    },
    {
      "symbol": "LINK",
      "name": "Chainlink",
      "category": "crypto",
      "api_source": "coingecko"
    },
    {
      "symbol": "MATIC",
      "name": "Polygon",
      "category": "crypto",
      "api_source": "coingecko"
    },
    {
      "symbol": "AVAX",
      "name": "Avalanche",
      "category": "crypto",
      "api_source": "coingecko"
    }
  ],
  "stocks": [
    {
      "symbol": "AAPL",
      "name": "Apple Inc.",
      "category": "stock",
      "api_source": "twelvedata"
    },
    {
      "symbol": "MSFT",
      "name": "Microsoft Corporation",
      "category": "stock",
      "api_source": "twelvedata"
    },
    {
      "symbol": "GOOGL",
      "name": "Alphabet Inc.",
      "category": "stock",
      "api_source": "twelvedata"
    },
    {
      "symbol": "AMZN",
      "name": "Amazon.com Inc.",
      "category": "stock",
      "api_source": "twelvedata"
    },
    {
      "symbol": "TSLA",
      "name": "Tesla Inc.",
      "category": "stock",
      "api_source": "twelvedata"
    },
    {
      "symbol": "META",
      "name": "Meta Platforms Inc.",
      "category": "stock",
      "api_source": "twelvedata"
    },
    {
      "symbol": "NVDA",
      "name": "NVIDIA Corporation",
      "category": "stock",
      "api_source": "twelvedata"
    },
    {
      "symbol": "JPM",
      "name": "JPMorgan Chase",
      "category": "stock",
      "api_source": "twelvedata"
    },
    {
      "symbol": "V",
      "name": "Visa Inc.",
      "category": "stock",
      "api_source": "twelvedata"
    },
    {
      "symbol": "WMT",
      "name": "Walmart Inc.",
      "category": "stock",
      "api_source": "twelvedata"
    }
  ],
  "commodities": [
    {
      "symbol": "GOLD",
      "name": "Gold Futures",
      "category": "commodity",
      "api_source": "twelvedata"
    },
    {
      "symbol": "SILVER",
      "name": "Silver Futures",
      "category": "commodity",
      "api_source": "twelvedata"
    },
    {
      "symbol": "CRUDE",
      "name": "Crude Oil WTI",
      "category": "commodity",
      "api_source": "twelvedata"
    },
    {
      "symbol": "NATGAS",
      "name": "Natural Gas",
      "category": "commodity",
      "api_source": "twelvedata"
    },
    {
      "symbol": "COPPER",
      "name": "Copper Futures",
      "category": "commodity",
      "api_source": "twelvedata"
    },
    {
      "symbol": "WHEAT",
      "name": "Wheat Futures",
      "category": "commodity",
      "api_source": "twelvedata"
    },
    {
      "symbol": "CORN",
      "name": "Corn Futures",
      "category": "commodity",
      "api_source": "twelvedata"
    },
    {
      "symbol": "SOYBEANS",
      "name": "Soybean Futures",
      "category": "commodity",
      "api_source": "twelvedata"
    },
    {
      "symbol": "COFFEE",
      "name": "Coffee Futures",
      "category": "commodity",
      "api_source": "twelvedata"
    },
    {
      "symbol": "SUGAR",
      "name": "Sugar Futures",
      "category": "commodity",
      "api_source": "twelvedata"
    }
  ],
  "currencies": [
    {
      "symbol": "EURUSD",
      "name": "EUR/USD",
      "category": "currency",
      "api_source": "twelvedata"
    },
    {
      "symbol": "GBPUSD",
      "name": "GBP/USD",
      "category": "currency",
      "api_source": "twelvedata"
    },
    {
      "symbol": "USDJPY",
      "name": "USD/JPY",
      "category": "currency",
      "api_source": "twelvedata"
    },
    {
      "symbol": "AUDUSD",
      "name": "AUD/USD",
      "category": "currency",
      "api_source": "twelvedata"
    },
    {
      "symbol": "NZDUSD",
      "name": "NZD/USD",
      "category": "currency",
      "api_source": "twelvedata"
    },
    {
      "symbol": "USDCAD",
      "name": "USD/CAD",
      "category": "currency",
      "api_source": "twelvedata"
    },
    {
      "symbol": "USDCHF",
      "name": "USD/CHF",
      "category": "currency",
      "api_source": "twelvedata"
    },
    {
      "symbol": "USDSGD",
      "name": "USD/SGD",
      "category": "currency",
      "api_source": "twelvedata"
    },
    {
      "symbol": "USDIDR",
      "name": "USD/IDR",
      "category": "currency",
      "api_source": "twelvedata"
    },
    {
      "symbol": "USDMYR",
      "name": "USD/MYR",
      "category": "currency",
      "api_source": "twelvedata"
    }
  ]
}
```

---

## SECTION 5: API SPECIFICATION

### 5.1 Authentication Endpoints

#### POST /auth/login

```
Purpose: Authenticate user and get JWT token
Method: POST
Auth: None (public)
Rate Limit: 10 requests/minute per IP

Request Body:
{
  "email": "demo@example.com",
  "password": "demo123"
}

Response (200 OK):
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "user": {
    "id": "uuid-string",
    "email": "demo@example.com",
    "email_confirmed_at": "2024-01-01T10:00:00Z",
    "created_at": "2024-01-01T09:00:00Z"
  }
}

Response (401 Unauthorized):
{
  "error": "Invalid email or password"
}

Response (400 Bad Request):
{
  "error": "email and password are required"
}

Notes:
  - Token is JWT signed with Supabase JWT secret
  - Token expires in 1 hour (configurable)
  - Use token in Authorization header: "Bearer {token}"
```

#### POST /auth/logout

```
Purpose: Invalidate user session
Method: POST
Auth: Required (Bearer token)

Request:
Headers:
  Authorization: Bearer {access_token}

Response (200 OK):
{
  "message": "Logged out successfully"
}

Response (401 Unauthorized):
{
  "error": "Unauthorized"
}

Notes:
  - Removes token from session store (Redis)
  - Any subsequent requests with same token will fail
```

### 5.2 Asset Endpoints

#### GET /api/assets

```
Purpose: Get list of assets with current prices
Method: GET
Auth: None (public)
Rate Limit: 100 requests/minute per IP

Query Parameters:
  - category: (optional) crypto|stock|commodity|currency
  - sort_by: (optional) price_asc|price_desc|change_asc|change_desc|top_gainer
  - limit: (optional, default: 20) number of results
  - offset: (optional, default: 0) pagination offset

Example Requests:
  GET /api/assets
  GET /api/assets?category=crypto
  GET /api/assets?category=stock&sort_by=top_gainer
  GET /api/assets?sort_by=price_desc&limit=10

Response (200 OK):
{
  "data": [
    {
      "id": "uuid",
      "symbol": "BTC",
      "name": "Bitcoin",
      "category": "crypto",
      "price": 45250.50,
      "price_24h_high": 46000.00,
      "price_24h_low": 44500.00,
      "change_24h": 2.5,
      "change_24h_percent": 2.5,
      "last_updated": "2024-01-01T12:00:00Z"
    },
    ...
  ],
  "total": 40,
  "limit": 20,
  "offset": 0
}

Response (500 Internal Server Error):
{
  "error": "Failed to fetch assets",
  "details": "Redis connection failed, using database fallback",
  "timestamp": "2024-01-01T12:00:00Z"
}

Notes:
  - Prices fetched from Redis cache
  - If cache miss: fetch from PostgreSQL (last known price)
  - If both fail: return error with timestamp
  - Prices updated every 5 minutes
```

#### GET /api/assets/:id

```
Purpose: Get specific asset with detailed price history
Method: GET
Auth: None (public)

Path Parameters:
  - id: Asset UUID

Response (200 OK):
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
    {
      "price": 45100.00,
      "change_24h": 2.3,
      "timestamp": "2024-01-01T11:55:00Z"
    },
    {
      "price": 45200.00,
      "change_24h": 2.4,
      "timestamp": "2024-01-01T12:00:00Z"
    }
  ]
}

Response (404 Not Found):
{
  "error": "Asset not found"
}

Notes:
  - Returns last 10 price snapshots (1 month history)
  - Use for detailed asset view/charts (future feature)
```

### 5.3 Watchlist Endpoints

#### GET /api/watchlist

```
Purpose: Get authenticated user's watchlist
Method: GET
Auth: Required (Bearer token)

Response (200 OK):
{
  "data": [
    {
      "id": "watchlist-uuid",
      "asset": {
        "id": "asset-uuid",
        "symbol": "BTC",
        "name": "Bitcoin",
        "category": "crypto",
        "price": 45250.50,
        "change_24h": 2.5,
        "last_updated": "2024-01-01T12:00:00Z"
      },
      "added_at": "2024-01-01T10:00:00Z"
    },
    {
      "id": "watchlist-uuid",
      "asset": {
        "id": "asset-uuid",
        "symbol": "AAPL",
        "name": "Apple Inc.",
        "category": "stock",
        "price": 185.25,
        "change_24h": 1.2,
        "last_updated": "2024-01-01T12:00:00Z"
      },
      "added_at": "2024-01-01T11:00:00Z"
    }
  ],
  "total": 2
}

Response (401 Unauthorized):
{
  "error": "Unauthorized - please login first"
}

Notes:
  - RLS policy ensures users only see their own watchlist
  - Prices include current prices from cache
  - If price unavailable: show last known price + flag
```

#### POST /api/watchlist

```
Purpose: Add asset to user's watchlist
Method: POST
Auth: Required (Bearer token)

Request Body:
{
  "asset_id": "uuid-of-asset"
}

Response (201 Created):
{
  "id": "watchlist-uuid",
  "user_id": "user-uuid",
  "asset_id": "asset-uuid",
  "created_at": "2024-01-01T12:00:00Z"
}

Response (401 Unauthorized):
{
  "error": "Unauthorized"
}

Response (409 Conflict):
{
  "error": "Asset already in watchlist"
}

Response (400 Bad Request):
{
  "error": "asset_id is required"
}

Response (404 Not Found):
{
  "error": "Asset not found"
}

Notes:
  - Validates asset exists before inserting
  - UNIQUE constraint prevents duplicates
  - RLS ensures user owns watchlist entry
```

#### DELETE /api/watchlist/:asset_id

```
Purpose: Remove asset from user's watchlist
Method: DELETE
Auth: Required (Bearer token)

Path Parameters:
  - asset_id: UUID of asset to remove

Response (200 OK):
{
  "message": "Asset removed from watchlist"
}

Response (401 Unauthorized):
{
  "error": "Unauthorized"
}

Response (404 Not Found):
{
  "error": "Asset not in watchlist"
}

Notes:
  - Only deletes if user owns the watchlist entry (RLS)
  - Idempotent: deleting same asset twice returns 404 on second call
```

### 5.4 Health Check Endpoint

#### GET /health

```
Purpose: Monitor API and dependencies health
Method: GET
Auth: None (public)

Response (200 OK):
{
  "status": "healthy",
  "timestamp": "2024-01-01T12:00:00Z",
  "checks": {
    "database": {
      "status": "healthy",
      "latency_ms": 15
    },
    "redis": {
      "status": "healthy",
      "latency_ms": 5
    },
    "rabbitmq": {
      "status": "healthy",
      "connected": true
    }
  }
}

Response (503 Service Unavailable):
{
  "status": "unhealthy",
  "timestamp": "2024-01-01T12:00:00Z",
  "checks": {
    "database": {
      "status": "error",
      "message": "Connection refused"
    }
  }
}

Notes:
  - Used for monitoring/alerting
  - Can be called frequently (not rate-limited)
  - Helps detect infrastructure issues
```

---

## SECTION 6: SYSTEM ARCHITECTURE

### 6.1 Data Flow Diagram

```
┌─────────────────────────────────────┐
│  User (Browser/Mobile)              │
│  Desktop: Chrome, Firefox           │
│  Mobile: iOS Safari, Android Chrome │
└──────────────┬──────────────────────┘
               │ HTTPS
               ▼
┌──────────────────────────────┐
│  NEXT.JS FRONTEND            │
│  TypeScript + React          │
│  ├─ Login Page               │
│  ├─ Dashboard                │
│  ├─ Asset List Component     │
│  ├─ Filter/Sort              │
│  ├─ Watchlist Manager        │
│  └─ Mobile Responsive        │
└──────────────┬───────────────┘
               │ REST API (HTTP/HTTPS)
               ▼
┌──────────────────────────────┐
│  GO REST API SERVER          │
│  Port: 3001                  │
│  ├─ /auth/* handlers         │
│  ├─ /api/assets handlers     │
│  ├─ /api/watchlist handlers  │
│  ├─ /health endpoint         │
│  └─ JWT middleware           │
└──┬────────────┬──────────┬────────────────┐
   │            │          │                │
   │            │          │                │
   ▼            ▼          ▼                ▼
┌────────┐ ┌───────────┐ ┌─────────────┐ ┌─────────────┐
│ Redis  │ │ Postgres  │ │  RabbitMQ   │ │ External    │
│ Cache  │ │ (Supabase)│ │ Queue       │ │ APIs        │
│ ────── │ │ ───────── │ │ ─────────── │ │ ─────────── │
│Prices  │ │ Assets    │ │ price_fetch │ │ CoinGecko   │
│Session │ │ History   │ │ queue       │ │ TwelveData  │
│Data    │ │ Watchlist │ │             │ │             │
└────────┘ └───────────┘ └─────────────┘ └─────────────┘
               ▲              │
               │              ▼
               │      ┌──────────────────┐
               │      │ Go Worker Process│
               │      │ (Scheduled Task) │
               │      │ ──────────────── │
               │      │ Every 5 minutes: │
               │      │ 1. Get watched   │
               │      │    assets        │
               │      │ 2. Fetch from    │
               │      │    external APIs │
               │      │ 3. Store to      │
               │      │    Redis+Postgres│
               └──────┘ Repeat           │
                       └──────────────────┘
```

### 6.2 State Management Flow

```
PRICE FETCH CYCLE (Every 5 minutes):

1. RabbitMQ Scheduler
   └─> Publishes: "fetch_prices" message

2. Go Worker picks up message
   └─> Queries watchlist: "SELECT DISTINCT asset_id FROM watchlist"
   └─> For each watched asset:
       └─> Fetch price from API (CoinGecko or TwelveData)
       └─> Calculate 24h change
       └─> Store snapshot in Redis
           Key: "price:{symbol}"
           Value: JSON with price + change_24h + timestamp
           TTL: 5 minutes (auto-expire)
       └─> Insert into PostgreSQL price_history table
           Timestamp: now()
       └─> Log success or error

3. Frontend fetches price
   └─> GET /api/assets
   └─> Backend queries Redis
   └─> If cache hit: Return immediately
   └─> If cache miss: Query PostgreSQL (last price)
   └─> If DB miss: Return error + use cached version
```

### 6.3 Cache Strategy

```
Redis Keys Structure:
  price:{SYMBOL}              → Current price (e.g., "45250.50")
  price_meta:{SYMBOL}        → JSON metadata
  session:{SESSION_ID}       → User session data

Example Redis Data:
  price:BTC                  = "45250.50"
  price_meta:BTC             = {
                                "change_24h": 2.5,
                                "last_updated": "2024-01-01T12:00:00Z",
                                "source": "coingecko"
                              }
  session:abc123             = {
                                "user_id": "user-uuid",
                                "email": "demo@example.com",
                                "created_at": "2024-01-01T12:00:00Z"
                              }

TTL Strategy:
  - Price data: 5 minutes (matches fetch interval)
  - Session data: 24 hours (1 day)
  - Eviction policy: LRU (Least Recently Used)
  - Max memory: Configure based on infrastructure

Cache Hit Pattern:
  1. Frontend requests: GET /api/assets?symbol=BTC
  2. Backend: redis.Get("price:BTC")
  3. If exists: Return immediately (< 5ms)
  4. If not exists: Query PostgreSQL
  5. Return result + cache for next 5 minutes
```

---

## SECTION 7: IMPLEMENTATION DETAILS

### 7.1 Backend Implementation (Go)

#### Project Structure

```
backend/
├── main.go                    # Entry point
├── go.mod                     # Dependencies
├── go.sum                     # Checksum
├── .env                       # Configuration
├── .env.example               # Template
│
├── handlers/                  # HTTP handlers
│   ├── auth.go               # Login/logout
│   ├── assets.go             # GET assets
│   ├── watchlist.go          # CRUD watchlist
│   └── health.go             # Health check
│
├── services/                  # Business logic
│   ├── auth_service.go       # Auth logic
│   ├── asset_service.go      # Asset logic
│   ├── price_fetch.go        # API integration
│   ├── redis.go              # Redis operations
│   └── supabase.go           # Database operations
│
├── workers/                   # Background jobs
│   ├── scheduler.go          # 5-minute scheduler
│   ├── price_fetcher.go      # Fetch & cache prices
│   └── rabbitmq.go           # Queue management
│
├── middleware/                # HTTP middleware
│   ├── auth.go               # JWT verification
│   ├── cors.go               # CORS headers
│   └── logging.go            # Request logging
│
├── models/                    # Data structures
│   ├── asset.go
│   ├── price.go
│   ├── watchlist.go
│   ├── user.go
│   └── api_response.go
│
├── config/                    # Configuration
│   ├── config.go             # Load from .env
│   └── database.go           # DB connections
│
├── Dockerfile                 # Container image
└── docker-compose.yml         # Local dev environment
```

#### Core Dependencies

```go
import (
  "github.com/supabase/supabase-go"      // Database + Auth
  "github.com/redis/go-redis/v9"         // Redis client
  "github.com/rabbitmq/amqp091-go"       // RabbitMQ client
  "github.com/gorilla/mux"               // HTTP router
  "github.com/golang-jwt/jwt/v4"         // JWT handling
  "github.com/joho/godotenv"             // .env loading
  "github.com/sirupsen/logrus"           // Structured logging
)
```

#### Key Functions to Implement

```go
// main.go
func main() {
  config := config.LoadConfig()
  supabase := services.ConnectSupabase(config)
  redis := services.ConnectRedis(config)

  router := setupRoutes(supabase, redis)

  // Start scheduler & worker in goroutines
  go workers.StartScheduler(supabase, redis)
  go workers.StartPriceFetcher(supabase, redis)

  http.ListenAndServe(":3001", router)
}

// handlers/auth.go
func HandleLogin(w http.ResponseWriter, r *http.Request) {
  var req LoginRequest
  json.NewDecoder(r.Body).Decode(&req)

  token, user, err := authService.LoginUser(req.Email, req.Password)
  if err != nil {
    http.Error(w, "Invalid credentials", http.StatusUnauthorized)
    return
  }

  json.NewEncoder(w).Encode(LoginResponse{
    AccessToken: token,
    User: user,
  })
}

// handlers/assets.go
func HandleGetAssets(w http.ResponseWriter, r *http.Request) {
  category := r.URL.Query().Get("category")
  sortBy := r.URL.Query().Get("sort_by")

  // Get from Redis first
  assets, err := redisService.GetAssets(category)
  if err != nil {
    // Fallback to PostgreSQL
    assets, err = supabaseService.GetAssets(category)
  }

  // Apply sorting
  assets = assetService.Sort(assets, sortBy)

  json.NewEncoder(w).Encode(assets)
}

// workers/scheduler.go
func StartScheduler(supabase *SupabaseClient, redis *redis.Client) {
  ticker := time.NewTicker(5 * time.Minute)
  defer ticker.Stop()

  for {
    select {
    case <-ticker.C:
      // Get all watched assets
      assets, _ := supabase.GetWatchedAssets()

      // Publish to RabbitMQ queue
      for _, asset := range assets {
        rabbitmq.PublishMessage("price_fetch_queue", asset)
      }

      log.Info("Scheduler triggered - published", len(assets), "jobs")
    }
  }
}

// workers/price_fetcher.go
func StartPriceFetcher(supabase *SupabaseClient, redis *redis.Client) {
  conn, _ := amqp.Dial(os.Getenv("RABBITMQ_URL"))
  ch, _ := conn.Channel()

  msgs, _ := ch.Consume("price_fetch_queue", "", false, false, false, false, nil)

  for msg := range msgs {
    var asset Asset
    json.Unmarshal(msg.Body, &asset)

    // Fetch price based on category
    var price float64
    if asset.Category == "crypto" {
      price = coingecko.FetchPrice(asset.Symbol)
    } else {
      price = twelvedata.FetchPrice(asset.Symbol)
    }

    // Store in Redis
    redis.Set("price:"+asset.Symbol, price, 5*time.Minute)

    // Store in PostgreSQL
    supabase.InsertPriceHistory(asset.ID, price, changePercent)

    msg.Ack(false)
  }
}
```

### 7.2 Frontend Implementation (Next.js/React)

#### Project Structure

```
frontend/
├── app/
│   ├── layout.tsx             # Root layout
│   ├── page.tsx               # Home (redirect)
│   ├── login/
│   │   └── page.tsx           # Login page
│   ├── dashboard/
│   │   └── page.tsx           # Main dashboard
│   └── api/
│       └── auth/
│           └── [...auth].ts   # Auth routes
│
├── components/
│   ├── AssetList.tsx          # Asset table/cards
│   ├── AssetCard.tsx          # Single asset card
│   ├── AssetModal.tsx         # Add asset modal
│   ├── FilterBar.tsx          # Category filter
│   ├── SortDropdown.tsx       # Sort selector
│   ├── WatchlistManager.tsx   # Watchlist display
│   ├── Navigation.tsx         # Header/nav
│   └── LoadingSpinner.tsx     # Loading state
│
├── hooks/
│   ├── useAuth.ts             # Auth hook
│   ├── useAssets.ts           # Assets hook
│   └── useWatchlist.ts        # Watchlist hook
│
├── services/
│   ├── supabase.ts            # Supabase client
│   ├── api.ts                 # API client
│   └── auth.ts                # Auth logic
│
├── utils/
│   ├── format.ts              # Price formatting
│   ├── constants.ts           # Config values
│   └── helpers.ts             # Utility functions
│
├── styles/
│   ├── globals.css            # Global styles
│   ├── dashboard.module.css   # Component styles
│   └── responsive.css         # Mobile styles
│
├── .env.local                 # Config
├── .env.example               # Template
├── tsconfig.json
├── next.config.js
├── package.json
└── README.md
```

#### Key Components

```typescript
// hooks/useAuth.ts
function useAuth() {
  const [user, setUser] = useState(null);
  const [token, setToken] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    // Check if token in localStorage
    const savedToken = localStorage.getItem("auth_token");
    if (savedToken) {
      verifyToken(savedToken).then((user) => {
        setUser(user);
        setToken(savedToken);
      });
    }
    setLoading(false);
  }, []);

  const login = async (email: string, password: string) => {
    const response = await fetch("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
    const data = await response.json();
    localStorage.setItem("auth_token", data.access_token);
    setUser(data.user);
    setToken(data.access_token);
  };

  return { user, token, login, logout, loading };
}

// components/AssetList.tsx
function AssetList({ assets, onAddClick, onRemoveClick }) {
  return (
    <div className="asset-list">
      {assets.map((asset) => (
        <AssetCard
          key={asset.id}
          asset={asset}
          onAdd={() => onAddClick(asset.id)}
          onRemove={() => onRemoveClick(asset.id)}
        />
      ))}
    </div>
  );
}

// components/AssetCard.tsx
function AssetCard({ asset, onAdd, onRemove }) {
  const changeColor = asset.change_24h >= 0 ? "green" : "red";

  return (
    <div className="asset-card">
      <div className="asset-info">
        <h3>{asset.symbol}</h3>
        <p>{asset.name}</p>
      </div>
      <div className="asset-price">
        <span>${formatPrice(asset.price)}</span>
        <span style={{ color: changeColor }}>
          {asset.change_24h >= 0 ? "+" : ""}
          {asset.change_24h.toFixed(2)}%
        </span>
      </div>
      {onAdd && <button onClick={onAdd}>Add</button>}
      {onRemove && <button onClick={onRemove}>Remove</button>}
    </div>
  );
}

// pages/dashboard.tsx
export default function Dashboard() {
  const { user, token } = useAuth();
  const [watchlist, setWatchlist] = useState([]);
  const [assets, setAssets] = useState([]);
  const [category, setCategory] = useState("all");
  const [sortBy, setSortBy] = useState("none");

  useEffect(() => {
    if (!token) return;

    // Fetch watchlist
    fetch("/api/watchlist", {
      headers: { Authorization: `Bearer ${token}` },
    })
      .then((r) => r.json())
      .then((data) => setWatchlist(data.data));

    // Fetch all assets
    fetch(`/api/assets?category=${category}&sort_by=${sortBy}`)
      .then((r) => r.json())
      .then((data) => setAssets(data.data));
  }, [token, category, sortBy]);

  return (
    <div className="dashboard">
      <Navigation />

      <FilterBar category={category} setCategory={setCategory} />
      <SortDropdown sortBy={sortBy} setSortBy={setSortBy} />

      <AssetList
        assets={assets}
        onAddClick={addToWatchlist}
        onRemoveClick={removeFromWatchlist}
      />
    </div>
  );
}
```

---

## SECTION 8: DEPLOYMENT GUIDE

### 8.1 Environment Variables

#### Backend (.env)

```env
# Supabase
SUPABASE_URL=https://xxxxx.supabase.co
SUPABASE_ANON_KEY=eyJhbGc...
SUPABASE_SERVICE_KEY=eyJhbGc...
SUPABASE_JWT_SECRET=your-jwt-secret

# Redis
REDIS_URL=redis://localhost:6379

# RabbitMQ
RABBITMQ_URL=amqp://guest:guest@localhost:5672/

# External APIs
COINGECKO_API_KEY=            # Optional for free tier
TWELVEDATA_API_KEY=           # Required

# Server
PORT=3001
ENVIRONMENT=production

# Logging
LOG_LEVEL=info
```

#### Frontend (.env.local)

```env
NEXT_PUBLIC_SUPABASE_URL=https://xxxxx.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=eyJhbGc...
NEXT_PUBLIC_API_URL=https://api.yourdomain.com
NEXT_PUBLIC_SHOW_REQUEST_ASSET_BUTTON=false
```

### 8.2 Docker Deployment

#### Backend Dockerfile

```dockerfile
FROM golang:1.20-alpine

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o api main.go

EXPOSE 3001
CMD ["./api"]
```

#### Frontend Dockerfile

```dockerfile
FROM node:18-alpine

WORKDIR /app
COPY package.json package-lock.json ./
RUN npm install

COPY . .
RUN npm run build

EXPOSE 3000
CMD ["npm", "run", "start"]
```

### 8.3 Tencent Cloud Deployment

```bash
# 1. Build Docker images
docker build -t backend:latest .
docker build -t frontend:latest ./frontend

# 2. Push to TCR (Tencent Container Registry)
docker tag backend:latest ccr.ccs.tencentyun.com/repo/backend:latest
docker push ccr.ccs.tencentyun.com/repo/backend:latest

# 3. Deploy to TKE/CVM
# Use Tencent Cloud console or CLI to deploy

# 4. Configure environment variables in deployment

# 5. Setup domain & SSL
# Point domain to load balancer
# Setup HTTPS certificate
```

---

## SECTION 9: TESTING & VALIDATION

### 9.1 Test Cases

#### Authentication Tests

```
TC-Auth-001: Login with valid credentials
  Steps:
    1. POST /auth/login with demo@example.com / demo123
    2. Verify response contains access_token
    3. Verify token is valid JWT
  Expected: 200 OK, token returned

TC-Auth-002: Login with invalid password
  Steps:
    1. POST /auth/login with demo@example.com / wrongpassword
  Expected: 401 Unauthorized

TC-Auth-003: Access protected route without auth
  Steps:
    1. GET /api/watchlist without token
  Expected: 401 Unauthorized
```

#### Assets Tests

```
TC-Assets-001: Get all assets
  Steps:
    1. GET /api/assets
    2. Verify response contains 40 assets
    3. Each asset has: id, symbol, name, price, change_24h
  Expected: 200 OK, 40 assets

TC-Assets-002: Filter by category
  Steps:
    1. GET /api/assets?category=crypto
    2. Verify all returned assets have category=crypto
  Expected: 200 OK, ~10 crypto assets

TC-Assets-003: Sort by top gainer
  Steps:
    1. GET /api/assets?sort_by=top_gainer
    2. Verify first asset has highest change_24h
  Expected: 200 OK, sorted correctly
```

#### Watchlist Tests

```
TC-Watchlist-001: Add asset to watchlist
  Steps:
    1. Login as demo user
    2. POST /api/watchlist with BTC asset_id
    3. GET /api/watchlist
    4. Verify BTC in response
  Expected: 201 Created, asset in watchlist

TC-Watchlist-002: Remove asset from watchlist
  Steps:
    1. Login as demo user
    2. DELETE /api/watchlist/{btc_asset_id}
    3. GET /api/watchlist
    4. Verify BTC not in response
  Expected: 200 OK, asset removed
```

### 9.2 Performance Benchmarks

```
Target Metrics:
  - Page Load Time: < 3 seconds (4G connection)
  - API Response Time: < 500ms average
  - Cache Hit Ratio: > 95%
  - Scheduler Latency: < 1 second per fetch
  - Memory Usage: < 200MB (Go backend)

Tools:
  - Lighthouse: Page performance
  - Apache JMeter: Load testing
  - k6: Stress testing
  - Datadog: Production monitoring
```

---

## SECTION 10: SUCCESS CRITERIA & ACCEPTANCE

### 10.1 MVP Completion Checklist

```
Frontend:
  ☐ Login page displays and accepts demo credentials
  ☐ Dashboard shows list of watched assets
  ☐ Prices display with 2 decimal places
  ☐ 24h change shows with + or - sign, correct color
  ☐ Filter by category works correctly
  ☐ Sort by top gainer works correctly
  ☐ Can add asset from modal
  ☐ Can remove asset from watchlist
  ☐ Layout responsive on 320px, 768px, 1024px widths
  ☐ Logout button works
  ☐ No console errors
  ☐ Page load < 3 seconds

Backend:
  ☐ All API endpoints respond correctly
  ☐ Authentication returns JWT token
  ☐ Assets endpoint returns 40 assets
  ☐ Watchlist endpoints enforce RLS
  ☐ Prices update every 5 minutes
  ☐ Health check endpoint works
  ☐ Scheduler triggers every 5 minutes
  ☐ Worker fetches and caches prices
  ☐ Error handling returns meaningful messages
  ☐ No unhandled exceptions in logs

Database:
  ☐ All 4 tables created
  ☐ 40 assets inserted
  ☐ RLS policies enabled on watchlist
  ☐ Indexes created on frequently queried columns
  ☐ Can query assets, insert watchlist, insert prices

Deployment:
  ☐ Frontend deployed and accessible via HTTPS
  ☐ Backend deployed and accessible via HTTPS
  ☐ API URLs work from browser
  ☐ Database accessible from backend
  ☐ Redis accessible from backend
  ☐ RabbitMQ accessible from backend

Overall:
  ☐ End-to-end flow works: Login → View Assets → Add to Watchlist → See Prices
  ☐ Tested on multiple browsers (Chrome, Firefox, Safari)
  ☐ Tested on mobile devices
  ☐ All features tested
  ☐ No critical bugs
  ☐ Documentation complete
```

### 10.2 Definition of Done

A feature is DONE when:

1. ✅ Code is written and compiles/builds without errors
2. ✅ Tests are written and passing
3. ✅ Code is reviewed and approved
4. ✅ Deployed to staging environment
5. ✅ QA tested and verified
6. ✅ Documentation updated
7. ✅ No performance regression
8. ✅ Deployed to production

---

## APPENDIX: CONFIGURATION & CONSTANTS

### A.1 API Rate Limits (Backend)

```
Default Rate Limits:
  - /api/assets: 100 requests/minute per IP
  - /auth/login: 10 requests/minute per IP
  - /api/watchlist: 50 requests/minute per IP
  - Other: 50 requests/minute per IP

Implementation: Redis-based sliding window counter
```

### A.2 Constants

```javascript
// Frontend
const ASSET_CATEGORIES = ["crypto", "stock", "commodity", "currency"];
const SORT_OPTIONS = ["none", "price_asc", "price_desc", "top_gainer"];
const PRICE_DECIMAL_PLACES = {
  crypto: 2,
  stock: 2,
  commodity: 2,
  currency: 4,
};
const REFRESH_INTERVAL = 30000; // 30 seconds
const FETCH_INTERVAL = 5 * 60 * 1000; // 5 minutes

// Backend
const SCHEDULER_INTERVAL = 5 * 60 * 1000; // 5 minutes
const REDIS_TTL = 5 * 60; // 5 minutes
const SESSION_TTL = 24 * 60 * 60; // 24 hours
const PRICE_HISTORY_RETENTION = 30 * 24 * 60 * 60; // 30 days
```

### A.3 Supabase RLS Policies

```sql
-- Policy: Users can read own watchlist
CREATE POLICY "Users can read own watchlist"
ON watchlist FOR SELECT
USING (auth.uid() = user_id);

-- Policy: Users can insert own watchlist
CREATE POLICY "Users can insert own watchlist"
ON watchlist FOR INSERT
WITH CHECK (auth.uid() = user_id);

-- Policy: Users can delete own watchlist
CREATE POLICY "Users can delete own watchlist"
ON watchlist FOR DELETE
USING (auth.uid() = user_id);

-- Policy: Public read assets
CREATE POLICY "Public can read assets"
ON assets FOR SELECT
USING (true);

-- Policy: Public read price_history
CREATE POLICY "Public can read price_history"
ON price_history FOR SELECT
USING (true);
```

---

## QUICK REFERENCE

### Important URLs & Endpoints

```
Supabase Dashboard: https://supabase.com/dashboard
Tencent Cloud Console: https://console.cloud.tencent.com

API Endpoints (Local Development):
  Backend: http://localhost:3001
  Frontend: http://localhost:3000

API Endpoints (Production):
  Backend: https://api.yourdomain.com
  Frontend: https://app.yourdomain.com
```

### Demo Credentials

```
Email: demo@example.com
Password: demo123
```

### Key Contacts & Resources

```
CoinGecko API Docs: https://docs.coingecko.com/v3.0.0/reference
TwelveData API Docs: https://twelvedata.com/docs
Supabase Docs: https://supabase.com/docs
Go Documentation: https://golang.org/doc
Next.js Documentation: https://nextjs.org/docs
```

---

**END OF AI IMPLEMENTATION CONTEXT**

This document contains all necessary information for AI (Claude, GPT, etc.) to understand the full project scope and implement the MVP. It includes:

- Complete requirements specification
- Database schema and relationships
- API specifications with examples
- Architecture and data flows
- Implementation patterns
- Deployment configuration
- Testing criteria
- Success metrics

Use this as the primary context document when requesting AI assistance for any part of the implementation.
