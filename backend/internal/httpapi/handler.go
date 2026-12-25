package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"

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
	writeGameView(writer, state)
}

func (handler *Handler) getGame(writer http.ResponseWriter, request *http.Request) {
	sessionID, ok := sessionIDFromRequest(writer, request)
	if !ok {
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
	writeGameView(writer, state)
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
	writeGameView(writer, state)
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
	writeGameView(writer, state)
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
	writeGameView(writer, state)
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
	writeGameView(writer, state)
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

func writeServiceError(writer http.ResponseWriter, err error) {
	if errors.Is(err, app.ErrCurrentGameNotFound) {
		writeError(writer, http.StatusNotFound, "game_not_found", "No current game exists for this session.")
		return
	}
	if errors.Is(err, ai.ErrProvider) {
		var failure *ai.ProviderFailure
		if errors.As(err, &failure) {
			log.Printf(
				"AI provider failure: reason=%q upstream_http_status=%d",
				failure.Reason,
				failure.HTTPStatus,
			)
		}
		writeError(
			writer,
			http.StatusServiceUnavailable,
			"bot_unavailable",
			"A bot could not complete its turn. Retry the bot turn.",
		)
		return
	}
	if errors.Is(err, app.ErrInvalidBotProposal) {
		writeError(
			writer,
			http.StatusBadGateway,
			"bot_invalid_proposal",
			"A bot returned an invalid action. Retry the bot turn.",
		)
		return
	}
	if errors.Is(err, app.ErrNoPendingBotTurn) {
		writeError(writer, http.StatusConflict, "no_pending_bot_turn", "There is no bot turn to retry.")
		return
	}
	var gameError *game.GameError
	if errors.As(err, &gameError) {
		switch gameError.Code {
		case game.ErrInvalidPhase, game.ErrNotYourTurn, game.ErrActorNotAlive,
			game.ErrIneligibleVoter, game.ErrDuplicateAction:
			writeError(writer, http.StatusConflict, string(gameError.Code), gameError.Error())
		default:
			writeError(writer, http.StatusUnprocessableEntity, string(gameError.Code), gameError.Error())
		}
		return
	}
	writeInternalError(writer)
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
