package models

type ChatRequest struct {
	Prompt string `json:"prompt"`
}

type ChatResponse struct {
	Message string `json:"message"`
	Model   string `json:"model"`
}
