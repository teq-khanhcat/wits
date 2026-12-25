package httpapi

import (
	"errors"
	"fmt"

	"github.com/teq-khanhcat/wits/backend/internal/game"
)

const playerActorID game.ActorID = "player"

type ActorView struct {
	ID    game.ActorID `json:"id"`
	Name  string       `json:"name"`
	Alive bool         `json:"alive"`
}

type AvailableActions struct {
	CanDescribe bool           `json:"canDescribe"`
	CanVote     bool           `json:"canVote"`
	VoteTargets []game.ActorID `json:"voteTargets"`
}

type ResultActorView struct {
	ID   game.ActorID   `json:"id"`
	Name string         `json:"name"`
	Role game.ActorRole `json:"role"`
	Word string         `json:"word"`
}

type GameResultView struct {
	Winner            game.WinningTeam  `json:"winner"`
	EliminatedActorID game.ActorID      `json:"eliminatedActorId"`
	Actors            []ResultActorView `json:"actors"`
}

type GameView struct {
	Round            int                      `json:"round"`
	Phase            game.GamePhase           `json:"phase"`
	TieBreakAttempt  game.TieBreakAttempt     `json:"tieBreakAttempt"`
	TiedActorIDs     []game.ActorID           `json:"tiedActorIds"`
	PlayerWord       string                   `json:"playerWord"`
	Actors           []ActorView              `json:"actors"`
	Descriptions     []game.Description       `json:"descriptions"`
	VoteHistory      []game.ResolvedVoteRound `json:"voteHistory"`
	AvailableActions AvailableActions         `json:"availableActions"`
	Result           *GameResultView          `json:"result,omitempty"`
}

func ProjectGame(state game.GameState) (GameView, error) {
	playerSecret, found := state.Secrets[playerActorID]
	if !found {
		return GameView{}, errors.New("the current game is missing the player's secret")
	}

	view := GameView{
		Round:            state.Round,
		Phase:            state.Phase,
		TieBreakAttempt:  state.TieBreakAttempt,
		TiedActorIDs:     append([]game.ActorID{}, state.TiedActorIDs...),
		PlayerWord:       playerSecret.Word,
		Actors:           make([]ActorView, 0, len(state.Actors)),
		Descriptions:     append([]game.Description{}, state.Descriptions...),
		VoteHistory:      append([]game.ResolvedVoteRound{}, state.ResolvedVoteRounds...),
		AvailableActions: availableActions(state),
	}
	for _, actor := range state.Actors {
		view.Actors = append(view.Actors, ActorView{
			ID:    actor.ID,
			Name:  actor.Name,
			Alive: containsActorID(state.AliveActorIDs, actor.ID),
		})
	}

	if state.Phase == game.PhaseFinished {
		if state.Outcome == nil {
			return GameView{}, errors.New("the finished game is missing its outcome")
		}
		result := &GameResultView{
			Winner:            state.Outcome.Winner,
			EliminatedActorID: state.Outcome.EliminatedActorID,
			Actors:            make([]ResultActorView, 0, len(state.Actors)),
		}
		for _, actor := range state.Actors {
			secret, exists := state.Secrets[actor.ID]
			if !exists {
				return GameView{}, fmt.Errorf("the finished game is missing a secret for actor %q", actor.ID)
			}
			result.Actors = append(result.Actors, ResultActorView{
				ID:   actor.ID,
				Name: actor.Name,
				Role: secret.Role,
				Word: secret.Word,
			})
		}
		view.Result = result
		return view, nil
	}
	if state.Outcome != nil {
		return GameView{}, errors.New("an unfinished game must not have an outcome")
	}
	return view, nil
}

func availableActions(state game.GameState) AvailableActions {
	actions := AvailableActions{VoteTargets: []game.ActorID{}}
	if state.Phase == game.PhaseDescribing &&
		containsActorID(state.AliveActorIDs, playerActorID) {
		described := make(map[game.ActorID]struct{})
		for _, description := range state.Descriptions {
			if description.Round == state.Round &&
				description.TieBreakAttempt == state.TieBreakAttempt {
				described[description.ActorID] = struct{}{}
			}
		}
		for _, actorID := range state.DescriptionOrder {
			if _, submitted := described[actorID]; submitted {
				continue
			}
			actions.CanDescribe = actorID == playerActorID
			break
		}
	}

	if state.Phase != game.PhaseVoting ||
		!containsActorID(state.EligibleVoterIDs, playerActorID) {
		return actions
	}
	for _, vote := range state.CurrentVotes {
		if vote.VoterID == playerActorID {
			return actions
		}
	}

	actions.CanVote = true
	for _, actorID := range state.AliveActorIDs {
		if actorID != playerActorID {
			actions.VoteTargets = append(actions.VoteTargets, actorID)
		}
	}
	return actions
}

func containsActorID(values []game.ActorID, actorID game.ActorID) bool {
	for _, value := range values {
		if value == actorID {
			return true
		}
	}
	return false
}
