package workers

import (
	"encoding/json"
	"time"

	"github.com/anggiatyoga/asset-hub/backend/config"
	"github.com/anggiatyoga/asset-hub/backend/logger"
	"github.com/anggiatyoga/asset-hub/backend/models"
	amqp "github.com/streadway/amqp"
)

func StartScheduler() {
	ticker := time.NewTicker(10 * time.Minute)
	logger.Info("Scheduler started, will run every 10 minutes.")

	// Run once immediately on startup
	go runFetchJobs()

	go func() {
		for range ticker.C {
			runFetchJobs()
		}
	}()
}

func runFetchJobs() {
	start := time.Now()
	logger.Info("Scheduler triggered: fetching assets to update...")
	client := config.GetSupabaseClient()

	var watchlists []struct {
		Asset models.Asset `json:"assets"`
	}

	// Fetch all assets currently in any user's watchlist.
	// Supabase Go client doesn't natively support DISTINCT easily,
	// so we fetch all and deduplicate in memory.
	_, err := client.From("watchlist").
		Select("assets (id, symbol, name, category, api_source)", "exact", false).
		ExecuteTo(&watchlists)

	if err != nil {
		logger.Error("Scheduler: failed to fetch watchlists", err)
		return
	}

	// Deduplicate assets
	uniqueAssets := make(map[string]models.Asset)
	for _, w := range watchlists {
		if w.Asset.ID != "" {
			uniqueAssets[w.Asset.ID] = w.Asset
		}
	}

	logger.Info("Scheduler: publishing jobs", map[string]interface{}{
		"unique_assets": len(uniqueAssets),
	})

	published := 0
	failed := 0
	for _, asset := range uniqueAssets {
		job := FetchJob{
			AssetID:   asset.ID,
			Symbol:    asset.Symbol,
			Name:      asset.Name,
			APISource: asset.APISource,
		}

		body, _ := json.Marshal(job)

		if RabbitChannel == nil {
			logger.Warn("Scheduler: RabbitMQ channel is not available, aborting job dispatch")
			return
		}

		publishErr := RabbitChannel.Publish(
			"price_fetch", // exchange
			"fetch_asset", // routing key
			false,         // mandatory
			false,         // immediate
			amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			},
		)

		if publishErr != nil {
			logger.Error("Scheduler: failed to publish job", publishErr, map[string]interface{}{
				"symbol": asset.Symbol,
			})
			failed++
		} else {
			logger.Info("Scheduler: job published", map[string]interface{}{
				"symbol":     asset.Symbol,
				"api_source": asset.APISource,
			})
			published++
		}
	}

	logger.Info("Scheduler: run complete", map[string]interface{}{
		"published":   published,
		"failed":      failed,
		"duration_ms": time.Since(start).Milliseconds(),
	})
}
