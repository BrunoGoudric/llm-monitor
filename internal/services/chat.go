package services

import (
	"context"
	"errors"
	"strings"

	"llm-monitor/internal/models"
	"llm-monitor/internal/providers"
)

var ErrEmptyPrompt = errors.New("o prompt é obrigatório")

type ChatService struct {
	provider providers.LLMProvider
}

func NewChatService(
	provider providers.LLMProvider,
) *ChatService {
	return &ChatService{
		provider: provider,
	}
}

func (s *ChatService) Execute(
	ctx context.Context,
	prompt string,
) (models.ChatResponse, error) {
	prompt = strings.TrimSpace(prompt)

	if prompt == "" {
		return models.ChatResponse{}, ErrEmptyPrompt
	}

	return s.provider.Generate(ctx, prompt)
}
