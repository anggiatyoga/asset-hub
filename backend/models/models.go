package models

import "time"

type Asset struct {
	ID        string    `json:"id"`
	Symbol    string    `json:"symbol"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	APISource string    `json:"api_source"`
	CreatedAt time.Time `json:"created_at"`
}

type PriceHistory struct {
	ID        string    `json:"id"`
	AssetID   string    `json:"asset_id"`
	Price     float64   `json:"price"`
	Change24h float64   `json:"change_24h"`
	Timestamp time.Time `json:"timestamp"`
}

type Watchlist struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	AssetID   string    `json:"asset_id"`
	CreatedAt time.Time `json:"created_at"`
}

type AssetWithPrice struct {
	Asset
	Price      float64   `json:"price"`
	Change24h  float64   `json:"change_24h"`
	LastUpdate time.Time `json:"last_update"`
}

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	CreatedAt    time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type PaginationMeta struct {
	TotalItems  int `json:"total_items"`
	TotalPages  int `json:"total_pages"`
	CurrentPage int `json:"current_page"`
	Limit       int `json:"limit"`
}

type PaginatedAssetsResponse struct {
	Data []AssetWithPrice `json:"data"`
	Meta PaginationMeta   `json:"meta"`
}
