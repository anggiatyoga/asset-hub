package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/anggiatyoga/asset-hub/backend/config"
	"github.com/anggiatyoga/asset-hub/backend/services"
)

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

// HealthHandler returns the system health status
// @Summary System health check
// @Description Check if the database and cache are online
// @Tags Health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	status := HealthResponse{
		Status:   "up",
		Database: "connected",
		Redis:    "connected",
	}

	// Check Redis
	if services.GetRedisClient() == nil {
		status.Redis = "disconnected"
		status.Status = "degraded"
	}

	// Check Supabase (simple URL check as it's a managed service)
	if config.GetSupabaseClient() == nil {
		status.Database = "disconnected"
		status.Status = "degraded"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
