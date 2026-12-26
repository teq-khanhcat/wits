package app

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

type GameFactory func(usedPairIDs []string) (pairID string, state game.GameState, err error)

type GameStore interface {
	CreateGame(ctx context.Context, sessionID string, factory GameFactory) (game.GameState, error)
	LoadGame(ctx context.Context, sessionID string) (game.GameState, bool, error)
	SaveGame(ctx context.Context, sessionID string, state game.GameState) error
}

type RandomIndex interface {
	Intn(n int) int
}

type GameSession struct {
	store      GameStore
	wordPairs  game.WordPairSource
	random     RandomIndex
	bot        ai.Bot
	background *backgroundTurns
}

func NewGameSession(
	store GameStore,
	wordPairs game.WordPairSource,
	random RandomIndex,
	bot ai.Bot,
) (*GameSession, error) {
	if store == nil {
		return nil, errors.New("game store must not be nil")
	}
	if wordPairs == nil {
		return nil, errors.New("word-pair source must not be nil")
	}
	if random == nil {
		return nil, errors.New("random index source must not be nil")
	}
	if bot == nil {
		return nil, errors.New("AI bot must not be nil")
	}
	return &GameSession{
		store:     store,
		wordPairs: wordPairs,
		random:    random,
		bot:       bot,
	}, nil
}

func (session *GameSession) Start(ctx context.Context, sessionID, playerName string) (game.GameState, error) {
	if strings.TrimSpace(sessionID) == "" {
		return game.GameState{}, errors.New("session ID must not be empty")
	}
	playerName = strings.TrimSpace(playerName)
	if playerName == "" {
		return game.GameState{}, errors.New("player name must not be empty")
	}
	unlock, err := session.lockAction(ctx, sessionID, true)
	if err != nil {
		return game.GameState{}, err
	}
	defer unlock()

	state, err := session.store.CreateGame(ctx, sessionID, func(usedPairIDs []string) (string, game.GameState, error) {
		assignment, err := game.SelectWordAssignment(session.wordPairs, usedPairIDs, session.random)
		if err != nil {
			return "", game.GameState{}, fmt.Errorf("select word assignment: %w", err)
		}

		actors := make([]game.Actor, game.ActorCount)
		actors[0] = game.Actor{ID: "player", Name: playerName}
		for index := 1; index < len(actors); index++ {
			actors[index] = game.Actor{
				ID:   game.ActorID(fmt.Sprintf("bot-%d", index)),
				Name: fmt.Sprintf("Bot %d", index),
			}
		}

		actorIDs := make([]game.ActorID, len(actors))
		for index, actor := range actors {
			actorIDs[index] = actor.ID
		}
		randomizedActorIDs, err := randomActorIDs(actorIDs, session.random)
		if err != nil {
			return "", game.GameState{}, fmt.Errorf("select spy actors: %w", err)
		}
		order, err := randomActorOrder(actors, session.random)
		if err != nil {
			return "", game.GameState{}, fmt.Errorf("select description order: %w", err)
		}
		state, err := game.CreateGameState(game.CreateGameInput{
			Actors:           actors,
			SpyActorIDs:      randomizedActorIDs[:game.SpyCount],
			CivilianWord:     assignment.CivilianWord,
			SpyWord:          assignment.SpyWord,
			DescriptionOrder: order,
		})
		if err != nil {
			return "", game.GameState{}, fmt.Errorf("create game state: %w", err)
		}
		return assignment.Pair.ID, state, nil
	})
	if err != nil {
		return game.GameState{}, err
	}
	return session.advanceOrSchedule(ctx, sessionID, state)
}

func (session *GameSession) Resume(ctx context.Context, sessionID string) (game.GameState, bool, error) {
	if strings.TrimSpace(sessionID) == "" {
		return game.GameState{}, false, errors.New("session ID must not be empty")
	}
	return session.store.LoadGame(ctx, sessionID)
}

func randomActorOrder(actors []game.Actor, random RandomIndex) ([]game.ActorID, error) {
	actorIDs := make([]game.ActorID, len(actors))
	for index, actor := range actors {
		actorIDs[index] = actor.ID
	}
	return randomDescriptionOrder(actorIDs, random)
}

func randomDescriptionOrder(actorIDs []game.ActorID, random RandomIndex) ([]game.ActorID, error) {
	order, err := randomActorIDs(actorIDs, random)
	if err != nil {
		return nil, err
	}

	botOrder := make([]game.ActorID, 0, len(order))
	playerAlive := false
	for _, actorID := range order {
		if actorID == playerActorID {
			playerAlive = true
			continue
		}
		botOrder = append(botOrder, actorID)
	}
	if playerAlive {
		botOrder = append(botOrder, playerActorID)
	}
	return botOrder, nil
}

func randomActorIDs(values []game.ActorID, random RandomIndex) ([]game.ActorID, error) {
	order := append([]game.ActorID(nil), values...)
	for index := len(order) - 1; index > 0; index-- {
		swapIndex, err := randomIndex(random, index+1)
		if err != nil {
			return nil, err
		}
		order[index], order[swapIndex] = order[swapIndex], order[index]
	}
	return order, nil
}

func randomIndex(random RandomIndex, n int) (int, error) {
	index := random.Intn(n)
	if index < 0 || index >= n {
		return 0, fmt.Errorf("random index %d is outside [0, %d)", index, n)
	}
	return index, nil
}

type SecureRandom struct{}

func (SecureRandom) Intn(n int) int {
	return rand.IntN(n)
}
