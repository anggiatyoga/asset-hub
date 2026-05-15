# Supabase Setup Guide
## Financial Market Price Aggregator MVP

**Estimated Setup Time: 30-45 minutes**

---

## Table of Contents
1. [Create Supabase Project](#1-create-supabase-project)
2. [Configure Authentication](#2-configure-authentication)
3. [Create Database Tables](#3-create-database-tables)
4. [Enable Row Level Security](#4-enable-row-level-security)
5. [Get API Credentials](#5-get-api-credentials)
6. [Initial Data Setup](#6-initial-data-setup)
7. [Testing](#7-testing)

---

## 1. Create Supabase Project

### Step 1.1: Create Account
- Go to https://supabase.com
- Click "Sign Up"
- Use email/password or GitHub/Google login
- Verify your email

### Step 1.2: Create New Project
1. Dashboard → Click "New Project"
2. Fill in:
   - **Project Name**: `financial-market-aggregator` (or your preference)
   - **Database Password**: Create strong password (save this!)
   - **Region**: Select nearest region:
     - For Asia: **Singapore** (recommended)
     - For US: **US East 1**
     - For Europe: **Ireland**
3. Click "Create new project"
4. Wait 3-5 minutes for project initialization

### Step 1.3: Get Project URL & API Keys
Once initialized:
1. Go to **Settings** (bottom left) → **API**
2. Note down:
   - **Project URL**: `https://xxxxxxxxxxxx.supabase.co`
   - **Anon Key** (public): `eyJhbGc...` (starts with eyJ)
   - **Service Role Key** (secret): Keep safe!

**Save these in your `.env.local` file:**
```
NEXT_PUBLIC_SUPABASE_URL=https://xxxxxxxxxxxx.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=eyJhbGc...
SUPABASE_SERVICE_KEY=eyJhbGc... (backend only)
```

---

## 2. Configure Authentication

### Step 2.1: Enable Email/Password Auth
1. Go to **Authentication** (left menu)
2. Click **Providers**
3. Make sure "Email" is enabled (should be by default)
4. Click "Email" to expand
5. Settings to verify:
   - **Enable email confirmations**: OFF (for MVP, disable this)
   - **Confirm email before signing in**: OFF
   - **Double confirm changes**: OFF
6. Save

### Step 2.2: Create Demo User
1. Go to **Authentication** → **Users**
2. Click "Add User"
3. Fill in:
   - **Email**: `demo@example.com`
   - **Password**: `demo123`
   - Check "Auto confirm user"
4. Click "Create User"
5. Demo account is ready!

### Step 2.3: Test Login (Optional)
Use any REST client to test:
```bash
curl --location 'https://xxxxxxxxxxxx.supabase.co/auth/v1/token?grant_type=password' \
  --header 'Content-Type: application/json' \
  --data '{
    "email": "demo@example.com",
    "password": "demo123"
  }'
```

---

## 3. Create Database Tables

### Step 3.1: Access SQL Editor
1. Go to **SQL Editor** (left menu)
2. Click "New Query"
3. Copy entire SQL script below

### Step 3.2: Execute Schema SQL

```sql
-- ============================================
-- ASSETS TABLE
-- ============================================
CREATE TABLE IF NOT EXISTS assets (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  symbol VARCHAR(20) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  category VARCHAR(50) NOT NULL CHECK (category IN ('crypto', 'stock', 'commodity', 'currency')),
  api_source VARCHAR(50) NOT NULL CHECK (api_source IN ('coingecko', 'twelvedata')),
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_assets_category ON assets(category);
CREATE INDEX IF NOT EXISTS idx_assets_symbol ON assets(symbol);

-- ============================================
-- PRICE HISTORY TABLE
-- ============================================
CREATE TABLE IF NOT EXISTS price_history (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
  price DECIMAL(20, 8) NOT NULL,
  change_24h DECIMAL(8, 4),
  timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_price_history_asset_timestamp ON price_history(asset_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_price_history_timestamp ON price_history(timestamp DESC);

-- ============================================
-- WATCHLIST TABLE
-- ============================================
CREATE TABLE IF NOT EXISTS watchlist (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
  asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
  UNIQUE(user_id, asset_id)
);

CREATE INDEX IF NOT EXISTS idx_watchlist_user ON watchlist(user_id);
CREATE INDEX IF NOT EXISTS idx_watchlist_asset ON watchlist(asset_id);

-- ============================================
-- ASSET REQUEST TABLE (Future Feature - POST MVP)
-- ============================================
CREATE TABLE IF NOT EXISTS asset_requests (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
  symbol VARCHAR(20) NOT NULL,
  name VARCHAR(255),
  category VARCHAR(50),
  status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_asset_requests_status ON asset_requests(status);
```

**How to execute:**
1. Paste the SQL above into the SQL Editor
2. Click the "Run" button (▶️)
3. You should see: `✓ Success. No rows returned`

---

## 4. Enable Row Level Security

### Step 4.1: Enable RLS on Watchlist Table
1. Go to **Authentication** → **Policies** (top menu)
2. Find "watchlist" table
3. Click "Enable RLS" (if not already enabled)

### Step 4.2: Create Policy - Users Can Read Own Watchlist
1. Click **"New Policy"** → **"For SELECT"**
2. Fill in:
   - **Name**: `Users can read own watchlist`
   - **Target role**: `authenticated`
   - **USING expression**: `auth.uid() = user_id`
3. Save

### Step 4.3: Create Policy - Users Can Insert Own Watchlist
1. Click **"New Policy"** → **"For INSERT"**
2. Fill in:
   - **Name**: `Users can insert own watchlist`
   - **Target role**: `authenticated`
   - **WITH CHECK**: `auth.uid() = user_id`
3. Save

### Step 4.4: Create Policy - Users Can Delete Own Watchlist
1. Click **"New Policy"** → **"For DELETE"**
2. Fill in:
   - **Name**: `Users can delete own watchlist`
   - **Target role**: `authenticated`
   - **USING expression**: `auth.uid() = user_id`
3. Save

### Step 4.5: Public Read Access for Assets & Price History
1. Find "assets" table
2. Click **"New Policy"** → **"For SELECT"**
3. Fill in:
   - **Name**: `Public can read assets`
   - **Target role**: `anon` (anonymous users)
   - **USING expression**: `true`
4. Save

Repeat for "price_history" table.

---

## 5. Get API Credentials

### Step 5.1: Verify Credentials
Go to **Settings** → **API** and confirm:
- **Project URL**: Copy and save
- **Anon Key**: Copy and save
- **Service Role Key**: Copy and save (backend only)
- **JWT Secret**: Found under **JWT Settings** section. Click **Reveal** to view and copy. This is required for the backend to verify user tokens.

### Step 5.2: Update Environment Files

**Frontend (.env.local):**
```env
NEXT_PUBLIC_SUPABASE_URL=https://xxxxxxxxxxxx.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=eyJhbGc...
NEXT_PUBLIC_API_URL=http://localhost:3001  # Backend URL
```

**Backend (.env):**
```env
SUPABASE_URL=https://xxxxxxxxxxxx.supabase.co
SUPABASE_ANON_KEY=eyJhbGc...
SUPABASE_SERVICE_KEY=eyJhbGc... # Service role key
SUPABASE_JWT_SECRET=your-jwt-secret-from-settings
```

---

## 6. Initial Data Setup

### Step 6.1: Add Sample Assets
Run this SQL to insert initial 40 assets:

```sql
-- CRYPTOCURRENCIES (10)
INSERT INTO assets (symbol, name, category, api_source) VALUES
('BTC', 'Bitcoin', 'crypto', 'coingecko'),
('ETH', 'Ethereum', 'crypto', 'coingecko'),
('BNB', 'Binance Coin', 'crypto', 'coingecko'),
('XRP', 'Ripple', 'crypto', 'coingecko'),
('ADA', 'Cardano', 'crypto', 'coingecko'),
('SOL', 'Solana', 'crypto', 'coingecko'),
('DOGE', 'Dogecoin', 'crypto', 'coingecko'),
('LINK', 'Chainlink', 'crypto', 'coingecko'),
('MATIC', 'Polygon', 'crypto', 'coingecko'),
('AVAX', 'Avalanche', 'crypto', 'coingecko');

-- STOCKS (10)
INSERT INTO assets (symbol, name, category, api_source) VALUES
('AAPL', 'Apple Inc.', 'stock', 'twelvedata'),
('MSFT', 'Microsoft Corporation', 'stock', 'twelvedata'),
('GOOGL', 'Alphabet Inc.', 'stock', 'twelvedata'),
('AMZN', 'Amazon.com Inc.', 'stock', 'twelvedata'),
('TSLA', 'Tesla Inc.', 'stock', 'twelvedata'),
('META', 'Meta Platforms Inc.', 'stock', 'twelvedata'),
('NVDA', 'NVIDIA Corporation', 'stock', 'twelvedata'),
('JPM', 'JPMorgan Chase', 'stock', 'twelvedata'),
('V', 'Visa Inc.', 'stock', 'twelvedata'),
('WMT', 'Walmart Inc.', 'stock', 'twelvedata');

-- COMMODITIES (10)
INSERT INTO assets (symbol, name, category, api_source) VALUES
('GOLD', 'Gold Futures', 'commodity', 'twelvedata'),
('SILVER', 'Silver Futures', 'commodity', 'twelvedata'),
('CRUDE', 'Crude Oil WTI', 'commodity', 'twelvedata'),
('NATGAS', 'Natural Gas', 'commodity', 'twelvedata'),
('COPPER', 'Copper Futures', 'commodity', 'twelvedata'),
('WHEAT', 'Wheat Futures', 'commodity', 'twelvedata'),
('CORN', 'Corn Futures', 'commodity', 'twelvedata'),
('SOYBEANS', 'Soybean Futures', 'commodity', 'twelvedata'),
('COFFEE', 'Coffee Futures', 'commodity', 'twelvedata'),
('SUGAR', 'Sugar Futures', 'commodity', 'twelvedata');

-- CURRENCIES (10)
INSERT INTO assets (symbol, name, category, api_source) VALUES
('EURUSD', 'EUR/USD', 'currency', 'twelvedata'),
('GBPUSD', 'GBP/USD', 'currency', 'twelvedata'),
('USDJPY', 'USD/JPY', 'currency', 'twelvedata'),
('AUDUSD', 'AUD/USD', 'currency', 'twelvedata'),
('NZDUSD', 'NZD/USD', 'currency', 'twelvedata'),
('USDCAD', 'USD/CAD', 'currency', 'twelvedata'),
('USDCHF', 'USD/CHF', 'currency', 'twelvedata'),
('USDSGD', 'USD/SGD', 'currency', 'twelvedata'),
('USDIDR', 'USD/IDR', 'currency', 'twelvedata'),
('USDMYR', 'USD/MYR', 'currency', 'twelvedata');
```

**How to run:**
1. Go to **SQL Editor**
2. Click "New Query"
3. Paste the SQL
4. Click "Run"
5. You should see: `✓ Success. 40 rows inserted`

### Step 6.2: Verify Data
Run this to check:
```sql
SELECT COUNT(*), category 
FROM assets 
GROUP BY category;
```

Expected output:
| count | category |
|-------|----------|
| 10    | crypto   |
| 10    | stock    |
| 10    | commodity|
| 10    | currency |

---

## 7. Testing

### Test 7.1: Test Authentication
```bash
# Using cURL or Postman
POST https://xxxxxxxxxxxx.supabase.co/auth/v1/token?grant_type=password

Body (JSON):
{
  "email": "demo@example.com",
  "password": "demo123"
}

# Expected: 200 OK with access_token
```

### Test 7.2: Test Assets Query
```bash
GET https://xxxxxxxxxxxx.supabase.co/rest/v1/assets?select=*

Headers:
- Authorization: Bearer YOUR_ANON_KEY
- apikey: YOUR_ANON_KEY

# Expected: 200 OK with 40 assets
```

### Test 7.3: Test RLS on Watchlist
```bash
# Try to access another user's watchlist (should fail)
GET https://xxxxxxxxxxxx.supabase.co/rest/v1/watchlist?select=*&user_id=eq.OTHER_USER_ID

# Expected: 403 Forbidden (RLS prevents access)
```

---

## Troubleshooting

### Issue: "Cannot find table"
- Verify SQL executed without errors
- Check table exists in **Database** → **Tables**

### Issue: "RLS policy preventing access"
- Make sure RLS policies are created correctly
- Test with `Authorization` header containing valid JWT token

### Issue: "Authentication fails"
- Verify demo user exists in **Auth** → **Users**
- Check email/password are exactly `demo@example.com` / `demo123`
- Ensure email confirmation is OFF

### Issue: "CORS errors in frontend"
1. Go to **Settings** → **API**
2. Under "CORS settings", add your frontend URL
3. Example: `http://localhost:3000`, `https://yourdomain.com`

---

## Next Steps

1. **Backend Setup**: Configure Go backend to connect to Supabase
   - Use Supabase URL + Service Role Key
   - Install `github.com/supabase/supabase-go`

2. **Frontend Setup**: Configure Next.js to use Supabase
   - Install `@supabase/supabase-js`
   - Create Supabase client with anon key

3. **Redis Setup**: Configure Redis connection in backend
   - Use for caching prices

4. **RabbitMQ Setup**: Configure message queue for price fetching
   - Create `price_fetch_queue`

5. **Deployment**: Push to Tencent Cloud
   - Update environment variables in deployment

---

## Quick Reference

| Item | Value |
|------|-------|
| Project URL | `https://xxxxxxxxxxxx.supabase.co` |
| Anon Key | Starts with `eyJ` |
| Service Key | Starts with `eyJ` (backend only) |
| Demo Email | `demo@example.com` |
| Demo Password | `demo123` |
| Total Assets | 40 (10 each category) |
| Update Interval | 5 minutes |
| Data Retention | 1 month |

---

**✓ Setup Complete!**

You're now ready to:
- Connect backend to Supabase
- Connect frontend to Supabase
- Start building API endpoints
- Configure price fetching scheduler
