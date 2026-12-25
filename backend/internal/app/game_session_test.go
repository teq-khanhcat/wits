package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/teq-khanhcat/wits/backend/internal/game"
)

type sessionTestStore struct {
	usedPairIDs []string
	state       game.GameState
	hasGame     bool
	saves       int
}

func (store *sessionTestStore) CreateGame(
	_ context.Context,
	_ string,
	factory GameFactory,
) (game.GameState, error) {
	pairID, state, err := factory(append([]string(nil), store.usedPairIDs...))
	if err != nil {
		return game.GameState{}, err
	}
	store.usedPairIDs = append(store.usedPairIDs, pairID)
	store.state = state
	store.hasGame = true
	store.saves++
	return state, nil
}

func (store *sessionTestStore) LoadGame(context.Context, string) (game.GameState, bool, error) {
	return store.state, store.hasGame, nil
}

func (store *sessionTestStore) SaveGame(_ context.Context, _ string, state game.GameState) error {
	store.state = state
	store.saves++
	return nil
}

type sessionTestWordPairs struct {
	pairs []game.WordPair
	err   error
}

func (source sessionTestWordPairs) Load() ([]game.WordPair, error) {
	return source.pairs, source.err
}

type sessionTestRandom struct {
	values []int
	call   int
}

func (random *sessionTestRandom) Intn(n int) int {
	value := random.values[random.call]
	random.call++
	return value % n
}

func TestGameSessionStartsAndResumesEightActorGame(t *testing.T) {
	store := &sessionTestStore{}
	service, err := NewGameSession(store, sessionTestWordPairs{pairs: []game.WordPair{{
		ID:           "pair-1",
		Topic:        "Động vật",
		PartOfSpeech: game.WordPartOfSpeechNoun,
		WordA:        "mèo",
		WordB:        "hổ",
	}}}, &sessionTestRandom{values: []int{0, 1, 3, 0, 0, 0, 0, 0, 0, 0}})
	if err != nil {
		t.Fatalf("NewGameSession() error = %v", err)
	}

	created, err := service.Start(context.Background(), "session-a", "  Người chơi  ")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if len(created.Actors) != 8 {
		t.Fatalf("actor count = %d, want 8", len(created.Actors))
	}
	if created.Actors[0].ID != "player" {
		t.Fatalf("player actor ID = %q, want player", created.Actors[0].ID)
	}
	if created.Actors[0].Name != "Người chơi" {
		t.Fatalf("player name = %q, want trimmed name", created.Actors[0].Name)
	}
	for index, actor := range created.Actors[1:] {
		wantID := game.ActorID(fmt.Sprintf("bot-%d", index+1))
		if actor.ID != wantID {
			t.Errorf("bot actor %d ID = %q, want %q", index+1, actor.ID, wantID)
		}
	}
	if len(created.Secrets) != 8 {
		t.Fatalf("secret count = %d, want 8", len(created.Secrets))
	}

	spyCount := 0
	for _, secret := range created.Secrets {
		switch secret.Role {
		case game.RoleSpy:
			spyCount++
			if secret.Word != "mèo" {
				t.Errorf("spy word = %q, want mèo", secret.Word)
			}
		case game.RoleCivilian:
			if secret.Word != "hổ" {
				t.Errorf("civilian word = %q, want hổ", secret.Word)
			}
		default:
			t.Errorf("unexpected actor role %q", secret.Role)
		}
	}
	if spyCount != 1 {
		t.Fatalf("spy count = %d, want 1", spyCount)
	}

	recovered, found, err := service.Resume(context.Background(), "session-a")
	if err != nil {
		t.Fatalf("Resume() error = %v", err)
	}
	if !found || !reflect.DeepEqual(recovered, created) {
		t.Fatalf("recovered game found = %t; state matches created = %t", found, reflect.DeepEqual(recovered, created))
	}
}

func TestGameSessionInvalidWordPairsDoNotPersistGame(t *testing.T) {
	store := &sessionTestStore{}
	service, err := NewGameSession(store, sessionTestWordPairs{}, &sessionTestRandom{})
	if err != nil {
		t.Fatalf("NewGameSession() error = %v", err)
	}

	_, err = service.Start(context.Background(), "session-a", "Player")
	if err == nil || !strings.Contains(err.Error(), "word-pair dataset must not be empty") {
		t.Fatalf("Start() error = %v, want clear invalid dataset error", err)
	}
	if store.hasGame || len(store.usedPairIDs) != 0 || store.saves != 0 {
		t.Fatalf("invalid word data persisted state: hasGame=%t usedPairs=%v saves=%d",
			store.hasGame, store.usedPairIDs, store.saves)
	}
	if _, found, err := service.Resume(context.Background(), "session-a"); err != nil || found {
		t.Fatalf("Resume() after rejected creation = found %t, error %v; want no game", found, err)
	}
}

func TestGameSessionPropagatesStoreAndPairSourceErrors(t *testing.T) {
	wantErr := errors.New("database unavailable")
	store := &sessionTestStore{}
	service, err := NewGameSession(store, sessionTestWordPairs{err: wantErr}, &sessionTestRandom{})
	if err != nil {
		t.Fatalf("NewGameSession() error = %v", err)
	}
	_, err = service.Start(context.Background(), "session-a", "Player")
	if !errors.Is(err, wantErr) {
		t.Fatalf("Start() error = %v, want wrapped source error %v", err, wantErr)
	}
	if store.hasGame || store.saves != 0 {
		t.Fatalf("source error persisted state: hasGame=%t saves=%d", store.hasGame, store.saves)
	}

	_, err = service.Start(context.Background(), "", "Player")
	if err == nil {
		t.Fatal("Start() with empty session ID must fail")
	}
	_, err = service.Start(context.Background(), "session-a", " ")
	if err == nil {
		t.Fatal("Start() with empty player name must fail")
	}
}

func TestSubmitDescriptionPersistsOnlyValidPlayerTurn(t *testing.T) {
	state := actionTestGameState(t, []game.ActorID{
		"bot-1", "player", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	})
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)

	_, err := service.SubmitDescription(context.Background(), "session-a", "player description")
	requireActionError(t, err, game.ErrNotYourTurn)
	if store.saves != 0 || !reflect.DeepEqual(store.state, state) {
		t.Fatalf("invalid description changed state: saves=%d", store.saves)
	}
}

func TestSubmitDescriptionAndVoteRejectRepeatedOrInvalidActionsWithoutSaving(t *testing.T) {
	state := actionTestGameState(t, []game.ActorID{
		"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	})
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)

	accepted, err := service.SubmitDescription(context.Background(), "session-a", "  my clue  ")
	if err != nil {
		t.Fatalf("SubmitDescription() error = %v", err)
	}
	if got := accepted.Descriptions[0].Text; got != "my clue" {
		t.Fatalf("saved description = %q, want trimmed value", got)
	}
	_, err = service.SubmitDescription(context.Background(), "session-a", "another clue")
	requireActionError(t, err, game.ErrDuplicateAction)
	if store.saves != 1 || !reflect.DeepEqual(store.state, accepted) {
		t.Fatalf("repeated description changed state: saves=%d", store.saves)
	}

	store.state.Phase = game.PhaseVoting
	store.state.EligibleVoterIDs = append([]game.ActorID(nil), store.state.AliveActorIDs...)
	beforeVote := store.state
	_, err = service.SubmitVote(context.Background(), "session-a", "player")
	requireActionError(t, err, game.ErrSelfVote)
	if store.saves != 1 || !reflect.DeepEqual(store.state, beforeVote) {
		t.Fatalf("self-vote changed state: saves=%d", store.saves)
	}

	voted, err := service.SubmitVote(context.Background(), "session-a", "bot-1")
	if err != nil {
		t.Fatalf("SubmitVote() error = %v", err)
	}
	_, err = service.SubmitVote(context.Background(), "session-a", "bot-2")
	requireActionError(t, err, game.ErrDuplicateAction)
	if store.saves != 2 || !reflect.DeepEqual(store.state, voted) {
		t.Fatalf("repeated vote changed state: saves=%d", store.saves)
	}
}

func TestSubmitFinalVoteAppliesServerTieBreakTransition(t *testing.T) {
	tests := []struct {
		name             string
		tieBreakAttempt  game.TieBreakAttempt
		wantPhase        game.GamePhase
		wantTieBreakStep game.TieBreakAttempt
	}{
		{
			name:             "starts another tie-break description",
			tieBreakAttempt:  0,
			wantPhase:        game.PhaseDescribing,
			wantTieBreakStep: 1,
		},
		{
			name:             "randomly eliminates after final tie",
			tieBreakAttempt:  game.MaxTieBreakAttempt,
			wantPhase:        game.PhaseRoundComplete,
			wantTieBreakStep: game.MaxTieBreakAttempt,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			state := actionTestGameState(t, []game.ActorID{
				"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
			})
			state.Phase = game.PhaseVoting
			state.TieBreakAttempt = testCase.tieBreakAttempt
			state.CurrentVotes = []game.Vote{
				{VoterID: "bot-1", TargetID: "bot-2"},
				{VoterID: "bot-2", TargetID: "bot-1"},
				{VoterID: "bot-3", TargetID: "bot-1"},
				{VoterID: "bot-4", TargetID: "bot-1"},
				{VoterID: "bot-5", TargetID: "bot-2"},
				{VoterID: "bot-6", TargetID: "bot-2"},
				{VoterID: "bot-7", TargetID: "bot-3"},
			}
			store := &sessionTestStore{state: state, hasGame: true}
			service := actionTestGameSession(t, store)
			service.random = &sessionTestRandom{values: []int{1}}

			next, err := service.SubmitVote(context.Background(), "session-a", "bot-3")
			if err != nil {
				t.Fatalf("SubmitVote() error = %v", err)
			}
			if next.Phase != testCase.wantPhase || next.TieBreakAttempt != testCase.wantTieBreakStep {
				t.Fatalf("resolved phase/attempt = %q/%d, want %q/%d",
					next.Phase, next.TieBreakAttempt, testCase.wantPhase, testCase.wantTieBreakStep)
			}
			if len(next.ResolvedVoteRounds) != 1 {
				t.Fatalf("resolved vote rounds = %d, want 1", len(next.ResolvedVoteRounds))
			}
			if testCase.wantPhase == game.PhaseDescribing {
				if len(next.CurrentVotes) != 0 || len(next.TiedActorIDs) != 2 {
					t.Fatalf("tie-break state = %+v, want cleared votes and two tied actors", next)
				}
				if !containsActionActor(next.DescriptionOrder, "bot-1") ||
					!containsActionActor(next.DescriptionOrder, "bot-2") {
					t.Fatalf("tie-break description order = %v, want tied actors", next.DescriptionOrder)
				}
			} else if len(next.EliminatedActorIDs) != 1 || next.EliminatedActorIDs[0] != "bot-2" {
				t.Fatalf("final tie elimination = %v, want server-selected bot-2", next.EliminatedActorIDs)
			}
			if store.saves != 1 || !reflect.DeepEqual(store.state, next) {
				t.Fatalf("resolved vote was not saved exactly once: saves=%d", store.saves)
			}
		})
	}
}

func actionTestGameSession(t *testing.T, store GameStore) *GameSession {
	t.Helper()
	service, err := NewGameSession(
		store,
		sessionTestWordPairs{pairs: []game.WordPair{{
			ID: "pair-1", Topic: "Động vật", PartOfSpeech: game.WordPartOfSpeechNoun,
			WordA: "mèo", WordB: "hổ",
		}}},
		&sessionTestRandom{},
	)
	if err != nil {
		t.Fatalf("NewGameSession() error = %v", err)
	}
	return service
}

func actionTestGameState(t *testing.T, order []game.ActorID) game.GameState {
	t.Helper()
	actors := make([]game.Actor, game.ActorCount)
	for index := range actors {
		actorID := game.ActorID(fmt.Sprintf("bot-%d", index))
		if index == 0 {
			actorID = "player"
		}
		actors[index] = game.Actor{ID: actorID, Name: string(actorID)}
	}
	state, err := game.CreateGameState(game.CreateGameInput{
		Actors: actors, SpyActorID: "bot-1", CivilianWord: "mèo",
		SpyWord: "hổ", DescriptionOrder: order,
	})
	if err != nil {
		t.Fatalf("CreateGameState() error = %v", err)
	}
	return state
}

func containsActionActor(actorIDs []game.ActorID, target game.ActorID) bool {
	for _, actorID := range actorIDs {
		if actorID == target {
			return true
		}
	}
	return false
}

func requireActionError(t *testing.T, err error, code game.GameErrorCode) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected game error %q, got nil", code)
	}
	var gameError *game.GameError
	if !errors.As(err, &gameError) || gameError.Code != code {
		t.Fatalf("action error = %v, want game error %q", err, code)
	}
}
