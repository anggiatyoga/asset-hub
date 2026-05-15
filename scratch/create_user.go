package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	url := os.Getenv("NEXT_PUBLIC_SUPABASE_URL")
	serviceKey := os.Getenv("SUPABASE_SERVICE_KEY")

	if url == "" || serviceKey == "" {
		log.Fatal("Missing Supabase URL or Service Key")
	}

	// Supabase Admin API endpoint to create user
	apiURL := fmt.Sprintf("%s/auth/v1/admin/users", url)

	userData := map[string]interface{}{
		"email":         "test@mail.com",
		"password":      "test",
		"email_confirm": true,
	}

	jsonData, _ := json.Marshal(userData)

	req, _ := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", serviceKey))
	req.Header.Set("apikey", serviceKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error creating user: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		fmt.Println("User created successfully!")
		fmt.Printf("Response: %s\n", string(body))
	} else {
		fmt.Printf("Failed to create user. Status: %d\n", resp.StatusCode)
		fmt.Printf("Error: %s\n", string(body))
	}
}
