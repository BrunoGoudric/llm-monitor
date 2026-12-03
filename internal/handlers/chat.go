package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"llm-monitor/internal/models"
	"llm-monitor/internal/services"
)

type ChatHandler struct {
	service *services.ChatService
}

func NewChatHandler(
	service *services.ChatService,
) *ChatHandler {
	return &ChatHandler{
		service: service,
	}
}

func (h *ChatHandler) Handle(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	var request models.ChatRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]string{
			"error": "JSON inválido",
		})
		return
	}

	response, err := h.service.Execute(
		r.Context(),
		request.Prompt,
	)
	if err != nil {
		if errors.Is(err, services.ErrEmptyPrompt) {
			w.WriteHeader(http.StatusBadRequest)

			json.NewEncoder(w).Encode(map[string]string{
				"error": err.Error(),
			})
			return
		}

		log.Printf("[ChatHandler] Erro ao executar chat: %v", err)

		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]string{
			"error": "Erro interno do servidor",
		})
		return
	}

	json.NewEncoder(w).Encode(response)
}
