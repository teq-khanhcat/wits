package ai

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	providerFake     = "fake"
	providerGemini   = "gemini"
	defaultModel     = "gemini-3.5-flash-lite"
	defaultGeminiRPM = 5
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
		rpm := defaultGeminiRPM
		if value := strings.TrimSpace(os.Getenv("AI_REQUESTS_PER_MINUTE")); value != "" {
			var err error
			rpm, err = strconv.Atoi(value)
			if err != nil || rpm < 1 || rpm > 1000 {
				return nil, errors.New("AI_REQUESTS_PER_MINUTE must be an integer between 1 and 1000")
			}
		}
		bot, err := NewGemini(apiKey, os.Getenv("AI_MODEL"), os.Getenv("AI_BASE_URL"))
		if err != nil {
			return nil, err
		}
		bot.interval = time.Minute/time.Duration(rpm) + time.Millisecond
		return bot, nil
	default:
		return nil, errors.New("AI_PROVIDER must be fake or gemini")
	}
}
