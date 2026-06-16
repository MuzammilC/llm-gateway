package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/MuzammilC/llm-gateway/internal/provider"
	"github.com/MuzammilC/llm-gateway/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPEN_API_KEY env variable is not set")
	}

	openaiProvider := provider.NewOpenAIProvider(apiKey)
	handler := server.NewHandler(openaiProvider, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", handler.ChatCompletions)

	addr := ":8080"
	logger.Info("starting gateway", "addr", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal("listen and server error", "err", err)
	}
}
