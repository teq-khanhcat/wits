package ai

import (
	"strings"
	"testing"
)

func TestNewBotFromEnvDefaultsToFake(t *testing.T) {
	t.Setenv("AI_PROVIDER", "")
	t.Setenv("AI_API_KEY", "")

	bot, err := NewBotFromEnv()
	if err != nil {
		t.Fatalf("NewBotFromEnv() error = %v", err)
	}
	if _, ok := bot.(*Fake); !ok {
		t.Fatalf("NewBotFromEnv() returned %T, want *Fake", bot)
	}
}

func TestNewBotFromEnvRequiresKeyForGemini(t *testing.T) {
	t.Setenv("AI_PROVIDER", "gemini")
	t.Setenv("AI_API_KEY", "")

	bot, err := NewBotFromEnv()
	if bot != nil || err == nil || !strings.Contains(err.Error(), "AI_API_KEY") {
		t.Fatalf("NewBotFromEnv() = %T, %v; want clear missing-key error", bot, err)
	}
}

func TestNewBotFromEnvSelectsGemini(t *testing.T) {
	t.Setenv("AI_PROVIDER", "gemini")
	t.Setenv("AI_API_KEY", "test-secret")
	t.Setenv("AI_MODEL", "")
	t.Setenv("AI_BASE_URL", "https://example.test/v1beta")

	bot, err := NewBotFromEnv()
	if err != nil {
		t.Fatalf("NewBotFromEnv() error = %v", err)
	}
	provider, ok := bot.(*Gemini)
	if !ok {
		t.Fatalf("NewBotFromEnv() returned %T, want *Gemini", bot)
	}
	if provider.model != defaultModel {
		t.Fatalf("provider model = %q, want %q", provider.model, defaultModel)
	}
}

func TestNewBotFromEnvRejectsUnknownProvider(t *testing.T) {
	t.Setenv("AI_PROVIDER", "unknown")

	if bot, err := NewBotFromEnv(); bot != nil || err == nil {
		t.Fatalf("NewBotFromEnv() = %T, %v; want configuration error", bot, err)
	}
}
