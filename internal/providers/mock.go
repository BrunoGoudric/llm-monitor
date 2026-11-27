package providers

import (
	"context"
	"llm-monitor/internal/models"
)

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) Generate(
	ctx context.Context,
	prompt string,
) (models.ChatResponse, error) {
	return models.ChatResponse{
		Message: "Você enviou: " + prompt,
		Model:   "mock",
	}, nil
}
