package providers

import (
	"context"

	"github.com/cyapow/email-gateway/internal/models"
)

type Provider interface {
	Send(ctx context.Context, email *models.Email) error
	Name() string
}
