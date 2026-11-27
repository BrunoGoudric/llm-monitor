package router

import (
	"llm-monitor/internal/handlers"
	"net/http"
)

func NewRouter(
	chatHandler *handlers.ChatHandler,
) *http.ServeMux {

	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /health",
		handlers.HealthHandler,
	)

	mux.HandleFunc(
		"POST /chat",
		chatHandler.Handle,
	)

	return mux
}
