package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"llm-monitor/internal/handlers"
	"llm-monitor/internal/models"
	"llm-monitor/internal/providers"
	"llm-monitor/internal/services"
)

// Cria um router com dependências controladas.
func setupTestRouter() *http.ServeMux {
	provider := providers.NewMockProvider()

	chatService := services.NewChatService(provider)

	chatHandler := handlers.NewChatHandler(chatService)

	return NewRouter(chatHandler)
}

// Testa a rota de health check.
func TestRouter_Health(t *testing.T) {
	// Arrange
	mux := setupTestRouter()

	req := httptest.NewRequest(
		http.MethodGet,
		"/health",
		nil,
	)

	rec := httptest.NewRecorder()

	// Act
	mux.ServeHTTP(rec, req)

	// Assert
	if rec.Code != http.StatusOK {
		t.Errorf(
			"Esperado status 200, recebido: %d",
			rec.Code,
		)
	}

	var response map[string]string

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("Erro ao decodificar resposta: %v", err)
	}

	if response["status"] != "online" {
		t.Errorf("Status incorreto: %s", response["status"])
	}

	if response["service"] != "llm-monitor" {
		t.Errorf("Serviço incorreto: %s", response["service"])
	}
}

// Testa o fluxo completo da rota de chat.
func TestRouter_Chat(t *testing.T) {
	// Arrange
	mux := setupTestRouter()

	body := strings.NewReader(
		`{"prompt":"Hello"}`,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/chat",
		body,
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	rec := httptest.NewRecorder()

	// Act
	mux.ServeHTTP(rec, req)

	// Assert
	if rec.Code != http.StatusOK {
		t.Fatalf(
			"Esperado status 200, recebido: %d",
			rec.Code,
		)
	}

	var response models.ChatResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("Erro ao decodificar resposta: %v", err)
	}

	if response.Message != "Você enviou: Hello" {
		t.Errorf("Mensagem incorreta: %s", response.Message)
	}

	if response.Provider != "mock" {
		t.Errorf("Provider incorreto: %s", response.Provider)
	}

	if response.Model != "mock" {
		t.Errorf("Modelo incorreto: %s", response.Model)
	}
}

// Testa métodos HTTP não permitidos.
func TestRouter_MethodNotAllowed(t *testing.T) {
	mux := setupTestRouter()

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{
			"PostHealth",
			http.MethodPost,
			"/health",
		},
		{
			"GetChat",
			http.MethodGet,
			"/chat",
		},
		{
			"DeleteChat",
			http.MethodDelete,
			"/chat",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				tt.method,
				tt.path,
				nil,
			)

			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf(
					"Esperado status 405, recebido: %d",
					rec.Code,
				)
			}
		})
	}
}

// Testa uma rota inexistente.
func TestRouter_NotFound(t *testing.T) {
	mux := setupTestRouter()

	req := httptest.NewRequest(
		http.MethodGet,
		"/invalid",
		nil,
	)

	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf(
			"Esperado status 404, recebido: %d",
			rec.Code,
		)
	}
}

// Testa requisições inválidas.
func TestRouter_BadRequest(t *testing.T) {
	mux := setupTestRouter()

	tests := []struct {
		name string
		body string
	}{
		{
			"InvalidJSON",
			`{"prompt":`,
		},
		{
			"EmptyPrompt",
			`{"prompt":""}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodPost,
				"/chat",
				strings.NewReader(tt.body),
			)

			req.Header.Set(
				"Content-Type",
				"application/json",
			)

			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf(
					"Esperado status 400, recebido: %d",
					rec.Code,
				)
			}
		})
	}
}
