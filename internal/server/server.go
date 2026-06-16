package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/MuzammilC/llm-gateway/internal/models"
	"github.com/MuzammilC/llm-gateway/internal/provider"
)

type Handler struct {
	provider provider.Provider
	logger   *slog.Logger
}

func NewHandler(p provider.Provider, logger *slog.Logger) *Handler {
	return &Handler{provider: p, logger: logger}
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

	resp, err := h.provider.Complete(r.Context(), req)
	if err != nil {
		h.logger.Error("provider completion failed", "provider", h.provider.Name(), "error", err)
		http.Error(w, "upstream provider error", http.StatusBadGateway)
		return
	}
	h.logger.Info("completion successfull", "provider", resp.Provider, "model", resp.Model, "total_tokens", resp.Usage.TotalTokens, "latency_ms", resp.Latency)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.logger.Error("failed to encode response", "error", err)
	}
}
