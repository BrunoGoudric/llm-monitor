package models

type ChatRequest struct {
	Prompt string `json:"prompt"`
}

type TokenUsage struct {
	InputTokens  int32 `json:"inputTokens"`
	OutputTokens int32 `json:"outputTokens"`
	TotalTokens  int32 `json:"totalTokens"`
}

type ChatResponse struct {
	Message    string      `json:"message"`
	Model      string      `json:"model"`
	Provider   string      `json:"provider,omitempty"`
	DurationMs int64       `json:"durationMs"`
	Usage      *TokenUsage `json:"usage,omitempty"`
}
