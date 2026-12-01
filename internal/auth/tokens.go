package auth

import (
	"fmt"
	"selling-app/internal/env"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateAuthToken(userID int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userID": userID,
		"exp":    time.Now().Add(time.Hour * 24).Unix(),
	})

	secret := env.GetString("JWT_ACCESS_SECRET", "")
	if secret == "" {
		return "", fmt.Errorf("JWT_ACCESS_SECRET is not configured")
	}

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func VerifyToken(tokenString string) (int64, error) {
	secret := env.GetString("JWT_ACCESS_SECRET", "")
	if secret == "" {
		return 0, fmt.Errorf("JWT_ACCESS_SECRET is not configured")
	}

	claims := jwt.MapClaims{}

	token, err := jwt.Parse(
		tokenString,
		func(token *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		return 0, fmt.Errorf("verify token: %w", err)
	}

	if !token.Valid {
		return 0, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, fmt.Errorf("invalid token claims")
	}

	userID, ok := claims["userID"].(float64)
	if !ok {
		return 0, fmt.Errorf("userID claim is missing or invalid")
	}

	return int64(userID), nil
}
