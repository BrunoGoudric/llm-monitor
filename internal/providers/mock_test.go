package providers

import (
	"context"
	"errors"
	"testing"

	"llm-monitor/internal/models"
)

// Verifica a criação do MockProvider.
func TestNewMockProvider(t *testing.T) {
	// Arrange e Act
	provider := NewMockProvider()

	// Assert
	if provider == nil {
		t.Fatal("Esperado um provider válido")
	}
}

// Verifica a geração de uma resposta.
func TestMockProvider_Generate_Success(t *testing.T) {
	// Arrange
	provider := NewMockProvider()
	prompt := "Hello"

	// Act
	response, err := provider.Generate(
		context.Background(),
		prompt,
	)

	// Assert
	if err != nil {
		t.Fatalf("Erro inesperado: %v", err)
	}

	if response.Message != "Você enviou: Hello" {
		t.Errorf("Mensagem incorreta: %s", response.Message)
	}

	if response.Model != "mock" {
		t.Errorf("Modelo incorreto: %s", response.Model)
	}

	if response.Provider != "mock" {
		t.Errorf("Provider incorreto: %s", response.Provider)
	}

	if response.DurationMs < 100 {
		t.Errorf(
			"Duração esperada de pelo menos 100ms, recebida: %dms",
			response.DurationMs,
		)
	}

	if response.Usage != nil {
		t.Error("MockProvider não deveria retornar tokens")
	}
}

// Verifica o cancelamento do contexto.
func TestMockProvider_Generate_ContextCanceled(t *testing.T) {
	// Arrange
	provider := NewMockProvider()

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	// Act
	response, err := provider.Generate(
		ctx,
		"Hello",
	)

	// Assert
	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"Esperado context.Canceled, recebido: %v",
			err,
		)
	}

	if response != (models.ChatResponse{}) {
		t.Error("Esperada uma resposta vazia")
	}
}

// Verifica o timeout do contexto.
func TestMockProvider_Generate_Timeout(t *testing.T) {
	// Arrange
	provider := NewMockProvider()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		0,
	)

	defer cancel()

	// Act
	response, err := provider.Generate(
		ctx,
		"Hello",
	)

	// Assert
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf(
			"Esperado context.DeadlineExceeded, recebido: %v",
			err,
		)
	}

	if response != (models.ChatResponse{}) {
		t.Error("Esperada uma resposta vazia")
	}
}
