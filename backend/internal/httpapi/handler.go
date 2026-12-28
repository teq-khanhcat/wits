package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/app"
	"github.com/teq-khanhcat/wits/backend/internal/game"
	"github.com/teq-khanhcat/wits/backend/internal/session"
)

const maxRequestBodyBytes = 64 * 1024

type GameService interface {
	Start(ctx context.Context, sessionID, playerName string) (game.GameState, error)
	Resume(ctx context.Context, sessionID string) (game.GameState, bool, error)
	SubmitDescription(ctx context.Context, sessionID, description string) (game.GameState, error)
	SubmitStatement(ctx context.Context, sessionID string, suspectID game.ActorID, text string) (game.GameState, error)
	SkipStatement(ctx context.Context, sessionID string) (game.GameState, error)
	SubmitVote(ctx context.Context, sessionID string, targetID game.ActorID) (game.GameState, error)
	RetryBotTurn(ctx context.Context, sessionID string) (game.GameState, error)
	ContinueTieBreak(ctx context.Context, sessionID string) (game.GameState, error)
}

type Handler struct {
	service GameService
	mux     *http.ServeMux
}

type descriptionRequest struct {
	Description string `json:"description"`
}

type startGameRequest struct {
	PlayerName string `json:"playerName"`
}

type voteRequest struct {
	TargetID game.ActorID `json:"targetId"`
}

type statementRequest struct {
	SuspectID game.ActorID `json:"suspectId"`
	Text      string       `json:"text"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

func NewHandler(service GameService) (*Handler, error) {
	if service == nil {
		return nil, errors.New("game service must not be nil")
	}
	mux := http.NewServeMux()
	handler := &Handler{service: service, mux: mux}
	mux.HandleFunc("POST /api/game", handler.startGame)
	mux.HandleFunc("GET /api/game", handler.getGame)
	mux.HandleFunc("POST /api/game/descriptions", handler.submitDescription)
	mux.HandleFunc("POST /api/game/statements", handler.submitStatement)
	mux.HandleFunc("POST /api/game/statements/skip", handler.skipStatement)
	mux.HandleFunc("POST /api/game/votes", handler.submitVote)
	mux.HandleFunc("POST /api/game/bots/retry", handler.retryBotTurn)
	mux.HandleFunc("POST /api/game/tiebreak/continue", handler.continueTieBreak)
	return handler, nil
}

func (handler *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	handler.mux.ServeHTTP(writer, request)
}

func (handler *Handler) startGame(writer http.ResponseWriter, request *http.Request) {
	sessionID, ok := sessionIDFromRequest(writer, request)
	if !ok {
		return
	}
	var payload startGameRequest
	if !decodeJSON(writer, request, &payload) {
		return
	}
	if strings.TrimSpace(payload.PlayerName) == "" {
		writeError(writer, http.StatusBadRequest, "invalid_request", "Player name must not be empty.")
		return
	}
	state, err := handler.service.Start(request.Context(), sessionID, payload.PlayerName)
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	handler.writeSessionView(writer, request, sessionID, state)
}

func (handler *Handler) getGame(writer http.ResponseWriter, request *http.Request) {
	sessionID, ok := sessionIDFromRequest(writer, request)
	if !ok {
		return
	}
	if _, ok := handler.service.(gameSnapshotService); ok {
		handler.writeSessionView(writer, request, sessionID, game.GameState{})
		return
	}
	state, found, err := handler.service.Resume(request.Context(), sessionID)
	if err != nil {
		writeInternalError(writer)
		return
	}
	if !found {
		writeError(writer, http.StatusNotFound, "game_not_found", "No current game exists for this session.")
		return
	}
	handler.writeSessionView(writer, request, sessionID, state)
}

func (handler *Handler) submitDescription(writer http.ResponseWriter, request *http.Request) {
	sessionID, ok := sessionIDFromRequest(writer, request)
	if !ok {
		return
	}
	var payload descriptionRequest
	if !decodeJSON(writer, request, &payload) {
		return
	}
	state, err := handler.service.SubmitDescription(
		request.Context(),
		sessionID,
		payload.Description,
	)
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	handler.writeSessionView(writer, request, sessionID, state)
}

func (handler *Handler) submitStatement(writer http.ResponseWriter, request *http.Request) {
	sessionID, ok := sessionIDFromRequest(writer, request)
	if !ok {
		return
	}
	var payload statementRequest
	if !decodeJSON(writer, request, &payload) {
		return
	}
	state, err := handler.service.SubmitStatement(request.Context(), sessionID, payload.SuspectID, payload.Text)
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	handler.writeSessionView(writer, request, sessionID, state)
}

func (handler *Handler) skipStatement(writer http.ResponseWriter, request *http.Request) {
	sessionID, ok := sessionIDFromRequest(writer, request)
	if !ok {
		return
	}
	state, err := handler.service.SkipStatement(request.Context(), sessionID)
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	handler.writeSessionView(writer, request, sessionID, state)
}

func (handler *Handler) submitVote(writer http.ResponseWriter, request *http.Request) {
	sessionID, ok := sessionIDFromRequest(writer, request)
	if !ok {
		return
	}
	var payload voteRequest
	if !decodeJSON(writer, request, &payload) {
		return
	}
	state, err := handler.service.SubmitVote(request.Context(), sessionID, payload.TargetID)
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	handler.writeSessionView(writer, request, sessionID, state)
}

func (handler *Handler) retryBotTurn(writer http.ResponseWriter, request *http.Request) {
	sessionID, ok := sessionIDFromRequest(writer, request)
	if !ok {
		return
	}
	state, err := handler.service.RetryBotTurn(request.Context(), sessionID)
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	handler.writeSessionView(writer, request, sessionID, state)
}

func (handler *Handler) continueTieBreak(writer http.ResponseWriter, request *http.Request) {
	sessionID, ok := sessionIDFromRequest(writer, request)
	if !ok {
		return
	}
	state, err := handler.service.ContinueTieBreak(request.Context(), sessionID)
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	handler.writeSessionView(writer, request, sessionID, state)
}

func sessionIDFromRequest(
	writer http.ResponseWriter,
	request *http.Request,
) (string, bool) {
	sessionID, ok := session.IDFromContext(request.Context())
	if !ok {
		writeInternalError(writer)
		return "", false
	}
	return string(sessionID), true
}

func decodeJSON(writer http.ResponseWriter, request *http.Request, target any) bool {
	contentType := request.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "application/json" {
		writeError(
			writer,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			"Content-Type must be application/json.",
		)
		return false
	}

	request.Body = http.MaxBytesReader(writer, request.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(
			writer,
			http.StatusBadRequest,
			"invalid_request",
			"Request body must be valid JSON with the expected fields.",
		)
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(
			writer,
			http.StatusBadRequest,
			"invalid_request",
			"Request body must contain exactly one JSON object.",
		)
		return false
	}
	return true
}

func writeGameView(writer http.ResponseWriter, state game.GameState) {
	view, err := ProjectGame(state)
	if err != nil {
		writeInternalError(writer)
		return
	}
	writeJSON(writer, http.StatusOK, view)
}

type gameSnapshotService interface {
	Snapshot(context.Context, string) (game.GameState, bool, app.BotTurnStatus, error)
}

func (handler *Handler) writeSessionView(
	writer http.ResponseWriter,
	request *http.Request,
	sessionID string,
	state game.GameState,
) {
	service, ok := handler.service.(gameSnapshotService)
	if !ok {
		writeGameView(writer, state)
		return
	}
	state, found, status, err := service.Snapshot(request.Context(), sessionID)
	if err != nil {
		writeInternalError(writer)
		return
	}
	if !found {
		writeError(writer, http.StatusNotFound, "game_not_found", "No current game exists for this session.")
		return
	}
	view, err := ProjectGame(state)
	if err != nil {
		writeInternalError(writer)
		return
	}
	if state.Phase != game.PhaseFinished {
		view.BotTurn = &BotTurnView{Running: status.Running}
		if status.Err != nil {
			_, code, message := serviceErrorDetails(status.Err)
			view.BotTurn.Error = &errorBody{Code: code, Message: message}
		}
		if status.Running {
			view.AvailableActions.CanDescribe = false
			view.AvailableActions.CanDiscuss = false
			view.AvailableActions.CanVote = false
			view.AvailableActions.CanRetryBotTurn = false
			view.AvailableActions.CanContinueTieBreak = false
		}
	}
	writeJSON(writer, http.StatusOK, view)
}

func writeServiceError(writer http.ResponseWriter, err error) {
	var failure *ai.ProviderFailure
	if errors.As(err, &failure) {
		log.Printf("AI provider failure: reason=%q upstream_http_status=%d quota_exceeded=%t retry_after=%s",
			failure.Reason, failure.HTTPStatus, failure.QuotaExceeded, failure.RetryAfter)
		if failure.RetryAfter > 0 {
			writer.Header().Set("Retry-After", strconv.FormatInt(retryAfterSeconds(failure.RetryAfter), 10))
		}
	}
	status, code, message := serviceErrorDetails(err)
	writeError(writer, status, code, message)
}

func retryAfterSeconds(delay time.Duration) int64 {
	seconds := delay / time.Second
	if delay%time.Second != 0 {
		seconds++
	}
	return int64(seconds)
}

func serviceErrorDetails(err error) (int, string, string) {
	if errors.Is(err, app.ErrCurrentGameNotFound) {
		return http.StatusNotFound, "game_not_found", "No current game exists for this session."
	}
	if errors.Is(err, app.ErrBotTurnInProgress) {
		return http.StatusConflict, "bot_turn_in_progress", "Bots are already processing this game. Wait for the current turn."
	}
	if errors.Is(err, ai.ErrProvider) {
		code := "bot_unavailable"
		message := "A bot could not complete its turn. Retry the bot turn."
		var failure *ai.ProviderFailure
		if errors.As(err, &failure) {
			if failure.HTTPStatus == http.StatusTooManyRequests {
				code = "bot_rate_limited"
				message = "Gemini is rate limiting requests. Wait before retrying; if this persists, check the Gemini project's model quota and billing."
				if failure.QuotaExceeded {
					code = "bot_quota_exceeded"
					message = "Gemini reports an exceeded quota. Check the Gemini project's model quota and billing, or wait for the quota to reset. Immediate retries may not help."
				}
				if failure.RetryAfter > 0 {
					seconds := retryAfterSeconds(failure.RetryAfter)
					message += fmt.Sprintf(" Gemini requested a wait of at least %d seconds before retrying.", seconds)
				}
			}
		}
		return http.StatusServiceUnavailable, code, message
	}
	if errors.Is(err, app.ErrInvalidBotProposal) {
		return http.StatusBadGateway, "bot_invalid_proposal", "A bot returned an invalid action. Retry the bot turn."
	}
	if errors.Is(err, app.ErrNoPendingBotTurn) {
		return http.StatusConflict, "no_pending_bot_turn", "There is no bot turn to retry."
	}
	var gameError *game.GameError
	if errors.As(err, &gameError) {
		switch gameError.Code {
		case game.ErrInvalidPhase, game.ErrNotYourTurn, game.ErrActorNotAlive,
			game.ErrIneligibleVoter, game.ErrDuplicateAction:
			return http.StatusConflict, string(gameError.Code), gameError.Error()
		default:
			return http.StatusUnprocessableEntity, string(gameError.Code), gameError.Error()
		}
	}
	return http.StatusInternalServerError, "internal_error", "The request could not be completed."
}

func writeInternalError(writer http.ResponseWriter) {
	writeError(writer, http.StatusInternalServerError, "internal_error", "The request could not be completed.")
}

func writeError(writer http.ResponseWriter, status int, code, message string) {
	writeJSON(writer, status, errorResponse{
		Error: errorBody{Code: code, Message: message},
	})
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		log.Printf("marshal JSON API response: %v", err)
		status = http.StatusInternalServerError
		body = []byte(`{"error":{"code":"internal_error","message":"The request could not be completed."}}`)
	}
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(status)
	if _, err := writer.Write(append(body, '\n')); err != nil {
		log.Printf("write JSON API response: %v", err)
	}
}
