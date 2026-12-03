package providers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"llm-monitor/internal/models"

	"google.golang.org/genai"
)

type GeminiProvider struct {
	client *genai.Client
	model  string
}

func NewGeminiProvider(
	ctx context.Context,
	apiKey string,
	model string,
) (*GeminiProvider, error) {

	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("GEMINI_API_KEY não configurada")
	}

	client, err := genai.NewClient(
		ctx,
		&genai.ClientConfig{
			APIKey:  apiKey,
			Backend: genai.BackendGeminiAPI,
		},
	)

	if err != nil {
		return nil, fmt.Errorf(
			"erro ao inicializar Gemini: %w", err,
		)
	}

	return &GeminiProvider{
		client: client,
		model:  model,
	}, nil
}

func (p *GeminiProvider) Generate(
	ctx context.Context,
	prompt string,
) (models.ChatResponse, error) {

	ctx, cancel := context.WithTimeout(
		ctx,
		30*time.Second,
	)
	defer cancel()

	start := time.Now()

	result, err := p.client.Models.GenerateContent(
		ctx,
		p.model,
		genai.Text(prompt),
		nil,
	)

	duration := time.Since(start).Milliseconds()

	if err != nil {
		return models.ChatResponse{}, fmt.Errorf(
			"erro na requisição ao Gemini: %w", err,
		)
	}

	if result == nil {
		return models.ChatResponse{},
			errors.New("resposta do Gemini indisponível")
	}

	message := result.Text()

	if strings.TrimSpace(message) == "" {
		return models.ChatResponse{},
			errors.New("Gemini retornou uma resposta vazia")
	}

	response := models.ChatResponse{
		Message:    message,
		Model:      p.model,
		Provider:   "gemini",
		DurationMs: duration,
	}

	if result.UsageMetadata != nil {
		response.Usage = &models.TokenUsage{
			InputTokens:  result.UsageMetadata.PromptTokenCount,
			OutputTokens: result.UsageMetadata.CandidatesTokenCount,
			TotalTokens:  result.UsageMetadata.TotalTokenCount,
		}
	}

	return response, nil
}

var _ LLMProvider = (*GeminiProvider)(nil)
