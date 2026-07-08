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

var _ Provider = (*OpenAIProvider)(nil)

type OpenAIProvider struct {
	apiKey     string
	baseUrl    string
	httpClient *http.Client
}

func NewOpenAIProvider(apiKey string) *OpenAIProvider {
	return &OpenAIProvider{
		apiKey:  apiKey,
		baseUrl: "https://api.openai.com/v1",
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (o *OpenAIProvider) Name() string {
	return "openai"
}

type openAIRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Message openAIMessage `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

func (o *OpenAIProvider) Complete(ctx context.Context, req models.CompletionRequest) (*models.CompletionResponse, error) {
	start := time.Now()

	// 1. Translate unified request -> OpenAI format.
	oaiMessages := make([]openAIMessage, len(req.Messages))
	for i, m := range req.Messages {
		oaiMessages[i] = openAIMessage{Role: m.Role, Content: m.Content}
	}
	oaiReq := openAIRequest{Model: req.Model, Messages: oaiMessages}

	// 2. Marshal to JSON.
	body, err := json.Marshal(oaiReq)
	if err != nil {
		return nil, fmt.Errorf("marshalling request: %w", err)
	}

	// 3. Build HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseUrl+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+o.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	// 4. Send it
	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	// 5. Read the body.
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	// 6. Non-200 means OpenAI rejected it; surface the body
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openai returned status %d: %s", resp.StatusCode, string(respBytes))
	}

	// 7. Unmarshall OpenAi's response
	var oaiResp openAIResponse
	if err := json.Unmarshal(respBytes, &oaiResp); err != nil {
		return nil, fmt.Errorf("unmarshalling openai response: %w", err)
	}

	// 8. Guard against an empty chocies array
	if len(oaiResp.Choices) == 0 {
		return nil, fmt.Errorf("openai returned no choices")
	}

	// 9. Translate OpenAI response -> unified response.
	return &models.CompletionResponse{
		ID:       oaiResp.ID,
		Provider: o.Name(),
		Model:    oaiResp.Model,
		Content:  oaiResp.Choices[0].Message.Content,
		Usage: models.Usage{
			PromptTokens:     oaiResp.Usage.PromptTokens,
			CompletionTokens: oaiResp.Usage.CompletionTokens,
			TotalTokens:      oaiResp.Usage.TotalTokens,
		},
		Latency:   time.Since(start).Milliseconds(),
		Cached:    false,
		Cost:      0,
		CreatedAt: time.Now(),
	}, nil
}

func (o *OpenAIProvider) Models() []string {
	return []string{"gpt-4o", "gpt-4o-mini", "gpt-4"}
}
