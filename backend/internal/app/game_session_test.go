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
