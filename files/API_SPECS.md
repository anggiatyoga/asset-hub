# API Specifications - Financial Market Price Aggregator

This document outlines the available API endpoints for the Financial Market Price Aggregator backend.

## Base URL
`http://localhost:3001` (Default)

## Authentication
Most protected endpoints require a Bearer Token in the `Authorization` header.
- **Header**: `Authorization: Bearer <JWT_TOKEN>`
- **Token Source**: Obtain from `POST /auth/login`

---

## 1. Authentication Endpoints

### POST /auth/login
Authenticates a user and returns a Supabase JWT.
- **Request Body**:
  ```json
  {
    "email": "user@example.com",
    "password": "password123"
  }
  ```
- **Response (200 OK)**:
  ```json
  {
    "access_token": "eyJhbGci...",
    "token_type": "Bearer",
    "expires_in": 3600,
    "user": { ... }
  }
  ```

---

## 2. Asset Endpoints

### GET /api/assets
Returns a list of all supported assets with their current cached prices.
- **Query Parameters**:
  - `category` (optional): `crypto`, `stock`, `commodity`, `currency`
- **Response (200 OK)**:
  ```json
  [
    {
      "id": "uuid",
      "symbol": "BTC",
      "name": "Bitcoin",
      "category": "crypto",
      "price": 65000.50,
      "change_24h": 2.5,
      "last_update": "2024-05-14T11:28:08Z"
    }
  ]
  ```

### GET /api/assets/{id}
Returns details for a specific asset.
- **Response (200 OK)**:
  ```json
  {
    "id": "uuid",
    "symbol": "AAPL",
    "name": "Apple Inc.",
    "category": "stock",
    "price": 185.20,
    "change_24h": -0.5
  }
  ```

---

## 3. Watchlist Endpoints (Authenticated)

### GET /api/watchlist
Returns the authenticated user's watchlist.
- **Response (200 OK)**:
  ```json
  [
    {
      "id": "uuid",
      "symbol": "BTC",
      "name": "Bitcoin",
      "category": "crypto"
    }
  ]
  ```

### POST /api/watchlist
Adds an asset to the user's watchlist.
- **Request Body**:
  ```json
  {
    "asset_id": "uuid-of-asset"
  }
  ```
- **Response (201 Created)**:
  ```json
  {
    "id": "uuid",
    "user_id": "user-uuid",
    "asset_id": "asset-uuid",
    "created_at": "..."
  }
  ```

### DELETE /api/watchlist/{asset_id}
Removes an asset from the user's watchlist.
- **Response (204 No Content)**

---

## 4. System Endpoints

### GET /health
Checks system health and connectivity to infrastructure.
- **Response (200 OK)**:
  ```json
  {
    "status": "up",
    "database": "connected",
    "redis": "connected"
  }
  ```

### GET /swagger/index.html
Interactive API documentation and testing UI.

---

## Data Models

### Asset
| Field | Type | Description |
| :--- | :--- | :--- |
| id | UUID | Unique identifier |
| symbol | String | Ticker symbol (e.g., BTC, AAPL) |
| name | String | Full name of the asset |
| category | String | crypto, stock, commodity, currency |

### PriceData
| Field | Type | Description |
| :--- | :--- | :--- |
| price | Float | Current market price in USD |
| change_24h | Float | 24-hour percentage change |
