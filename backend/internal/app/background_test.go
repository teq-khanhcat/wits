package app

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

type lockedBackgroundStore struct {
	mu sync.Mutex
	sessionTestStore
}

func (store *lockedBackgroundStore) CreateGame(ctx context.Context, id string, factory GameFactory) (game.GameState, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.sessionTestStore.CreateGame(ctx, id, factory)
}

func (store *lockedBackgroundStore) LoadGame(ctx context.Context, id string) (game.GameState, bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.sessionTestStore.LoadGame(ctx, id)
}

func (store *lockedBackgroundStore) SaveGame(ctx context.Context, id string, state game.GameState) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return store.sessionTestStore.SaveGame(ctx, id, state)
}

type blockingBackgroundBot struct {
	ai.Bot
	started chan struct{}
	release chan struct{}
}

func (bot *blockingBackgroundBot) Describe(ctx context.Context, _ ai.Input) (string, error) {
	bot.started <- struct{}{}
	select {
	case <-bot.release:
		return "new public clue", nil
	case <-ctx.Done():
		// Even a late successful provider response must not be written to a new game.
		return "stale public clue", nil
	}
}

func backgroundTestSession(t *testing.T, store GameStore, bot ai.Bot) *GameSession {
	t.Helper()
	service, err := NewBackgroundGameSession(context.Background(), store,
		sessionTestWordPairs{pairs: []game.WordPair{{
			ID: "pair-1", Topic: "Động vật", PartOfSpeech: game.WordPartOfSpeechNoun,
			WordA: "mèo", WordB: "hổ",
		}}}, SecureRandom{}, bot)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(service.Close)
	return service
}

func awaitBackgroundTurn(t *testing.T, service *GameSession) (game.GameState, BotTurnStatus) {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for {
		state, found, status, err := service.Snapshot(context.Background(), "session-a")
		if err != nil || !found {
			t.Fatalf("Snapshot() found=%t, error=%v", found, err)
		}
		if !status.Running {
			return state, status
		}
		select {
		case <-tick.C:
		case <-deadline.C:
			t.Fatal("background bot processing did not finish")
		}
	}
}

func TestBackgroundBotsSurviveHTTPRequestAndCancelBeforeNewGame(t *testing.T) {
	store := &lockedBackgroundStore{}
	bot := &blockingBackgroundBot{
		Bot: actionTestBot(), started: make(chan struct{}, 16), release: make(chan struct{}),
	}
	service := backgroundTestSession(t, store, bot)
	requestCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	state, err := service.Start(requestCtx, "session-a", "first player")
	if err != nil || len(state.Descriptions) != 0 {
		t.Fatalf("Start() = %+v, %v; must return before blocked AI call", state, err)
	}
	select {
	case <-bot.started:
	case <-time.After(time.Second):
		t.Fatal("background bot did not start")
	}
	cancel()
	_, _, status, err := service.Snapshot(context.Background(), "session-a")
	if err != nil || !status.Running {
		t.Fatalf("status = %+v, %v; HTTP cancellation stopped the worker", status, err)
	}
	if _, err := service.RetryBotTurn(context.Background(), "session-a"); !errors.Is(err, ErrBotTurnInProgress) {
		t.Fatalf("duplicate retry error = %v; want busy rejection", err)
	}
	if _, err := service.SubmitDescription(context.Background(), "session-a", "clue"); !errors.Is(err, ErrBotTurnInProgress) {
		t.Fatalf("concurrent action error = %v; want busy rejection", err)
	}
	if _, err := service.Start(context.Background(), "session-a", "new player"); err != nil {
		t.Fatal(err)
	}
	close(bot.release)
	state, status = awaitBackgroundTurn(t, service)
	if status.Err != nil || state.Actors[0].Name != "new player" || len(state.Descriptions) != 7 {
		t.Fatalf("new state = %+v, status = %+v", state, status)
	}
	for _, description := range state.Descriptions {
		if description.Text != "new public clue" {
			t.Fatalf("new game received a stale response: %+v", description)
		}
	}
}

func TestBackgroundFailureIsReportedAndRetryResumesOnlyPendingBot(t *testing.T) {
	store := &lockedBackgroundStore{}
	bot := actionTestBot()
	bot.DescribeReplies[1].Err = errors.New("provider is unavailable")
	service := backgroundTestSession(t, store, bot)
	if _, err := service.Start(context.Background(), "session-a", "player"); err != nil {
		t.Fatal(err)
	}
	state, status := awaitBackgroundTurn(t, service)
	if !errors.Is(status.Err, ai.ErrProvider) || len(state.Descriptions) != 1 {
		t.Fatalf("failure state has %d descriptions, status=%+v; want one accepted clue and error",
			len(state.Descriptions), status)
	}
	if _, err := service.RetryBotTurn(context.Background(), "session-a"); err != nil {
		t.Fatal(err)
	}
	state, status = awaitBackgroundTurn(t, service)
	if status.Err != nil || len(state.Descriptions) != 7 || len(bot.DescribeInputs()) != 8 {
		t.Fatalf("retry state has %d descriptions, %d calls, status=%+v; successful turns must not repeat",
			len(state.Descriptions), len(bot.DescribeInputs()), status)
	}
}

func TestBackgroundCertainEliminationCancelsOutstandingVotes(t *testing.T) {
	state := actionTestGameState(t, []game.ActorID{
		"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	})
	state.Phase = game.PhaseVoting
	state.EligibleVoterIDs = slices.Clone(state.AliveActorIDs)
	store := &lockedBackgroundStore{sessionTestStore: sessionTestStore{state: state, hasGame: true}}
	cancelled := make(chan game.ActorID, 2)
	bot := &cancellationAwareBot{
		Bot:           &ai.Fake{VoteFunc: func(ai.VoteInput) (game.ActorID, error) { return playerActorID, nil }},
		waitingVoters: map[game.ActorID]struct{}{"bot-6": {}, "bot-7": {}},
		cancelled:     cancelled,
	}
	service := backgroundTestSession(t, store, bot)
	if _, err := service.RetryBotTurn(context.Background(), "session-a"); err != nil {
		t.Fatal(err)
	}
	state, status := awaitBackgroundTurn(t, service)
	if status.Err != nil || state.Phase != game.PhaseFinished ||
		state.Outcome == nil || state.Outcome.EliminatedActorID != playerActorID {
		t.Fatalf("state = %+v, status = %+v; want immediate player elimination", state, status)
	}
	for range 2 {
		select {
		case <-cancelled:
		case <-time.After(time.Second):
			t.Fatal("outstanding vote was not canceled")
		}
	}
}
