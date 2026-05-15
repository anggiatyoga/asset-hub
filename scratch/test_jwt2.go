package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v4"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	secret := os.Getenv("SUPABASE_JWT_SECRET")
	fmt.Printf("Secret length: %d\n", len(secret))

	authBody, _ := json.Marshal(map[string]string{
		"email":    "demo@example.com",
		"password": "demo123",
	})

	resp, err := http.Post("http://localhost:3001/auth/login", "application/json", bytes.NewBuffer(authBody))
	if err != nil {
		log.Fatalf("Login failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("Login returned %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	tokenString, ok := result["access_token"].(string)
	if !ok {
		log.Fatalf("No access_token in response: %v", result)
	}

	fmt.Printf("Token Header: %s...\n", tokenString[:30])

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Log the signing method
		fmt.Printf("Token Alg: %v\n", token.Method.Alg())
		return []byte(secret), nil
	})

	if err != nil {
		fmt.Printf("Verification failed: %v\n", err)
		return
	}

	if !token.Valid {
		fmt.Println("Token is invalid")
		return
	}

	fmt.Println("Token is valid!")
}
