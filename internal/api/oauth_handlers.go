package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/cyapow/email-gateway/internal/auth"
	"github.com/cyapow/email-gateway/internal/models"
	"github.com/cyapow/email-gateway/internal/storage"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
	"golang.org/x/oauth2/microsoft"
)

func getOAuthConfig(provider string) *oauth2.Config {
	redirectBase := os.Getenv("OAUTH_REDIRECT_URL_BASE")
	if redirectBase == "" {
		redirectBase = "http://localhost:8080/v1/auth/oauth"
	}

	switch provider {
	case "google":
		return &oauth2.Config{
			ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
			ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
			RedirectURL:  redirectBase + "/google/callback",
			Endpoint:     google.Endpoint,
			Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email"},
		}
	case "github":
		return &oauth2.Config{
			ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
			ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
			RedirectURL:  redirectBase + "/github/callback",
			Endpoint:     github.Endpoint,
			Scopes:       []string{"user:email"},
		}
	case "microsoft":
		return &oauth2.Config{
			ClientID:     os.Getenv("MICROSOFT_CLIENT_ID"),
			ClientSecret: os.Getenv("MICROSOFT_CLIENT_SECRET"),
			RedirectURL:  redirectBase + "/microsoft/callback",
			Endpoint:     microsoft.AzureADEndpoint("common"),
			Scopes:       []string{"openid", "email", "profile"},
		}
	}
	return nil
}

func handleOAuthLogin(c *gin.Context) {
	provider := c.Param("provider")
	configKey := fmt.Sprintf("AUTH_%s_ENABLED", strings.ToUpper(provider))

	var enabled models.SystemConfig
	if err := storage.DB.Where("key = ?", configKey).First(&enabled).Error; err != nil || enabled.Value != "true" {
		c.JSON(http.StatusForbidden, gin.H{"error": "OAuth provider disabled"})
		return
	}

	config := getOAuthConfig(provider)
	if config == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid provider"})
		return
	}

	state := "random-state" // Should be dynamic and validated
	url := config.AuthCodeURL(state)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func handleOAuthCallback(c *gin.Context) {
	provider := c.Param("provider")
	config := getOAuthConfig(provider)
	if config == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid provider"})
		return
	}

	code := c.Query("code")
	token, err := config.Exchange(context.Background(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange token"})
		return
	}

	email, err := getEmailFromOAuth(provider, config, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get email from provider"})
		return
	}

	var user models.User
	if err := storage.DB.Where("email = ?", email).First(&user).Error; err != nil {
		user = models.User{
			Email:      email,
			Is2FASetup: false,
		}
		storage.DB.Create(&user)
	}

	requires2FA := !user.Is2FASetup || user.IsTOTPEnabled
	jwtToken, err := auth.GenerateToken(user.ID, requires2FA)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Redirect back to frontend with token
	frontendURL := os.Getenv("DASHBOARD_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}
	c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback?token=%s&requires_2fa=%v&setup_needed=%v", frontendURL, jwtToken, requires2FA, !user.Is2FASetup))
}

func getEmailFromOAuth(provider string, config *oauth2.Config, token *oauth2.Token) (string, error) {
	client := config.Client(context.Background(), token)
	var url string
	switch provider {
	case "google":
		url = "https://www.googleapis.com/oauth2/v2/userinfo"
	case "github":
		url = "https://api.github.com/user/emails"
	case "microsoft":
		url = "https://graph.microsoft.com/v1.0/me"
	default:
		return "", fmt.Errorf("unknown provider")
	}

	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if provider == "google" {
		var res struct{ Email string }
		json.NewDecoder(resp.Body).Decode(&res)
		return res.Email, nil
	} else if provider == "github" {
		var res []struct {
			Email   string
			Primary bool
		}
		json.NewDecoder(resp.Body).Decode(&res)
		for _, e := range res {
			if e.Primary {
				return e.Email, nil
			}
		}
		if len(res) > 0 {
			return res[0].Email, nil
		}
	} else if provider == "microsoft" {
		var res struct {
			Mail            string
			UserPrincipalName string
		}
		json.NewDecoder(resp.Body).Decode(&res)
		if res.Mail != "" {
			return res.Mail, nil
		}
		return res.UserPrincipalName, nil
	}

	return "", fmt.Errorf("could not get email")
}
