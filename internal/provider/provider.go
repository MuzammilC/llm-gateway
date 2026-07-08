package provider

import (
	"context"

	"github.com/MuzammilC/llm-gateway/internal/models"
)

type Provider interface {
	Name() string
	Complete(ctx context.Context, req models.CompletionRequest) (*models.CompletionResponse, error)
	Models() []string
}
