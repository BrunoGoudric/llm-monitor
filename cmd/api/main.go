package main

import (
	"log"
	"net/http"
	"time"

	"llm-monitor/internal/handlers"
	"llm-monitor/internal/providers"
	"llm-monitor/internal/router"
	"llm-monitor/internal/services"
)

func main() {
	provider := providers.NewMockProvider()

	chatService := services.NewChatService(provider)

	chatHandler := handlers.NewChatHandler(chatService)

	mux := router.NewRouter(chatHandler)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Servidor rodando na porta 8080")

	log.Fatal(server.ListenAndServe())
}
