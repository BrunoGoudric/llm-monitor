package providers

import (
	"context"
	"errors"
	"strings"
	"testing"

	"google.golang.org/genai"
)

// Fake utilizado para simular o SDK do Gemini.
type fakeContentGenerator struct {
	response *genai.GenerateContentResponse
	err      error
}

func (f *fakeContentGenerator) GenerateContent(
	ctx context.Context,
	model string,
	contents []*genai.Content,
	config *genai.GenerateContentConfig,
) (*genai.GenerateContentResponse, error) {
	return f.response, f.err
}

var _ ContentGenerator = (*fakeContentGenerator)(nil)

// Função auxiliar para criar respostas simuladas.
func newFakeGeminiResponse(
	message string,
) *genai.GenerateContentResponse {
	return &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{
			{
				Content: &genai.Content{
					Parts: []*genai.Part{
						{
							Text: message,
						},
					},
				},
			},
		},
	}
}

// Testa chaves de API inválidas.
func TestNewGeminiProvider_InvalidAPIKey(t *testing.T) {
	tests := []struct {
		name   string
		apiKey string
	}{
		{"EmptyAPIKey", ""},
		{"WhitespaceAPIKey", "   "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewGeminiProvider(
				context.Background(),
				tt.apiKey,
				"test-model",
			)

			if err == nil {
				t.Fatal("Esperado um erro")
			}

			if provider != nil {
				t.Error("Esperado provider nulo")
			}

			if err.Error() != "GEMINI_API_KEY não configurada" {
				t.Errorf("Erro incorreto: %v", err)
			}
		})
	}
}

// Testa uma resposta bem-sucedida.
func TestGeminiProvider_Generate_Success(t *testing.T) {
	// Arrange
	generator := &fakeContentGenerator{
		response: newFakeGeminiResponse("Hello World"),
	}

	provider := &GeminiProvider{
		generator: generator,
		model:     "test-model",
	}

	// Act
	response, err := provider.Generate(
		context.Background(),
		"Hello",
	)

	// Assert
	if err != nil {
		t.Fatalf("Erro inesperado: %v", err)
	}

	if response.Message != "Hello World" {
		t.Errorf("Mensagem incorreta: %s", response.Message)
	}

	if response.Model != "test-model" {
		t.Errorf("Modelo incorreto: %s", response.Model)
	}

	if response.Provider != "gemini" {
		t.Errorf("Provider incorreto: %s", response.Provider)
	}

	if response.DurationMs < 0 {
		t.Error("Duração não pode ser negativa")
	}

	if response.Usage != nil {
		t.Error("Esperado Usage nulo")
	}
}

// Testa a contabilização de tokens.
func TestGeminiProvider_Generate_WithTokenUsage(t *testing.T) {
	// Arrange
	fakeResponse := newFakeGeminiResponse("Hello World")

	fakeResponse.UsageMetadata =
		&genai.GenerateContentResponseUsageMetadata{
			PromptTokenCount:     10,
			CandidatesTokenCount: 20,
			TotalTokenCount:      30,
		}

	generator := &fakeContentGenerator{
		response: fakeResponse,
	}

	provider := &GeminiProvider{
		generator: generator,
		model:     "test-model",
	}

	// Act
	response, err := provider.Generate(
		context.Background(),
		"Hello",
	)

	// Assert
	if err != nil {
		t.Fatalf("Erro inesperado: %v", err)
	}

	if response.Usage == nil {
		t.Fatal("Esperadas informações de tokens")
	}

	if response.Usage.InputTokens != 10 {
		t.Errorf(
			"InputTokens incorreto: %d",
			response.Usage.InputTokens,
		)
	}

	if response.Usage.OutputTokens != 20 {
		t.Errorf(
			"OutputTokens incorreto: %d",
			response.Usage.OutputTokens,
		)
	}

	if response.Usage.TotalTokens != 30 {
		t.Errorf(
			"TotalTokens incorreto: %d",
			response.Usage.TotalTokens,
		)
	}
}

// Testa quando o SDK retorna uma resposta nula.
func TestGeminiProvider_Generate_NilResponse(t *testing.T) {
	generator := &fakeContentGenerator{
		response: nil,
	}

	provider := &GeminiProvider{
		generator: generator,
		model:     "test-model",
	}

	_, err := provider.Generate(
		context.Background(),
		"Hello",
	)

	if err == nil {
		t.Fatal("Esperado um erro")
	}

	if err.Error() != "resposta do Gemini indisponível" {
		t.Errorf("Erro incorreto: %v", err)
	}
}

// Testa respostas vazias.
func TestGeminiProvider_Generate_EmptyResponse(t *testing.T) {
	tests := []struct {
		name    string
		message string
	}{
		{"EmptyMessage", ""},
		{"WhitespaceMessage", "   "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := &fakeContentGenerator{
				response: newFakeGeminiResponse(tt.message),
			}

			provider := &GeminiProvider{
				generator: generator,
				model:     "test-model",
			}

			_, err := provider.Generate(
				context.Background(),
				"Hello",
			)

			if err == nil {
				t.Fatal("Esperado um erro")
			}

			if err.Error() != "Gemini retornou uma resposta vazia" {
				t.Errorf("Erro incorreto: %v", err)
			}
		})
	}
}

// Testa falhas retornadas pelo SDK.
func TestGeminiProvider_Generate_SDKError(t *testing.T) {
	// Arrange
	expectedError := errors.New("provider unavailable")

	generator := &fakeContentGenerator{
		err: expectedError,
	}

	provider := &GeminiProvider{
		generator: generator,
		model:     "test-model",
	}

	// Act
	_, err := provider.Generate(
		context.Background(),
		"Hello",
	)

	// Assert
	if !errors.Is(err, expectedError) {
		t.Errorf("Erro incorreto: %v", err)
	}

	if err == nil || !strings.Contains(
		err.Error(),
		"erro na requisição ao Gemini",
	) {
		t.Errorf("Mensagem de erro incorreta: %v", err)
	}
}

func TestNewGeminiProvider_Success(t *testing.T) {
	// Arrange
	ctx := context.Background()

	// Act
	provider, err := NewGeminiProvider(
		ctx,
		"fake-api-key",
		"test-model",
	)

	// Assert
	if err != nil {
		t.Fatalf("Erro inesperado: %v", err)
	}

	if provider == nil {
		t.Fatal("Esperado um provider válido")
	}

	if provider.generator == nil {
		t.Error("Generator não inicializado")
	}

	if provider.model != "test-model" {
		t.Errorf("Modelo incorreto: %s", provider.model)
	}
}

type contextAwareGenerator struct{}

func (g *contextAwareGenerator) GenerateContent(
	ctx context.Context,
	model string,
	contents []*genai.Content,
	config *genai.GenerateContentConfig,
) (*genai.GenerateContentResponse, error) {

	<-ctx.Done()

	return nil, ctx.Err()
}

var _ ContentGenerator = (*contextAwareGenerator)(nil)

func TestGeminiProvider_Generate_ContextCanceled(t *testing.T) {
	// Arrange
	provider := &GeminiProvider{
		generator: &contextAwareGenerator{},
		model:     "test-model",
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	// Act
	_, err := provider.Generate(ctx, "Hello")

	// Assert
	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"Esperado context.Canceled, recebido: %v",
			err,
		)
	}
}

func TestGeminiProvider_Generate_Timeout(t *testing.T) {
	// Arrange
	provider := &GeminiProvider{
		generator: &contextAwareGenerator{},
		model:     "test-model",
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		0,
	)

	defer cancel()

	// Act
	_, err := provider.Generate(ctx, "Hello")

	// Assert
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf(
			"Esperado context.DeadlineExceeded, recebido: %v",
			err,
		)
	}
}
