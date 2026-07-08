package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/MuzammilC/llm-gateway/internal/models"
	"github.com/MuzammilC/llm-gateway/internal/router"
)

type Handler struct {
	router router.Router
	logger *slog.Logger
}

func NewHandler(router router.Router, logger *slog.Logger) *Handler {
	return &Handler{router: router, logger: logger}
}

func (h *Handler) ChatCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.CompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("failed to decode request", "error", err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	h.logger.Info("recieved completion request",
		"model", req.Model,
		"messages", len(req.Messages),
	)

	p, err := h.router.Route(r.Context(), req)
	if err != nil {
		h.logger.Warn("no provider for model", "model", req.Model, "error", err)
		http.Error(w, "no provider available for model", http.StatusBadRequest)
		return
	}

	resp, err := p.Complete(r.Context(), req)
	if err != nil {
		h.logger.Error("provider completion failed", "provider", p.Name(), err)
		http.Error(w, "upstream provider error", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.logger.Error("failed to encode response", "error", err)
	}
}
