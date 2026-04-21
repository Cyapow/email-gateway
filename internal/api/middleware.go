package api

import (
	"net/http"
	"strings"

	"github.com/cyapow/email-gateway/internal/auth"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must be Bearer token"})
			c.Abort()
			return
		}

		claims, err := auth.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		if claims.IsPartial {
			// Check if we are on a 2FA endpoint, otherwise reject
			if !strings.HasPrefix(c.Request.URL.Path, "/v1/auth/2fa") &&
				!strings.HasPrefix(c.Request.URL.Path, "/v1/auth/setup-2fa") {
				c.JSON(http.StatusForbidden, gin.H{"error": "2FA required"})
				c.Abort()
				return
			}
		}

		c.Set("user_id", claims.UserID)
		c.Next()
	}
}
