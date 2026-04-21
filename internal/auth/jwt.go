package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte(getEnv("JWT_SECRET", "default-secret-change-me"))

type Claims struct {
	UserID    uint `json:"user_id"`
	IsPartial bool `json:"is_partial,omitempty"` // True if 2FA is still needed
	jwt.RegisteredClaims
}

func GenerateToken(userID uint, isPartial bool) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	if isPartial {
		expirationTime = time.Now().Add(10 * time.Minute) // Partial tokens expire faster
	}

	claims := &Claims{
		UserID:    userID,
		IsPartial: isPartial,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
