package workers

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/anggiatyoga/asset-hub/backend/config"
	"github.com/anggiatyoga/asset-hub/backend/logger"
	"github.com/anggiatyoga/asset-hub/backend/services"
)

type FetchJob struct {
	AssetID   string `json:"asset_id"`
	Symbol    string `json:"symbol"`
	Name      string `json:"name"`
	APISource string `json:"api_source"`
}

func StartPriceFetcherWorker() {
	if RabbitChannel == nil {
		logger.Warn("Worker: RabbitMQ not initialized, price fetcher worker will not start")
		return
	}

	msgs, err := RabbitChannel.Consume(
		"price_fetch_queue", // queue
		"",                  // consumer tag
		true,                // auto-ack
		false,               // exclusive
		false,               // no-local
		false,               // no-wait
		nil,                 // args
	)
	if err != nil {	
		logger.Error("Worker: failed to register consumer", err)
		return
	}

	logger.Info("Worker: price fetcher started, waiting for jobs...")

	go func() {
		for d := range msgs {
			var job FetchJob
			if err := json.Unmarshal(d.Body, &job); err != nil {
				logger.Error("Worker: error unmarshaling job", err, map[string]interface{}{
					"raw_body": string(d.Body),
				})
				continue
			}
			processJob(job)
		}
	}()
}

func processJob(job FetchJob) {
	start := time.Now()
	logger.Info("Worker: processing price fetch job", map[string]interface{}{
		"symbol":     job.Symbol,
		"api_source": job.APISource,
		"asset_id":   job.AssetID,
	})

	var priceData services.PriceData
	var fetchErr error

	if job.APISource == "coingecko" {
		cgID := strings.ToLower(job.Name)
		prices, err := services.FetchCryptoPrices([]string{cgID})
		if err != nil {
			fetchErr = err
		} else if pd, ok := prices[cgID]; ok {
			priceData = pd
		} else {
			logger.Warn("Worker: no data returned from CoinGecko", map[string]interface{}{
				"coingecko_id": cgID,
				"symbol":       job.Symbol,
			})
			return
		}
	} else if job.APISource == "twelvedata" {
		cfg := config.GetConfig()
		priceData, fetchErr = services.FetchTwelveDataPrice(job.Symbol, cfg.TwelveDataKey)
	} else {
		logger.Warn("Worker: unknown api_source, skipping job", map[string]interface{}{
			"symbol":     job.Symbol,
			"api_source": job.APISource,
		})
		return
	}

	if fetchErr != nil {
		logger.Error("Worker: failed to fetch price from external API", fetchErr, map[string]interface{}{
			"symbol":     job.Symbol,
			"api_source": job.APISource,
		})
		return
	}

	// 1. Store in Redis with 15-minute TTL (include timestamp)
	priceData.LastUpdate = time.Now().UTC()
	priceBytes, _ := json.Marshal(priceData)
	if cacheErr := services.SetCache("price:"+job.Symbol, string(priceBytes), 15*time.Minute); cacheErr != nil {
		logger.Error("Worker: failed to save price to Redis", cacheErr, map[string]interface{}{
			"symbol": job.Symbol,
		})
	} else {
		logger.Info("Worker: price cached in Redis", map[string]interface{}{
			"symbol": job.Symbol,
			"price":  priceData.Price,
		})
	}

	// 2. Store daily historical data in PostgreSQL (max once per day)
	client := config.GetSupabaseClient()

	var existing []struct{ ID string }
	today := time.Now().Format("2006-01-02")
	_, _ = client.From("price_history").
		Select("id", "exact", false).
		Eq("asset_id", job.AssetID).
		Gte("timestamp", today+"T00:00:00Z").
		Lte("timestamp", today+"T23:59:59Z").
		ExecuteTo(&existing)

	if len(existing) == 0 {
		_, dbErr := client.From("price_history").Insert(map[string]interface{}{
			"asset_id":   job.AssetID,
			"price":      priceData.Price,
			"change_24h": priceData.Change24h,
			"timestamp":  time.Now().Format(time.RFC3339),
		}, false, "", "", "").ExecuteTo(nil)

		if dbErr != nil {
			logger.Error("Worker: failed to insert daily price history", dbErr, map[string]interface{}{
				"symbol":   job.Symbol,
				"asset_id": job.AssetID,
			})
		} else {
			logger.Info("Worker: daily price history saved to PostgreSQL", map[string]interface{}{
				"symbol":   job.Symbol,
				"asset_id": job.AssetID,
				"price":    priceData.Price,
			})
		}
	} else {
		logger.Debug("Worker: daily price history already exists, skipping insert", map[string]interface{}{
			"symbol": job.Symbol,
			"date":   today,
		})
	}

	logger.Info("Worker: job complete", map[string]interface{}{
		"symbol":      job.Symbol,
		"duration_ms": time.Since(start).Milliseconds(),
	})
}
