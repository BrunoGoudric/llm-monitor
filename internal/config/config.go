package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	LLMProvider  string
	GeminiAPIKey string
	GeminiModel  string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port:         getEnv("PORT", "8080"),
		LLMProvider:  getEnv("LLM_PROVIDER", "mock"),
		GeminiAPIKey: os.Getenv("GEMINI_API_KEY"),
		GeminiModel:  getEnv("GEMINI_MODEL", ""),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
