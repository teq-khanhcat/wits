package app

import (
	"context"
	"errors"
	"log"
	"sync"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

var ErrBotTurnInProgress = errors.New("a bot turn is already running")

type BotTurnStatus struct {
	Running bool
	Err     error
}

type botWorker struct {
	gate   chan struct{}
	done   chan struct{}
	cancel context.CancelFunc
	status BotTurnStatus
}

type backgroundTurns struct {
	ctx     context.Context
	cancel  context.CancelFunc
	mu      sync.Mutex
	workers map[string]*botWorker
	wait    sync.WaitGroup
	closed  bool
}

func NewBackgroundGameSession(
	ctx context.Context,
	store GameStore,
	wordPairs game.WordPairSource,
	random RandomIndex,
	bot ai.Bot,
) (*GameSession, error) {
	service, err := NewGameSession(store, wordPairs, random, bot)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	service.background = &backgroundTurns{
		ctx: ctx, cancel: cancel, workers: make(map[string]*botWorker),
	}
	return service, nil
}

func (session *GameSession) Close() {
	if session.background == nil {
		return
	}
	turns := session.background
	turns.mu.Lock()
	turns.closed = true
	turns.cancel()
	turns.mu.Unlock()
	turns.wait.Wait()
}

func (turns *backgroundTurns) worker(sessionID string) *botWorker {
	worker := turns.workers[sessionID]
	if worker == nil {
		worker = &botWorker{gate: make(chan struct{}, 1)}
		turns.workers[sessionID] = worker
	}
	return worker
}

func (session *GameSession) lockAction(ctx context.Context, sessionID string, restart bool) (func(), error) {
	if session.background == nil {
		return func() {}, nil
	}
	turns := session.background
	turns.mu.Lock()
	worker := turns.worker(sessionID)
	turns.mu.Unlock()
	select {
	case worker.gate <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	unlock := func() { <-worker.gate }
	turns.mu.Lock()
	running, cancel, done := worker.status.Running, worker.cancel, worker.done
	turns.mu.Unlock()
	if running {
		if !restart {
			unlock()
			return nil, ErrBotTurnInProgress
		}
		cancel()
		select {
		case <-done:
		case <-ctx.Done():
			unlock()
			return nil, ctx.Err()
		}
	}
	return unlock, nil
}

func (session *GameSession) advanceOrSchedule(
	ctx context.Context,
	sessionID string,
	state game.GameState,
) (game.GameState, error) {
	if session.background == nil {
		return session.advanceBotTurns(ctx, sessionID, state)
	}
	turns := session.background
	turns.mu.Lock()
	defer turns.mu.Unlock()
	if turns.closed || turns.ctx.Err() != nil {
		return state, errors.New("background bot processing is shutting down")
	}
	worker := turns.worker(sessionID)
	worker.status = BotTurnStatus{}
	if state.Phase == game.PhaseFinished || state.Phase == game.PhaseTieBreakPending {
		return state, nil
	}
	workerCtx, cancel := context.WithCancel(turns.ctx)
	worker.cancel = cancel
	worker.done = make(chan struct{})
	worker.status.Running = true
	turns.wait.Add(1)
	go func() {
		defer turns.wait.Done()
		defer cancel()
		_, err := session.advanceBotTurns(workerCtx, sessionID, state)
		if workerCtx.Err() != nil {
			err = nil
		}
		if err != nil {
			var failure *ai.ProviderFailure
			if errors.As(err, &failure) {
				log.Printf("AI provider failure: reason=%q upstream_http_status=%d quota_exceeded=%t retry_after=%s",
					failure.Reason, failure.HTTPStatus, failure.QuotaExceeded, failure.RetryAfter)
			} else {
				log.Print("Background bot turn failed; retry is required")
			}
		}
		turns.mu.Lock()
		worker.status = BotTurnStatus{Err: err}
		close(worker.done)
		turns.mu.Unlock()
	}()
	return state, nil
}

// Snapshot keeps completion status consistent with the stored state: an idle
// worker has finished all writes before a non-running snapshot can be returned.
func (session *GameSession) Snapshot(
	ctx context.Context,
	sessionID string,
) (game.GameState, bool, BotTurnStatus, error) {
	if session.background == nil {
		state, found, err := session.Resume(ctx, sessionID)
		return state, found, BotTurnStatus{}, err
	}
	turns := session.background
	turns.mu.Lock()
	defer turns.mu.Unlock()
	state, found, err := session.Resume(ctx, sessionID)
	status := BotTurnStatus{}
	if worker := turns.workers[sessionID]; worker != nil {
		status = worker.status
	}
	return state, found, status, err
}
