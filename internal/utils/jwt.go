package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID uint, role string, secretKey string) (string, error) {

	// 1. create claims (payload)
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	// 2. create token header
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 3. sign token header + payload + signature
	return token.SignedString([]byte(secretKey))
}