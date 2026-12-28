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
	"time"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/app"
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
	statements       []string
	skipCalls        int
}

type snapshotTestService struct {
	*handlerTestService
	status app.BotTurnStatus
}

func (service *snapshotTestService) Snapshot(ctx context.Context, id string) (game.GameState, bool, app.BotTurnStatus, error) {
	state, found, err := service.Resume(ctx, id)
	return state, found, service.status, err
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

func (service *handlerTestService) SubmitStatement(
	_ context.Context,
	sessionID string,
	suspectID game.ActorID,
	text string,
) (game.GameState, error) {
	service.lastSessionID = sessionID
	service.statements = append(service.statements, string(suspectID)+":"+text)
	return service.state, nil
}

func (service *handlerTestService) SkipStatement(
	_ context.Context,
	sessionID string,
) (game.GameState, error) {
	service.lastSessionID = sessionID
	service.skipCalls++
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

func TestHandlerExplainsGeminiRateLimitAndQuotaFailures(t *testing.T) {
	for _, test := range []struct {
		name  string
		quota bool
		code  string
		text  string
	}{
		{name: "rate limit", code: "bot_rate_limited", text: "rate limiting"},
		{name: "quota", quota: true, code: "bot_quota_exceeded", text: "exceeded quota"},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := &handlerTestService{retryErr: fmt.Errorf("bot vote failed: %w", &ai.ProviderFailure{
				Reason: "Gemini quota exceeded", HTTPStatus: http.StatusTooManyRequests,
				Retryable: true, QuotaExceeded: test.quota, RetryAfter: 45500 * time.Millisecond,
			})}
			response := serveTestRequest(testHTTPHandler(t, service), http.MethodPost, "/api/game/bots/retry", "")
			if response.Code != http.StatusServiceUnavailable || response.Header().Get("Retry-After") != "46" {
				t.Fatalf("status = %d, Retry-After = %q; want 503, 46",
					response.Code, response.Header().Get("Retry-After"))
			}
			var body errorResponse
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Error.Code != test.code || !strings.Contains(body.Error.Message, test.text) ||
				!strings.Contains(body.Error.Message, "46 seconds") {
				t.Fatalf("error = %+v; want specific diagnosis and retry delay", body.Error)
			}
		})
	}
}

func TestHandlerProjectsBackgroundProgressAndSafeErrors(t *testing.T) {
	for _, endpoint := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/game", ""},
		{http.MethodPost, "/api/game", `{"playerName":"player"}`},
		{http.MethodPost, "/api/game/descriptions", `{"description":"clue"}`},
		{http.MethodPost, "/api/game/votes", `{"targetId":"bot-1"}`},
		{http.MethodPost, "/api/game/bots/retry", ""},
		{http.MethodPost, "/api/game/tiebreak/continue", ""},
	} {
		t.Run(endpoint.path, func(t *testing.T) {
			service := &snapshotTestService{
				handlerTestService: &handlerTestService{state: projectionTestGame(t), found: true},
				status:             app.BotTurnStatus{Running: true},
			}
			handler := testHTTPHandler(t, service)
			response := serveTestRequest(handler, endpoint.method, endpoint.path, endpoint.body)
			var view GameView
			if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
				t.Fatal(err)
			}
			if response.Code != http.StatusOK || view.BotTurn == nil || !view.BotTurn.Running ||
				view.AvailableActions.CanVote || view.AvailableActions.CanDescribe ||
				view.AvailableActions.CanRetryBotTurn || view.AvailableActions.CanContinueTieBreak {
				t.Fatalf("response = %d, view = %+v; want polling progress with actions disabled",
					response.Code, view)
			}
			service.status = app.BotTurnStatus{Err: fmt.Errorf("%w: private bot word and API key", ai.ErrProvider)}
			response = serveTestRequest(handler, http.MethodGet, "/api/game", "")
			if strings.Contains(response.Body.String(), "private bot word") || strings.Contains(response.Body.String(), "API key") {
				t.Fatalf("snapshot exposed provider details: %s", response.Body)
			}
			if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
				t.Fatal(err)
			}
			if view.BotTurn == nil || view.BotTurn.Running || view.BotTurn.Error == nil ||
				view.BotTurn.Error.Code != "bot_unavailable" {
				t.Fatalf("snapshot did not report safe background failure: %+v", view.BotTurn)
			}
		})
	}
}

func TestHandlerAcceptsAndSkipsPlayerStatement(t *testing.T) {
	state := projectionTestGame(t)
	state.Phase = game.PhaseDiscussing
	// Every bot has spoken, so it is the player's turn.
	for _, actorID := range state.AliveActorIDs[1:] {
		state.Statements = append(state.Statements, game.Statement{
			Round: 1, ActorID: actorID, SuspectID: playerActorID, Text: "public reason",
		})
	}
	service := &handlerTestService{state: state, found: true}
	handler := testHTTPHandler(t, service)

	response := serveTestRequest(handler, http.MethodPost, "/api/game/statements", `{"suspectId":"bot-1","text":"why"}`)
	var view GameView
	if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || !view.AvailableActions.CanDiscuss ||
		len(view.AvailableActions.SuspectTargets) != game.ActorCount-1 ||
		len(view.Statements) != game.ActorCount-1 || view.Statements[0].SuspectID != playerActorID {
		t.Fatalf("statement response = %d %s", response.Code, response.Body)
	}
	if strings.Contains(response.Body.String(), "private-word") {
		t.Fatalf("response exposed a bot word: %s", response.Body)
	}
	response = serveTestRequest(handler, http.MethodPost, "/api/game/statements/skip", "")
	if response.Code != http.StatusOK || service.skipCalls != 1 ||
		len(service.statements) != 1 || service.statements[0] != "bot-1:why" {
		t.Fatalf("skip status = %d, service = %+v", response.Code, service.statements)
	}

	running := testHTTPHandler(t, &snapshotTestService{
		handlerTestService: service, status: app.BotTurnStatus{Running: true},
	})
	response = serveTestRequest(running, http.MethodGet, "/api/game", "")
	if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if view.AvailableActions.CanDiscuss {
		t.Fatal("discussion stayed enabled while bots were running")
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
