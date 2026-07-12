package router

import (
	"context"
	"fmt"

	"github.com/MuzammilC/llm-gateway/internal/models"
	"github.com/MuzammilC/llm-gateway/internal/provider"
)

type Router interface {
	Complete(ctx context.Context, req models.CompletionRequest) (*models.CompletionResponse, error)
}

var _ Router = (*SimpleRouter)(nil)

type SimpleRouter struct {
	modelToProvider map[string]provider.Provider
}

func NewSimpleRouter(reg *provider.Registry) *SimpleRouter {
	index := make(map[string]provider.Provider)
	for _, p := range reg.All() {
		for _, model := range p.Models() {
			index[model] = p
		}
	}
	return &SimpleRouter{modelToProvider: index}
}

func (r *SimpleRouter) route(ctx context.Context, req models.CompletionRequest) (provider.Provider, error) {
	p, ok := r.modelToProvider[req.Model]
	if !ok {
		return nil, fmt.Errorf("no provider serves model %q", req.Model)
	}
	return p, nil
}

func (r *SimpleRouter) Complete(ctx context.Context, req models.CompletionRequest) (*models.CompletionResponse, error) {
	p, err := r.route(ctx, req)
	if err != nil {
		return nil, err
	}
	return p.Complete(ctx, req)
}
