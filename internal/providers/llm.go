package providers

import (
	"context"
	"llm-monitor/internal/models"
)

type LLMProvider interface {
	Generate(
		ctx context.Context,
		prompt string,
	) (models.ChatResponse, error)
}
