package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/teq-khanhcat/wits/backend/internal/game"
	"github.com/teq-khanhcat/wits/backend/internal/session"
)

func TestRunRejectsMissingGeminiKeyBeforeDatabaseSetup(t *testing.T) {
	t.Setenv("AI_PROVIDER", "gemini")
	t.Setenv("AI_API_KEY", "")
	t.Setenv("DATABASE_URL", "")

	if err := run(context.Background()); err == nil || !strings.Contains(err.Error(), "AI_API_KEY") {
		t.Fatalf("run() error = %v; want missing Gemini key error before database setup", err)
	}
}

func TestRunRejectsInvalidDatabaseURLWithoutRevealingCredentials(t *testing.T) {
	t.Setenv("AI_PROVIDER", "fake")
	t.Setenv("DATABASE_URL", "postgres://user:private-password@localhost:invalid/wits")
	t.Setenv("API_ADDR", "127.0.0.1:8080")
	t.Setenv("SESSION_COOKIE_SECURE", "false")

	err := run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("run() error = %v; want database configuration error", err)
	}
	if strings.Contains(err.Error(), "private-password") {
		t.Fatalf("run() error exposed credentials: %v", err)
	}
}

func TestHTTPHandlerWrapsGameRoutesButNotHealthCheck(t *testing.T) {
	registry := &testRegistry{}
	service := &testService{}
	handler, err := newHTTPHandler(service, registry, false, "http://localhost:3000")
	if err != nil {
		t.Fatal(err)
	}

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusNoContent || registry.created != 0 || len(health.Result().Cookies()) != 0 {
		t.Fatalf("health response = %d, created sessions = %d; health must not create a session",
			health.Code, registry.created)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/game", nil))
	if response.Code != http.StatusNotFound || registry.created != 1 || service.sessionID == "" {
		t.Fatalf("game response = %d, created sessions = %d, service session ID = %q",
			response.Code, registry.created, service.sessionID)
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != session.CookieName || !cookies[0].HttpOnly || cookies[0].Secure {
		t.Fatalf("game response cookies = %+v; want local HttpOnly session cookie", cookies)
	}
}

func TestAPIHandlerAllowsConfiguredOriginAndRejectsOtherOrigins(t *testing.T) {
	registry := &testRegistry{}
	handler, err := newHTTPHandler(&testService{}, registry, false, "http://localhost:3000")
	if err != nil {
		t.Fatal(err)
	}

	preflight := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodOptions, "/api/game", nil)
	request.Header.Set("Origin", "http://localhost:3000")
	request.Header.Set("Access-Control-Request-Method", "POST")
	request.Header.Set("Access-Control-Request-Headers", "content-type")
	handler.ServeHTTP(preflight, request)
	if preflight.Code != http.StatusNoContent ||
		preflight.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" ||
		preflight.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("allowed preflight = %d, headers %v", preflight.Code, preflight.Header())
	}
	if registry.created != 0 {
		t.Fatal("CORS preflight created a game session")
	}

	rejected := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/api/game", strings.NewReader(`{"playerName":"Player"}`))
	request.Header.Set("Origin", "https://untrusted.example")
	handler.ServeHTTP(rejected, request)
	if rejected.Code != http.StatusForbidden || registry.created != 0 {
		t.Fatalf("rejected origin status = %d, created sessions = %d", rejected.Code, registry.created)
	}

	allowed := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/api/game", nil)
	request.Header.Set("Origin", "http://localhost:3000")
	handler.ServeHTTP(allowed, request)
	if allowed.Code != http.StatusNotFound ||
		allowed.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" ||
		allowed.Header().Get("Access-Control-Allow-Credentials") != "true" ||
		registry.created != 1 {
		t.Fatalf("allowed game request = %d, headers %v, created sessions %d",
			allowed.Code, allowed.Header(), registry.created)
	}
}

func TestValidateWebOriginRequiresAnHTTPOrigin(t *testing.T) {
	for _, origin := range []string{
		"",
		"localhost:3000",
		"http://localhost:3000/path",
		"https://user@example.com",
	} {
		if _, err := validateWebOrigin(origin); err == nil {
			t.Errorf("validateWebOrigin(%q) returned no error", origin)
		}
	}
	got, err := validateWebOrigin("https://wits.example")
	if err != nil || got != "https://wits.example" {
		t.Fatalf("validateWebOrigin() = %q, %v", got, err)
	}
}

func TestServeRespondsAndShutsDownOnCancellation(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{
		Handler: http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(http.StatusNoContent)
		}),
		ReadHeaderTimeout: time.Second,
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Errorf("close server: %v", err)
		}
	})
	done := make(chan error, 1)
	go func() { done <- serve(ctx, server, listener) }()

	client := &http.Client{Timeout: time.Second}
	response, err := client.Get("http://" + listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("server response = %d", response.StatusCode)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve() shutdown error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down after cancellation")
	}
}

type testRegistry struct {
	created int
}

func (registry *testRegistry) CreateSession(context.Context, string, [sha256.Size]byte) error {
	registry.created++
	return nil
}

func (*testRegistry) SessionIDByTokenHash(context.Context, [sha256.Size]byte) (string, bool, error) {
	return "", false, nil
}

type testService struct {
	sessionID string
}

func (*testService) Start(context.Context, string, string) (game.GameState, error) {
	return game.GameState{}, errors.New("unexpected game start")
}

func (service *testService) Resume(_ context.Context, sessionID string) (game.GameState, bool, error) {
	service.sessionID = sessionID
	return game.GameState{}, false, nil
}

func (*testService) SubmitDescription(context.Context, string, string) (game.GameState, error) {
	return game.GameState{}, errors.New("unexpected description submission")
}

func (*testService) SubmitStatement(context.Context, string, game.ActorID, string) (game.GameState, error) {
	return game.GameState{}, errors.New("unexpected statement submission")
}

func (*testService) SkipStatement(context.Context, string) (game.GameState, error) {
	return game.GameState{}, errors.New("unexpected statement skip")
}

func (*testService) SubmitVote(context.Context, string, game.ActorID) (game.GameState, error) {
	return game.GameState{}, errors.New("unexpected vote submission")
}

func (*testService) RetryBotTurn(context.Context, string) (game.GameState, error) {
	return game.GameState{}, errors.New("unexpected bot retry")
}

func (*testService) ContinueTieBreak(context.Context, string) (game.GameState, error) {
	return game.GameState{}, errors.New("unexpected tie-break continuation")
}
