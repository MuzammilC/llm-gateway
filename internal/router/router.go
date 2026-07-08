package router

import (
	"context"
	"fmt"

	"github.com/MuzammilC/llm-gateway/internal/models"
	"github.com/MuzammilC/llm-gateway/internal/provider"
)

type Router interface {
	Route(ctx context.Context, req models.CompletionRequest) (provider.Provider, error)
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

func (r *SimpleRouter) Route(ctx context.Context, req models.CompletionRequest) (provider.Provider, error) {
	p, ok := r.modelToProvider[req.Model]
	if !ok {
		return nil, fmt.Errorf("no provider serves model %q", req.Model)
	}
	return p, nil
}
