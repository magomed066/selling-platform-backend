package utils

import (
	"fmt"
	"net/http"
	"selling-app/internal/auth"
	"strings"
)

func GetAndVerifyToken(r *http.Request) (int64, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return 0, fmt.Errorf("Authorization header is required")
	}

	// Handle both "Bearer token" and direct token formats
	tokenString := strings.TrimSpace(authHeader)
	if strings.HasPrefix(strings.ToLower(tokenString), "bearer ") {
		tokenString = strings.TrimSpace(tokenString[7:])
	}

	userID, err := auth.VerifyToken(tokenString)
	if err != nil {

		return 0, fmt.Errorf("Invalid or expired token")
	}

	return userID, nil
}
