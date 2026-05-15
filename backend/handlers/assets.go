package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/anggiatyoga/asset-hub/backend/config"
	"github.com/anggiatyoga/asset-hub/backend/models"
	"github.com/anggiatyoga/asset-hub/backend/services"
	"github.com/gorilla/mux"
)

// GetAssetsHandler returns a list of assets with their current prices
// @Summary Get assets
// @Description Get all assets with current price data from cache or database
// @Tags Assets
// @Produce json
// @Param category query string false "Filter by category (crypto, stock, commodity, currency)"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Items per page (default 10)"
// @Success 200 {object} models.PaginatedAssetsResponse
// @Router /api/assets [get]
func GetAssetsHandler(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 10

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}

	offset := (page - 1) * limit
	
	client := config.GetSupabaseClient()
	
	// Count total items (MVP approach: fetch IDs)
	var allIDs []struct{ ID string `json:"id"` }
	countQuery := client.From("assets").Select("id", "exact", false)
	if category != "" {
		countQuery = countQuery.Eq("category", category)
	}
	countQuery.ExecuteTo(&allIDs)
	totalItems := len(allIDs)
	totalPages := (totalItems + limit - 1) / limit

	var assets []models.Asset
	query := client.From("assets").Select("*", "exact", false)
	
	if category != "" {
		query = query.Eq("category", category)
	}
	
	query = query.Range(offset, offset+limit-1, "")
	
	_, err := query.ExecuteTo(&assets)
	if err != nil {
		http.Error(w, "Failed to fetch assets", http.StatusInternalServerError)
		return
	}

	result := make([]models.AssetWithPrice, 0)
	
	for _, asset := range assets {
		item := models.AssetWithPrice{Asset: asset}
		
		// Try to get price from Redis
		priceJSON, err := services.GetCache("price:" + asset.Symbol)
		if err == nil {
			var priceData services.PriceData
			if err := json.Unmarshal([]byte(priceJSON), &priceData); err == nil {
				item.Price = priceData.Price
				item.Change24h = priceData.Change24h
				item.LastUpdate = priceData.LastUpdate
			}
		}
		
		result = append(result, item)
	}

	response := models.PaginatedAssetsResponse{
		Data: result,
		Meta: models.PaginationMeta{
			TotalItems:  totalItems,
			TotalPages:  totalPages,
			CurrentPage: page,
			Limit:       limit,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetAssetHandler returns a single asset by ID
// @Summary Get asset by ID
// @Description Get specific asset details and current price
// @Tags Assets
// @Produce json
// @Param id path string true "Asset ID"
// @Success 200 {object} models.AssetWithPrice
// @Router /api/assets/{id} [get]
func GetAssetHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	client := config.GetSupabaseClient()
	
	var asset models.Asset
	_, err := client.From("assets").Select("*", "exact", false).Eq("id", id).Single().ExecuteTo(&asset)
	if err != nil {
		http.Error(w, "Asset not found", http.StatusNotFound)
		return
	}

	item := models.AssetWithPrice{Asset: asset}
	
	priceJSON, err := services.GetCache("price:" + asset.Symbol)
	if err == nil {
		var priceData services.PriceData
		if jsonErr := json.Unmarshal([]byte(priceJSON), &priceData); jsonErr == nil {
			item.Price = priceData.Price
			item.Change24h = priceData.Change24h
			item.LastUpdate = priceData.LastUpdate
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}
