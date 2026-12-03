package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"llm-monitor/internal/config"
	"llm-monitor/internal/handlers"
	"llm-monitor/internal/providers"
	"llm-monitor/internal/router"
	"llm-monitor/internal/services"
)

func main() {
	cfg := config.Load()

	var provider providers.LLMProvider

	switch cfg.LLMProvider {

	case "gemini":
		geminiProvider, err := providers.NewGeminiProvider(
			context.Background(),
			cfg.GeminiAPIKey,
			cfg.GeminiModel,
		)

		if err != nil {
			log.Fatal(err)
		}

		provider = geminiProvider

	case "mock":
		provider = providers.NewMockProvider()

	default:
		log.Fatalf(
			"Provedor não suportado: %s",
			cfg.LLMProvider,
		)
	}

	chatService := services.NewChatService(provider)

	chatHandler := handlers.NewChatHandler(chatService)

	mux := router.NewRouter(chatHandler)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Provider: %s", cfg.LLMProvider)
	log.Printf("Servidor rodando na porta %s", cfg.Port)

	log.Fatal(server.ListenAndServe())
}
