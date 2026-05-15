package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/anggiatyoga/asset-hub/backend/config"
	"github.com/anggiatyoga/asset-hub/backend/middleware"
	"github.com/anggiatyoga/asset-hub/backend/models"
	"github.com/anggiatyoga/asset-hub/backend/services"
	"github.com/gorilla/mux"
)

// GetWatchlistHandler returns the user's watchlist with live price data
// @Summary Get user watchlist
// @Description Get all assets in the authenticated user's watchlist, including latest price from cache
// @Tags Watchlist
// @Security BearerAuth
// @Produce json
// @Success 200 {array} models.AssetWithPrice
// @Router /api/watchlist [get]
func GetWatchlistHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)

	client := config.GetSupabaseClient()

	var watchlist []struct {
		Asset models.Asset `json:"assets"`
	}

	// Join with assets table to get asset details
	_, err := client.From("watchlist").
		Select("assets (*)", "exact", false).
		Eq("user_id", userID).
		ExecuteTo(&watchlist)

	if err != nil {
		http.Error(w, "Failed to fetch watchlist", http.StatusInternalServerError)
		return
	}

	// Enrich each asset with the latest price from Redis cache
	result := make([]models.AssetWithPrice, 0, len(watchlist))
	for _, item := range watchlist {
		asset := item.Asset
		enriched := models.AssetWithPrice{Asset: asset}

		// Try to get cached price from Redis using key "price:<SYMBOL>"
		priceJSON, cacheErr := services.GetCache("price:" + asset.Symbol)
		if cacheErr == nil && priceJSON != "" {
			var priceData services.PriceData
			if jsonErr := json.Unmarshal([]byte(priceJSON), &priceData); jsonErr == nil {
				enriched.Price = priceData.Price
				enriched.Change24h = priceData.Change24h
				enriched.LastUpdate = priceData.LastUpdate
			}
		}

		result = append(result, enriched)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// AddToWatchlistHandler adds an asset to the user's watchlist
// @Summary Add to watchlist
// @Description Add an asset to the authenticated user's watchlist
// @Tags Watchlist
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param asset body map[string]string true "Asset ID"
// @Success 201 {object} models.Watchlist
// @Router /api/watchlist [post]
func AddToWatchlistHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)

	var req struct {
		AssetID string `json:"asset_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	client := config.GetSupabaseClient()

	var entry models.Watchlist
	_, err := client.From("watchlist").
		Insert(map[string]interface{}{
			"user_id":  userID,
			"asset_id": req.AssetID,
		}, false, "", "", "").
		Single().
		ExecuteTo(&entry)

	if err != nil {
		http.Error(w, "Failed to add to watchlist", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(entry)
}

// RemoveFromWatchlistHandler removes an asset from the user's watchlist
// @Summary Remove from watchlist
// @Description Remove an asset from the authenticated user's watchlist
// @Tags Watchlist
// @Security BearerAuth
// @Param asset_id path string true "Asset ID"
// @Success 204 "No Content"
// @Router /api/watchlist/{asset_id} [delete]
func RemoveFromWatchlistHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	vars := mux.Vars(r)
	assetID := vars["asset_id"]

	client := config.GetSupabaseClient()

	_, _, err := client.From("watchlist").
		Delete("", "").
		Eq("user_id", userID).
		Eq("asset_id", assetID).
		Execute()

	if err != nil {
		http.Error(w, "Failed to remove from watchlist", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
