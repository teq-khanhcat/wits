package httpapi

import (
	"errors"
	"fmt"

	"github.com/teq-khanhcat/wits/backend/internal/app"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

const playerActorID = game.MainPlayerActorID

type ActorView struct {
	ID    game.ActorID `json:"id"`
	Name  string       `json:"name"`
	Alive bool         `json:"alive"`
}

type DescriptionView struct {
	Round           int                  `json:"round"`
	TieBreakAttempt game.TieBreakAttempt `json:"tieBreakAttempt"`
	ActorID         game.ActorID         `json:"actorId"`
	Text            string               `json:"text"`
}

type StatementView struct {
	Round     int          `json:"round"`
	ActorID   game.ActorID `json:"actorId"`
	SuspectID game.ActorID `json:"suspectId"`
	Text      string       `json:"text"`
}

type VoteView struct {
	VoterID  game.ActorID `json:"voterId"`
	TargetID game.ActorID `json:"targetId"`
}

type ResolvedVoteRoundView struct {
	Round           int                  `json:"round"`
	TieBreakAttempt game.TieBreakAttempt `json:"tieBreakAttempt"`
	Votes           []VoteView           `json:"votes"`
	TiedActorIDs    []game.ActorID       `json:"tiedActorIds"`
}

type AvailableActions struct {
	CanDescribe         bool           `json:"canDescribe"`
	CanDiscuss          bool           `json:"canDiscuss"`
	SuspectTargets      []game.ActorID `json:"suspectTargets"`
	CanVote             bool           `json:"canVote"`
	CanRetryBotTurn     bool           `json:"canRetryBotTurn"`
	CanContinueTieBreak bool           `json:"canContinueTieBreak"`
	VoteTargets         []game.ActorID `json:"voteTargets"`
}

type ResultActorView struct {
	ID   game.ActorID   `json:"id"`
	Name string         `json:"name"`
	Role game.ActorRole `json:"role"`
	Word string         `json:"word"`
}

type GameResultView struct {
	Winner            *game.WinningTeam `json:"winner,omitempty"`
	EliminatedActorID game.ActorID      `json:"eliminatedActorId"`
	Actors            []ResultActorView `json:"actors"`
}

type GameView struct {
	PlayerName       string                  `json:"playerName"`
	Round            int                     `json:"round"`
	Phase            game.GamePhase          `json:"phase"`
	TieBreakAttempt  game.TieBreakAttempt    `json:"tieBreakAttempt"`
	TiedActorIDs     []game.ActorID          `json:"tiedActorIds"`
	PlayerWord       string                  `json:"playerWord"`
	Actors           []ActorView             `json:"actors"`
	Descriptions     []DescriptionView       `json:"descriptions"`
	Statements       []StatementView         `json:"statements"`
	VoteHistory      []ResolvedVoteRoundView `json:"voteHistory"`
	AvailableActions AvailableActions        `json:"availableActions"`
	Result           *GameResultView         `json:"result,omitempty"`
	BotTurn          *BotTurnView            `json:"botTurn,omitempty"`
}

type BotTurnView struct {
	Running bool       `json:"running"`
	Error   *errorBody `json:"error,omitempty"`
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
		Descriptions:     projectDescriptions(state.Descriptions),
		Statements:       projectStatements(state.Statements),
		VoteHistory:      projectVoteHistory(state.ResolvedVoteRounds),
		AvailableActions: availableActions(state),
	}
	for _, actor := range state.Actors {
		if actor.ID == playerActorID {
			view.PlayerName = actor.Name
		}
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
		if state.Outcome.Winner == "" {
			if state.Outcome.EliminatedActorID != playerActorID {
				return GameView{}, errors.New("a finished game without a winner must have eliminated the main player")
			}
			return GameView{
				PlayerName:       view.PlayerName,
				Round:            state.Round,
				Phase:            state.Phase,
				TieBreakAttempt:  state.TieBreakAttempt,
				TiedActorIDs:     []game.ActorID{},
				Actors:           []ActorView{},
				Descriptions:     []DescriptionView{},
				Statements:       []StatementView{},
				VoteHistory:      []ResolvedVoteRoundView{},
				AvailableActions: AvailableActions{VoteTargets: []game.ActorID{}, SuspectTargets: []game.ActorID{}},
				Result: &GameResultView{
					EliminatedActorID: playerActorID,
					Actors:            []ResultActorView{},
				},
			}, nil
		}
		result := &GameResultView{
			EliminatedActorID: state.Outcome.EliminatedActorID,
			Actors:            make([]ResultActorView, 0, len(state.Actors)),
		}
		winner := state.Outcome.Winner
		result.Winner = &winner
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

func projectDescriptions(descriptions []game.Description) []DescriptionView {
	views := make([]DescriptionView, 0, len(descriptions))
	for _, description := range descriptions {
		views = append(views, DescriptionView{
			Round:           description.Round,
			TieBreakAttempt: description.TieBreakAttempt,
			ActorID:         description.ActorID,
			Text:            description.Text,
		})
	}
	return views
}

func projectStatements(statements []game.Statement) []StatementView {
	views := make([]StatementView, 0, len(statements))
	for _, statement := range statements {
		views = append(views, StatementView{
			Round:     statement.Round,
			ActorID:   statement.ActorID,
			SuspectID: statement.SuspectID,
			Text:      statement.Text,
		})
	}
	return views
}

func projectVoteHistory(rounds []game.ResolvedVoteRound) []ResolvedVoteRoundView {
	views := make([]ResolvedVoteRoundView, 0, len(rounds))
	for _, round := range rounds {
		votes := make([]VoteView, 0, len(round.Votes))
		for _, vote := range round.Votes {
			votes = append(votes, VoteView{VoterID: vote.VoterID, TargetID: vote.TargetID})
		}
		views = append(views, ResolvedVoteRoundView{
			Round:           round.Round,
			TieBreakAttempt: round.TieBreakAttempt,
			Votes:           votes,
			TiedActorIDs:    append([]game.ActorID{}, round.TiedActorIDs...),
		})
	}
	return views
}

func availableActions(state game.GameState) AvailableActions {
	actions := AvailableActions{
		CanRetryBotTurn:     app.HasPendingBotTurn(state),
		CanContinueTieBreak: state.Phase == game.PhaseTieBreakPending,
		VoteTargets:         []game.ActorID{},
		SuspectTargets:      []game.ActorID{},
	}
	if state.Phase == game.PhaseDiscussing {
		actorID, found := game.NextStatementActor(state)
		if found && actorID == playerActorID && containsActorID(state.AliveActorIDs, playerActorID) {
			actions.CanDiscuss = true
			for _, suspectID := range state.AliveActorIDs {
				if suspectID != playerActorID {
					actions.SuspectTargets = append(actions.SuspectTargets, suspectID)
				}
			}
		}
	}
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
