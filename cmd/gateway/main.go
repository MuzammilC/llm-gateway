package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/MuzammilC/llm-gateway/internal/provider"
	"github.com/MuzammilC/llm-gateway/internal/server"


)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := godotenv.Load(); err != nil {
    	logger.Warn("no .env file found, relying on environment")
	}

	registry := provider.NewRegistry()

	if key:= os.Getenv("OPENAI_API_KEY"); key != "" {
		registry.Register(provider.NewOpenAIProvider(key))
		logger.Info("registered provider", "provider","openai")
	}

	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		registry.Register(provider.NewAnthropicProvider(key))
		logger.Info("registered provider","provider","anthropic")
	}

	const defaultProvider = "openai"
	p,ok := registry.Get(defaultProvider)
	if !ok {
		log.Fatalf("default provider %q not registered (is its API key set?)",defaultProvider)
	}

	handler := server.NewHandler(p, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", handler.ChatCompletions)

	addr := ":8080"
	logger.Info("starting gateway", "addr", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("listen and serve error: %v", err)
	}
}
