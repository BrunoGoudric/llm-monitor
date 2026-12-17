package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler_Success(t *testing.T) {
	// Arrange
	request := httptest.NewRequest(
		http.MethodGet,
		"/health",
		nil,
	)

	recorder := httptest.NewRecorder()

	// Act
	HealthHandler(recorder, request)

	// Assert
	if recorder.Code != http.StatusOK {
		t.Errorf(
			"Esperado status %d, recebido %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type incorreto")
	}

	var response map[string]string

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("Erro ao decodificar resposta: %v", err)
	}

	if response["status"] != "online" {
		t.Errorf("Status incorreto: %s", response["status"])
	}

	if response["service"] != "llm-monitor" {
		t.Errorf("Serviço incorreto: %s", response["service"])
	}
}
