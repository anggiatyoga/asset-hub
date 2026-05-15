package config

import (
	"log"

	"github.com/supabase-community/supabase-go"
)

var SupabaseClient *supabase.Client

func InitSupabase(url, key string) {
	client, err := supabase.NewClient(url, key, nil)
	if err != nil {
		log.Fatalf("Failed to initialize Supabase client: %v", err)
	}
	SupabaseClient = client
	log.Println("Supabase client initialized successfully")
}

func GetSupabaseClient() *supabase.Client {
	return SupabaseClient
}
