package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/teq-khanhcat/wits/backend/internal/game"
	"golang.org/x/text/unicode/norm"
)

var ErrCurrentGameNotFound = errors.New("current game not found")
var ErrNoPendingBotTurn = errors.New("no bot turn is pending")
var ErrInvalidBotProposal = errors.New("bot returned an invalid proposal")

const playerActorID = game.MainPlayerActorID

func (session *GameSession) SubmitDescription(
	ctx context.Context,
	sessionID string,
	description string,
) (game.GameState, error) {
	unlock, err := session.lockAction(ctx, sessionID, false)
	if err != nil {
		return game.GameState{}, err
	}
	defer unlock()
	state, err := session.loadCurrentGame(ctx, sessionID)
	if err != nil {
		return game.GameState{}, err
	}
	next, err := game.SubmitDescription(state, playerActorID, description)
	if err != nil {
		return game.GameState{}, err
	}
	if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
		return game.GameState{}, fmt.Errorf("save description action: %w", err)
	}
	return session.advanceOrSchedule(ctx, sessionID, next)
}

func (session *GameSession) SubmitStatement(
	ctx context.Context,
	sessionID string,
	suspectID game.ActorID,
	text string,
) (game.GameState, error) {
	unlock, err := session.lockAction(ctx, sessionID, false)
	if err != nil {
		return game.GameState{}, err
	}
	defer unlock()
	state, err := session.loadCurrentGame(ctx, sessionID)
	if err != nil {
		return game.GameState{}, err
	}
	next, err := game.SubmitStatement(state, playerActorID, suspectID, norm.NFC.String(text))
	if err != nil {
		return game.GameState{}, err
	}
	if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
		return game.GameState{}, fmt.Errorf("save statement action: %w", err)
	}
	return session.advanceOrSchedule(ctx, sessionID, next)
}

func (session *GameSession) SkipStatement(
	ctx context.Context,
	sessionID string,
) (game.GameState, error) {
	unlock, err := session.lockAction(ctx, sessionID, false)
	if err != nil {
		return game.GameState{}, err
	}
	defer unlock()
	state, err := session.loadCurrentGame(ctx, sessionID)
	if err != nil {
		return game.GameState{}, err
	}
	next, err := game.SkipStatement(state, playerActorID)
	if err != nil {
		return game.GameState{}, err
	}
	if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
		return game.GameState{}, fmt.Errorf("save skipped statement: %w", err)
	}
	return session.advanceOrSchedule(ctx, sessionID, next)
}

func (session *GameSession) SubmitVote(
	ctx context.Context,
	sessionID string,
	targetID game.ActorID,
) (game.GameState, error) {
	unlock, err := session.lockAction(ctx, sessionID, false)
	if err != nil {
		return game.GameState{}, err
	}
	defer unlock()
	state, err := session.loadCurrentGame(ctx, sessionID)
	if err != nil {
		return game.GameState{}, err
	}
	next, err := game.SubmitVote(state, playerActorID, targetID)
	if err != nil {
		return game.GameState{}, err
	}
	if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
		return game.GameState{}, fmt.Errorf("save vote action: %w", err)
	}
	return session.advanceOrSchedule(ctx, sessionID, next)
}

func (session *GameSession) RetryBotTurn(
	ctx context.Context,
	sessionID string,
) (game.GameState, error) {
	unlock, err := session.lockAction(ctx, sessionID, false)
	if err != nil {
		return game.GameState{}, err
	}
	defer unlock()
	state, err := session.loadCurrentGame(ctx, sessionID)
	if err != nil {
		return game.GameState{}, err
	}
	if !HasPendingBotTurn(state) {
		return game.GameState{}, ErrNoPendingBotTurn
	}
	return session.advanceOrSchedule(ctx, sessionID, state)
}

func (session *GameSession) ContinueTieBreak(
	ctx context.Context,
	sessionID string,
) (game.GameState, error) {
	unlock, err := session.lockAction(ctx, sessionID, false)
	if err != nil {
		return game.GameState{}, err
	}
	defer unlock()
	state, err := session.loadCurrentGame(ctx, sessionID)
	if err != nil {
		return game.GameState{}, err
	}
	next, err := game.BeginTieBreak(state)
	if err != nil {
		return game.GameState{}, err
	}
	if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
		return game.GameState{}, fmt.Errorf("save tie-break start: %w", err)
	}
	return session.advanceOrSchedule(ctx, sessionID, next)
}

func (session *GameSession) resolveCompletedVote(state game.GameState) (game.GameState, error) {
	leaders, err := game.LeadingVoteTargets(state)
	if err != nil {
		return game.GameState{}, err
	}
	input := game.ResolveVoteInput{}
	if len(leaders) > 1 {
		hasEligibleTieBreakVoter := len(state.AliveActorIDs) > len(leaders)
		if hasEligibleTieBreakVoter && state.TieBreakAttempt < game.MaxTieBreakAttempt {
			input.TieBreakOrder, err = randomActorIDs(leaders, session.random)
			if err != nil {
				return game.GameState{}, fmt.Errorf("select tie-break description order: %w", err)
			}
		} else {
			choiceIndex, err := randomIndex(session.random, len(leaders))
			if err != nil {
				return game.GameState{}, fmt.Errorf("select random tie-break elimination: %w", err)
			}
			input.RandomEliminationChoice = leaders[choiceIndex]
		}
	}
	return game.ResolveVote(state, input)
}

func (session *GameSession) loadCurrentGame(
	ctx context.Context,
	sessionID string,
) (game.GameState, error) {
	if strings.TrimSpace(sessionID) == "" {
		return game.GameState{}, errors.New("session ID must not be empty")
	}
	state, found, err := session.store.LoadGame(ctx, sessionID)
	if err != nil {
		return game.GameState{}, fmt.Errorf("load current game: %w", err)
	}
	if !found {
		return game.GameState{}, ErrCurrentGameNotFound
	}
	return state, nil
}
