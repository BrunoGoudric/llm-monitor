package services

import (
	"context"
	"errors"
	"testing"

	"llm-monitor/internal/providers"
)

func TestChatService_Execute_Success(t *testing.T) {
	// Arrange
	provider := providers.NewMockProvider()
	service := NewChatService(provider)
	prompt := "Olá"

	// Act
	response, err := service.Execute(
		context.Background(),
		prompt,
	)

	// Assert
	if err != nil {
		t.Fatalf("Erro inesperado: %v", err)
	}

	if response.Message != "Você enviou: Olá" {
		t.Errorf("Resposta incorreta: %s", response.Message)
	}

	if response.Model != "mock" {
		t.Errorf("Modelo incorreto: %s", response.Model)
	}

	if response.Provider != "mock" {
		t.Errorf("Provider incorreto: %s", response.Provider)
	}
}

func TestChatService_Execute_EmptyPrompt(t *testing.T) {
	// Arrange
	provider := providers.NewMockProvider()
	service := NewChatService(provider)

	// Act
	_, err := service.Execute(
		context.Background(),
		"",
	)

	// Assert
	if !errors.Is(err, ErrEmptyPrompt) {
		t.Errorf("Esperado ErrEmptyPrompt, recebido: %v", err)
	}
}

func TestChatService_Execute_WhitespacePrompt(t *testing.T) {
	// Arrange
	provider := providers.NewMockProvider()
	service := NewChatService(provider)

	// Act
	_, err := service.Execute(
		context.Background(),
		"   ",
	)

	// Assert
	if !errors.Is(err, ErrEmptyPrompt) {
		t.Errorf("Esperado ErrEmptyPrompt, recebido: %v", err)
	}
}
