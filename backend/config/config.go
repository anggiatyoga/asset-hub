package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	SupabaseURL    string
	SupabaseKey    string
	RedisURL       string
	RabbitMQURL    string
	CoingeckoKey   string
	TwelveDataKey  string
	Port           string
	JWTSecret      string
}

var globalConfig *Config

func LoadConfig() *Config {
	// Load .env file (optional, falls back to environment variables in Docker)
	for _, f := range []string{".env", "../.env"} {
		if err := godotenv.Load(f); err == nil {
			break
		}
	}
	log.Println("Config loaded from environment")

	globalConfig = &Config{
		SupabaseURL:   getEnv("NEXT_PUBLIC_SUPABASE_URL", ""),
		SupabaseKey:   getEnv("SUPABASE_SERVICE_KEY", ""),
		RedisURL:      getEnv("REDIS_URL", "redis://localhost:6379"),
		RabbitMQURL:   getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672"),
		CoingeckoKey:  getEnv("COINGECKO_API_KEY", ""),
		TwelveDataKey: getEnv("TWELVEDATA_API_KEY", ""),
		Port:          getEnv("PORT", "3001"),
		JWTSecret:     getEnv("SUPABASE_JWT_SECRET", "default_secret_change_me"),
	}

	validateConfig(globalConfig)

	return globalConfig
}

func GetConfig() *Config {
	if globalConfig == nil {
		return LoadConfig()
	}
	return globalConfig
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func validateConfig(cfg *Config) {
	if cfg.SupabaseURL == "" {
		log.Fatal("NEXT_PUBLIC_SUPABASE_URL is required")
	}
	if cfg.SupabaseKey == "" {
		log.Fatal("SUPABASE_SERVICE_KEY is required")
	}
}
