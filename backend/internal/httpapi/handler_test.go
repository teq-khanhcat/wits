package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/game"
	"github.com/teq-khanhcat/wits/backend/internal/session"
)

type handlerTestService struct {
	state            game.GameState
	found            bool
	lastSessionID    string
	startCalls       int
	playerName       string
	descriptionCalls int
	voteCalls        int
	retryCalls       int
	continueCalls    int
	retryErr         error
}

func (service *handlerTestService) Start(
	_ context.Context,
	sessionID, playerName string,
) (game.GameState, error) {
	service.lastSessionID = sessionID
	service.startCalls++
	service.playerName = playerName
	return service.state, nil
}

func (service *handlerTestService) Resume(
	_ context.Context,
	sessionID string,
) (game.GameState, bool, error) {
	service.lastSessionID = sessionID
	return service.state, service.found, nil
}

func (service *handlerTestService) SubmitDescription(
	_ context.Context,
	sessionID, _ string,
) (game.GameState, error) {
	service.lastSessionID = sessionID
	service.descriptionCalls++
	return service.state, nil
}

func (service *handlerTestService) SubmitVote(
	_ context.Context,
	sessionID string,
	_ game.ActorID,
) (game.GameState, error) {
	service.lastSessionID = sessionID
	service.voteCalls++
	return service.state, nil
}

func (service *handlerTestService) RetryBotTurn(
	_ context.Context,
	sessionID string,
) (game.GameState, error) {
	service.lastSessionID = sessionID
	service.retryCalls++
	return service.state, service.retryErr
}

func (service *handlerTestService) ContinueTieBreak(
	_ context.Context,
	sessionID string,
) (game.GameState, error) {
	service.lastSessionID = sessionID
	service.continueCalls++
	return service.state, nil
}

type handlerTestRegistry struct {
	sessions map[[sha256.Size]byte]string
}

func (registry *handlerTestRegistry) CreateSession(
	_ context.Context,
	id string,
	tokenHash [sha256.Size]byte,
) error {
	registry.sessions[tokenHash] = id
	return nil
}

func (registry *handlerTestRegistry) SessionIDByTokenHash(
	_ context.Context,
	tokenHash [sha256.Size]byte,
) (string, bool, error) {
	id, found := registry.sessions[tokenHash]
	return id, found, nil
}

func TestHandlerDoesNotExposeSecretsBeforeGameEnds(t *testing.T) {
	state := projectionTestGame(t)
	service := &handlerTestService{state: state, found: true}
	handler := testHTTPHandler(t, service)

	requests := []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/api/game"},
		{method: http.MethodPost, path: "/api/game", body: `{"playerName":"Player"}`},
		{method: http.MethodPost, path: "/api/game/descriptions", body: `{"description":"clue"}`},
		{method: http.MethodPost, path: "/api/game/votes", body: `{"targetId":"bot-1"}`},
	}
	for _, testCase := range requests {
		response := serveTestRequest(handler, testCase.method, testCase.path, testCase.body)
		if response.Code != http.StatusOK {
			t.Fatalf("%s %s status = %d, body %s", testCase.method, testCase.path, response.Code, response.Body)
		}
		body := response.Body.String()
		if !strings.Contains(body, `"playerWord":"player-word"`) {
			t.Errorf("%s %s omitted player's word: %s", testCase.method, testCase.path, body)
		}
		if strings.Contains(body, `"role"`) {
			t.Errorf("%s %s leaked a role: %s", testCase.method, testCase.path, body)
		}
		for _, actor := range state.Actors[1:] {
			if strings.Contains(body, state.Secrets[actor.ID].Word) {
				t.Errorf("%s %s leaked %q's word: %s", testCase.method, testCase.path, actor.ID, body)
			}
		}
		if service.lastSessionID == "" {
			t.Errorf("%s %s did not use the cookie-backed session context", testCase.method, testCase.path)
		}
	}

	if service.startCalls != 1 || service.playerName != "Player" ||
		service.descriptionCalls != 1 || service.voteCalls != 1 {
		t.Fatalf("calls = start %d (%q), descriptions %d, votes %d",
			service.startCalls, service.playerName, service.descriptionCalls, service.voteCalls)
	}
}

func TestHandlerRejectsEmptyPlayerNameBeforeStartingGame(t *testing.T) {
	service := &handlerTestService{}
	handler := testHTTPHandler(t, service)

	response := serveTestRequest(handler, http.MethodPost, "/api/game", `{"playerName":"  "}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("POST status = %d, want %d; body %s",
			response.Code, http.StatusBadRequest, response.Body)
	}
	if service.startCalls != 0 {
		t.Fatalf("Start() called %d times for an empty player name", service.startCalls)
	}
}

func TestHandlerRevealsAllActorSecretsInFinishedResult(t *testing.T) {
	state := projectionTestGame(t)
	state.Phase = game.PhaseFinished
	state.Outcome = &game.GameOutcome{
		Winner: game.TeamCivilians, EliminatedActorID: "bot-1",
	}
	service := &handlerTestService{state: state, found: true}
	handler := testHTTPHandler(t, service)

	response := serveTestRequest(handler, http.MethodGet, "/api/game", "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET /api/game status = %d, body %s", response.Code, response.Body)
	}
	var view GameView
	if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
		t.Fatalf("decode game view: %v", err)
	}
	if view.Result == nil || len(view.Result.Actors) != game.ActorCount {
		t.Fatalf("completed result = %+v, want all %d actors", view.Result, game.ActorCount)
	}
	for index, actor := range state.Actors {
		resultActor := view.Result.Actors[index]
		secret := state.Secrets[actor.ID]
		if resultActor.Role != secret.Role || resultActor.Word != secret.Word {
			t.Errorf("result for %q = %+v, want role %q and word %q",
				actor.ID, resultActor, secret.Role, secret.Word)
		}
	}
}

func TestHandlerRejectsActorIdentityInActionPayload(t *testing.T) {
	service := &handlerTestService{state: projectionTestGame(t), found: true}
	handler := testHTTPHandler(t, service)

	response := serveTestRequest(
		handler,
		http.MethodPost,
		"/api/game/descriptions",
		`{"description":"clue","actorId":"bot-1"}`,
	)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("POST status = %d, want %d; body %s", response.Code, http.StatusBadRequest, response.Body)
	}
	if service.descriptionCalls != 0 {
		t.Fatal("service received an action with a client-supplied actor identity")
	}
}

func TestHandlerReportsBotProviderFailureWithoutExposingProviderDetails(t *testing.T) {
	service := &handlerTestService{
		retryErr: fmt.Errorf("%w: private bot word", ai.ErrProvider),
	}
	handler := testHTTPHandler(t, service)

	response := serveTestRequest(handler, http.MethodPost, "/api/game/bots/retry", "")
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("POST retry status = %d, want %d; body %s",
			response.Code, http.StatusServiceUnavailable, response.Body)
	}
	if strings.Contains(response.Body.String(), "private bot word") {
		t.Fatalf("retry response exposed provider details: %s", response.Body)
	}
	if !strings.Contains(response.Body.String(), `"code":"bot_unavailable"`) ||
		!strings.Contains(response.Body.String(), "Retry the bot turn.") {
		t.Fatalf("retry response does not explain manual retry: %s", response.Body)
	}
	if service.retryCalls != 1 || service.lastSessionID == "" {
		t.Fatalf("retry calls = %d, session ID = %q", service.retryCalls, service.lastSessionID)
	}
}

func TestHandlerContinuesTieBreakForCurrentSession(t *testing.T) {
	service := &handlerTestService{state: projectionTestGame(t)}
	handler := testHTTPHandler(t, service)

	response := serveTestRequest(handler, http.MethodPost, "/api/game/tiebreak/continue", "")
	if response.Code != http.StatusOK {
		t.Fatalf("POST continue status = %d, want %d; body %s",
			response.Code, http.StatusOK, response.Body)
	}
	if service.continueCalls != 1 || service.lastSessionID == "" {
		t.Fatalf("continue calls = %d, session ID = %q", service.continueCalls, service.lastSessionID)
	}
}

func testHTTPHandler(t *testing.T, service GameService) http.Handler {
	t.Helper()
	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}
	registry := &handlerTestRegistry{sessions: make(map[[sha256.Size]byte]string)}
	manager, err := session.NewManager(registry, false)
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}
	return manager.Wrap(handler)
}

func serveTestRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
