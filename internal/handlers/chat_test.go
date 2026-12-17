package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"llm-monitor/internal/models"
	"llm-monitor/internal/providers"
	"llm-monitor/internal/services"
)

// Teste de requisição bem-sucedida.
func TestChatHandler_Success(t *testing.T) {
	// Arrange
	provider := providers.NewMockProvider()
	service := services.NewChatService(provider)
	handler := NewChatHandler(service)

	body := strings.NewReader(`{"prompt":"Hello"}`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/chat",
		body,
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	// Act
	handler.Handle(recorder, request)

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"Esperado status %d, recebido %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	var response models.ChatResponse

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("Erro ao decodificar resposta: %v", err)
	}

	if !strings.HasSuffix(response.Message, "Hello") {
		t.Errorf("Mensagem incorreta: %s", response.Message)
	}

	if response.Model != "mock" {
		t.Errorf("Modelo incorreto: %s", response.Model)
	}

	if response.Provider != "mock" {
		t.Errorf("Provider incorreto: %s", response.Provider)
	}

	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type incorreto")
	}
}

// Teste de JSON inválido.
func TestChatHandler_InvalidJSON(t *testing.T) {
	// Arrange
	provider := providers.NewMockProvider()
	service := services.NewChatService(provider)
	handler := NewChatHandler(service)

	body := strings.NewReader(`{"prompt":`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/chat",
		body,
	)

	recorder := httptest.NewRecorder()

	// Act
	handler.Handle(recorder, request)

	// Assert
	if recorder.Code != http.StatusBadRequest {
		t.Errorf(
			"Esperado status %d, recebido %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}

	var response map[string]string

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("Erro ao decodificar resposta: %v", err)
	}

	if response["error"] == "" {
		t.Error("Esperada uma mensagem de erro")
	}
}

// Testes de prompts inválidos utilizando Table-Driven Tests.
func TestChatHandler_InvalidPrompt(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "EmptyPrompt",
			body: `{"prompt":""}`,
		},
		{
			name: "WhitespacePrompt",
			body: `{"prompt":"   "}`,
		},
		{
			name: "MissingPrompt",
			body: `{}`,
		},
		{
			name: "NullPrompt",
			body: `{"prompt":null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			provider := providers.NewMockProvider()
			service := services.NewChatService(provider)
			handler := NewChatHandler(service)

			request := httptest.NewRequest(
				http.MethodPost,
				"/chat",
				strings.NewReader(tt.body),
			)

			recorder := httptest.NewRecorder()

			// Act
			handler.Handle(recorder, request)

			// Assert
			if recorder.Code != http.StatusBadRequest {
				t.Errorf(
					"Esperado status %d, recebido %d",
					http.StatusBadRequest,
					recorder.Code,
				)
			}

			var response map[string]string

			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("Erro ao decodificar resposta: %v", err)
			}

			if response["error"] != services.ErrEmptyPrompt.Error() {
				t.Errorf(
					"Mensagem de erro incorreta: %s",
					response["error"],
				)
			}
		})
	}
}

// Provider utilizado para simular falhas.
type failingProvider struct{}

func (p *failingProvider) Generate(
	ctx context.Context,
	prompt string,
) (models.ChatResponse, error) {
	return models.ChatResponse{},
		errors.New("provider unavailable")
}

// Teste de falha do provedor de IA.
func TestChatHandler_ProviderError(t *testing.T) {
	// Arrange
	provider := &failingProvider{}
	service := services.NewChatService(provider)
	handler := NewChatHandler(service)

	request := httptest.NewRequest(
		http.MethodPost,
		"/chat",
		strings.NewReader(`{"prompt":"Hello"}`),
	)

	recorder := httptest.NewRecorder()

	// Act
	handler.Handle(recorder, request)

	// Assert
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf(
			"Esperado status %d, recebido %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}

	var response map[string]string

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("Erro ao decodificar resposta: %v", err)
	}

	if response["error"] != "Erro interno do servidor" {
		t.Errorf(
			"Mensagem de erro incorreta: %s",
			response["error"],
		)
	}
}
