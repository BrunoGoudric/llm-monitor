package config

import (
	"testing"
)

// Testa o carregamento dos valores padrão.
func TestLoad_DefaultValues(t *testing.T) {
	// Arrange
	t.Setenv("PORT", "")
	t.Setenv("LLM_PROVIDER", "")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GEMINI_MODEL", "")

	// Act
	cfg := Load()

	// Assert
	if cfg.Port != "8080" {
		t.Errorf(
			"Porta esperada: 8080, recebida: %s",
			cfg.Port,
		)
	}

	if cfg.LLMProvider != "mock" {
		t.Errorf(
			"Provider esperado: mock, recebido: %s",
			cfg.LLMProvider,
		)
	}

	if cfg.GeminiAPIKey != "" {
		t.Error("Esperada uma API Key vazia")
	}

	if cfg.GeminiModel != "" {
		t.Errorf(
			"Esperado modelo vazio, recebido: %s",
			cfg.GeminiModel,
		)
	}
}

// Testa configurações personalizadas.
func TestLoad_CustomValues(t *testing.T) {
	// Arrange
	t.Setenv("PORT", "3000")
	t.Setenv("LLM_PROVIDER", "gemini")
	t.Setenv("GEMINI_API_KEY", "fake-api-key")
	t.Setenv("GEMINI_MODEL", "test-model")

	// Act
	cfg := Load()

	// Assert
	expected := Config{
		Port:         "3000",
		LLMProvider:  "gemini",
		GeminiAPIKey: "fake-api-key",
		GeminiModel:  "test-model",
	}

	if cfg != expected {
		t.Error("Configuração carregada incorretamente")
	}
}

// Testa o comportamento da função getEnv.
func TestGetEnv(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		fallback string
		expected string
	}{
		{
			name:     "ExistingValue",
			value:    "custom-value",
			fallback: "default-value",
			expected: "custom-value",
		},
		{
			name:     "EmptyValue",
			value:    "",
			fallback: "default-value",
			expected: "default-value",
		},
		{
			name:     "EmptyFallback",
			value:    "",
			fallback: "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			t.Setenv("TEST_CONFIG_VALUE", tt.value)

			// Act
			result := getEnv(
				"TEST_CONFIG_VALUE",
				tt.fallback,
			)

			// Assert
			if result != tt.expected {
				t.Errorf(
					"Esperado: %q, recebido: %q",
					tt.expected,
					result,
				)
			}
		})
	}
}
