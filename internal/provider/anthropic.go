package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/MuzammilC/llm-gateway/internal/models"
)

var _ Provider = (*AnthropicProvider)(nil)

type AnthropicProvider struct {
	apiKey     string
	baseUrl    string
	httpClient *http.Client
}

func NewAnthropicProvider(apiKey string) *AnthropicProvider {
	return &AnthropicProvider{
		apiKey:  apiKey,
		baseUrl: "https://api.anthropic.com/v1",
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (a *AnthropicProvider) Name() string {
	return "anthropic"
}

type anthropicRequest struct {
	Model     string                    `json:"model"`
	Messages  []anthropicRequestMessage `json:"messages"`
	MaxTokens int                       `json:"max_tokens"`
	System    string                    `json:"system,omitempty"`
}

type anthropicRequestMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicResponse struct {
	ID           string                     `json:"id"`
	Model        string                     `json:"model"`
	Type         string                     `json:"type"`
	Role         string                     `json:"role"`
	Content      []anthropicResponseMessage `json:"content"`
	StopReason   string                     `json:"stop_reason"`
	StopSequence string                     `json:"stop_sequence,omitempty"`
	Usage        struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type anthropicResponseMessage struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

func (a *AnthropicProvider) Complete(ctx context.Context, req models.CompletionRequest) (*models.CompletionResponse, error) {

	start := time.Now()

	// 1. Translate unified reuest -> Anthropic format
	var systemPrompt string
	var anthropicMessages []anthropicRequestMessage
	for _, m := range req.Messages {
		if m.Role == "system" {
			systemPrompt += m.Content
			continue
		}
		anthropicMessages = append(anthropicMessages, anthropicRequestMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 1024
	}

	anthropicReq := anthropicRequest{
		Model:     req.Model,
		Messages:  anthropicMessages,
		MaxTokens: req.MaxTokens,
	}

	// 2. Marshall to JSON
	body, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("marshalling request: %w", err)
	}

	//3. Build HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseUrl+"/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	httpReq.Header.Set("x-api-key", a.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("Content-Type", "application/json")

	// 4. Send it
	resp, err := a.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	// 5. Read the body
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	// 6. Non-200 means Anthropic rejected it; surface the body
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("anthropic returned status %d: %s", resp.StatusCode, string(respBytes))
	}

	// 7. Unmarshall Anthropic's response
	var anthropicResp anthropicResponse
	if err := json.Unmarshal(respBytes, &anthropicResp); err != nil {
		return nil, fmt.Errorf("unmarshalling anthropic response: %w", err)
	}

	// 8. Guard against empty response
	if len(anthropicResp.Content) == 0 {
		return nil, fmt.Errorf("anthropic returned empty content")
	}

	// 9. Extract anthropic response in unified format
	var anthropicContent string
	for _, block := range anthropicResp.Content {
		if block.Type == "text" {
			anthropicContent += block.Text
		}
	}

	// 10. Translate Anthropic -> Unified
	return &models.CompletionResponse{
		ID:       anthropicResp.ID,
		Provider: a.Name(),
		Model:    anthropicResp.Model,
		Content:  anthropicContent,
		Usage: models.Usage{
			PromptTokens:     anthropicResp.Usage.InputTokens,
			CompletionTokens: anthropicResp.Usage.OutputTokens,
			TotalTokens:      anthropicResp.Usage.InputTokens + anthropicResp.Usage.OutputTokens,
		},
		Latency:   time.Since(start).Milliseconds(),
		Cached:    false,
		Cost:      0,
		CreatedAt: time.Now(),
	}, nil
}

func (a *AnthropicProvider) Models() []string {
	return []string{"claude-sonnet-4-6", "claude-haiku-4-5-20251001", "claude-opus-4-8"}
}
