package main

import (
	"fmt"
	"log"

	"github.com/golang-jwt/jwt/v4"
)

func main() {
	tokenString := "PASTE_YOUR_TOKEN_HERE"
	secret := "QsG4UovRf/uH1mlMU90SohTQjaUf+Xn/8iP1H4Y6g8E="

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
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
	fmt.Printf("Claims: %v\n", claims)
}
