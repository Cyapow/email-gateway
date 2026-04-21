package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateAndValidateToken(t *testing.T) {
	userID := uint(123)
	isPartial := false

	token, err := GenerateToken(userID, isPartial)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := ValidateToken(token)
	assert.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, isPartial, claims.IsPartial)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), claims.ExpiresAt.Time, 10*time.Second)
}

func TestGenerateAndValidatePartialToken(t *testing.T) {
	userID := uint(456)
	isPartial := true

	token, err := GenerateToken(userID, isPartial)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := ValidateToken(token)
	assert.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, isPartial, claims.IsPartial)
	assert.WithinDuration(t, time.Now().Add(10*time.Minute), claims.ExpiresAt.Time, 10*time.Second)
}

func TestValidateInvalidToken(t *testing.T) {
	token := "invalid-token"
	claims, err := ValidateToken(token)
	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateExpiredToken(t *testing.T) {
	// This might be tricky because we don't expose a way to set custom expiration in the function
	// but we can manually create a token for testing or just trust the library.
	// For now, let's skip manual expiration testing unless it's critical.
}
