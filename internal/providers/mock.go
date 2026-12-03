package providers

import (
	"context"
	"llm-monitor/internal/models"
	"time"
)

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) Generate(
	ctx context.Context,
	prompt string,
) (models.ChatResponse, error) {

	start := time.Now()

	select {
	case <-ctx.Done():
		return models.ChatResponse{}, ctx.Err()

	case <-time.After(100 * time.Millisecond):
	}

	return models.ChatResponse{
		Message:    "Você enviou: " + prompt,
		Model:      "mock",
		Provider:   "mock",
		DurationMs: time.Since(start).Milliseconds(),
	}, nil
}
