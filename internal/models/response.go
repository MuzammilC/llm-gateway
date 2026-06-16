package models

import "time"

type CompletionResponse struct {
	ID        string    `json:"id"`
	Provider  string    `json:"provider"`
	Model     string    `json:"model"`
	Content   string    `json:"content"`
	Usage     Usage     `json:"usage"`
	Latency   int64     `json:"latency_ms"`
	Cached    bool      `json:"cached"`
	Cost      float64   `json:"cost_usd"`
	CreatedAt time.Time `json:"created_at"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}
