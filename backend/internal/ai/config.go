package ai

import (
	"errors"
	"os"
	"strings"
)

const (
	providerFake   = "fake"
	providerGemini = "gemini"
	defaultModel   = "gemini-3.5-flash-lite"
)

// NewBotFromEnv selects the configured provider. An unset AI_PROVIDER uses the
// fake so local tests and development never require external credentials.
func NewBotFromEnv() (Bot, error) {
	provider := strings.TrimSpace(os.Getenv("AI_PROVIDER"))
	if provider == "" {
		provider = providerFake
	}

	switch provider {
	case providerFake:
		return &Fake{}, nil
	case providerGemini:
		apiKey := strings.TrimSpace(os.Getenv("AI_API_KEY"))
		if apiKey == "" {
			return nil, errors.New("AI_API_KEY is required when AI_PROVIDER=gemini")
		}
		return NewGemini(apiKey, os.Getenv("AI_MODEL"), os.Getenv("AI_BASE_URL"))
	default:
		return nil, errors.New("AI_PROVIDER must be fake or gemini")
	}
}
