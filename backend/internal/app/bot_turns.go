package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

var botPersonas = map[game.ActorID]ai.Persona{
	"bot-1": {Voice: "thân thiện, nói ngắn gọn", Reasoning: "chú ý những chi tiết không nhất quán"},
	"bot-2": {Voice: "điềm tĩnh và phân tích", Reasoning: "so sánh các gợi ý đã công khai"},
	"bot-3": {Voice: "dè dặt, thường cân nhắc nhiều khả năng", Reasoning: "ưu tiên bằng chứng thay vì phỏng đoán"},
	"bot-4": {Voice: "vui vẻ với chút hài hước", Reasoning: "để ý ai đang né tránh câu hỏi"},
	"bot-5": {Voice: "thẳng thắn và tự tin", Reasoning: "tìm dấu hiệu một người hiểu sai chủ đề"},
	"bot-6": {Voice: "nhẹ nhàng, diễn đạt tự nhiên", Reasoning: "xem xét sự nhất quán giữa các vòng"},
	"bot-7": {Voice: "tò mò và cởi mở", Reasoning: "đặt các mô tả cạnh nhau trước khi kết luận"},
}

// PersonaForBot returns the fixed voice and reasoning direction for one bot.
func PersonaForBot(botID game.ActorID) (ai.Persona, bool) {
	persona, ok := botPersonas[botID]
	return persona, ok
}

func (session *GameSession) advanceBotTurns(
	ctx context.Context,
	sessionID string,
	state game.GameState,
) (game.GameState, error) {
	for {
		if err := ctx.Err(); err != nil {
			return state, err
		}
		switch state.Phase {
		case game.PhaseTieBreakPending:
			return state, nil

		case game.PhaseDescribing:
			actorID, found := nextDescriptionActor(state)
			if !found {
				return state, errors.New("description phase has no remaining actor")
			}
			if actorID == playerActorID {
				return state, nil
			}

			input, err := session.botInput(state, actorID)
			if err != nil {
				return state, err
			}
			description, err := session.bot.Describe(ctx, input)
			if err != nil {
				return state, fmt.Errorf("bot description failed: %w", err)
			}
			if err := ctx.Err(); err != nil {
				return state, err
			}
			next, err := game.SubmitDescription(state, actorID, description)
			if err != nil {
				return state, fmt.Errorf("%w: description: %v", ErrInvalidBotProposal, err)
			}
			if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
				return state, fmt.Errorf("save bot description: %w", err)
			}
			state = next

		case game.PhaseDiscussing:
			actorID, found := game.NextStatementActor(state)
			if !found {
				return state, errors.New("discussion phase has no remaining actor")
			}
			if actorID == playerActorID {
				return state, nil
			}

			input, err := session.discussInput(state, actorID)
			if err != nil {
				return state, err
			}
			proposal, err := session.bot.Discuss(ctx, input)
			if err != nil {
				return state, fmt.Errorf("bot statement failed: %w", err)
			}
			if err := ctx.Err(); err != nil {
				return state, err
			}
			text, err := ai.BuildStatement(input, proposal)
			if err != nil {
				return state, fmt.Errorf("%w: statement: %w", ErrInvalidBotProposal, err)
			}
			next, err := game.SubmitStatement(state, actorID, proposal.SuspectID, text)
			if err != nil {
				return state, fmt.Errorf("%w: statement: %v", ErrInvalidBotProposal, err)
			}
			if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
				return state, fmt.Errorf("save bot statement: %w", err)
			}
			state = next

		case game.PhaseVoting:
			certain, err := game.MainPlayerEliminationIsCertain(state)
			if err != nil {
				return state, fmt.Errorf("check player elimination: %w", err)
			}
			if certain {
				next, err := game.ResolveCertainMainPlayerElimination(state)
				if err != nil {
					return state, fmt.Errorf("resolve certain player elimination: %w", err)
				}
				if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
					return state, fmt.Errorf("save resolved vote: %w", err)
				}
				return next, nil
			}

			if voters := pendingBotVoters(state); len(voters) > 0 {
				next, err := session.collectBotVotes(ctx, sessionID, state, voters)
				if err != nil {
					return next, err
				}
				state = next
				if state.Phase == game.PhaseFinished {
					return state, nil
				}
				continue
			}

			if len(state.CurrentVotes) != len(state.EligibleVoterIDs) {
				return state, nil
			}
			next, err := session.resolveCompletedVote(state)
			if err != nil {
				return state, fmt.Errorf("resolve completed vote: %w", err)
			}
			if next.Phase == game.PhaseRoundComplete {
				next, err = session.beginNextRound(next)
				if err != nil {
					return state, err
				}
			}
			if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
				return state, fmt.Errorf("save resolved vote: %w", err)
			}
			state = next

		case game.PhaseRoundComplete:
			next, err := session.beginNextRound(state)
			if err != nil {
				return state, err
			}
			if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
				return state, fmt.Errorf("save next round: %w", err)
			}
			state = next

		case game.PhaseFinished:
			return state, nil

		default:
			return state, fmt.Errorf("cannot advance bots in phase %q", state.Phase)
		}
	}
}

func (session *GameSession) beginNextRound(state game.GameState) (game.GameState, error) {
	order, err := randomDescriptionOrder(state.AliveActorIDs, session.random)
	if err != nil {
		return game.GameState{}, fmt.Errorf("select next-round description order: %w", err)
	}
	next, err := game.BeginNextRound(state, order)
	if err != nil {
		return game.GameState{}, fmt.Errorf("begin next round: %w", err)
	}
	return next, nil
}

func (session *GameSession) botInput(state game.GameState, botID game.ActorID) (ai.Input, error) {
	secret, ok := state.Secrets[botID]
	if !ok {
		return ai.Input{}, fmt.Errorf("bot %q is missing its secret", botID)
	}
	persona, ok := PersonaForBot(botID)
	if !ok {
		return ai.Input{}, fmt.Errorf("bot %q has no persona", botID)
	}

	players := make([]ai.Player, 0, len(state.Actors))
	for _, actor := range state.Actors {
		players = append(players, ai.Player{
			ID:    actor.ID,
			Name:  actor.Name,
			Alive: containsBotActor(state.AliveActorIDs, actor.ID),
		})
	}
	voteHistory := cloneVoteHistory(state.ResolvedVoteRounds)
	return ai.Input{
		BotID:           botID,
		Persona:         persona,
		Word:            secret.Word,
		Players:         players,
		Round:           state.Round,
		TieBreakAttempt: state.TieBreakAttempt,
		TiedActorIDs:    slices.Clone(state.TiedActorIDs),
		Descriptions:    slices.Clone(state.Descriptions),
		VoteHistory:     voteHistory,
	}, nil
}

func (session *GameSession) voteInput(state game.GameState, botID game.ActorID) (ai.VoteInput, error) {
	input, err := session.botInput(state, botID)
	if err != nil {
		return ai.VoteInput{}, err
	}
	input.Statements = slices.Clone(state.Statements)
	voteTargets := state.AliveActorIDs
	if len(state.TiedActorIDs) > 0 {
		voteTargets = state.TiedActorIDs
	}
	return ai.VoteInput{
		Input:        input,
		CandidateIDs: otherActorIDs(voteTargets, botID),
	}, nil
}

func (session *GameSession) discussInput(state game.GameState, botID game.ActorID) (ai.DiscussInput, error) {
	input, err := session.botInput(state, botID)
	if err != nil {
		return ai.DiscussInput{}, err
	}
	input.Statements = slices.Clone(state.Statements)
	return ai.DiscussInput{
		Input:      input,
		SuspectIDs: otherActorIDs(state.AliveActorIDs, botID),
	}, nil
}

func otherActorIDs(actorIDs []game.ActorID, excluded game.ActorID) []game.ActorID {
	others := make([]game.ActorID, 0, len(actorIDs))
	for _, actorID := range actorIDs {
		if actorID != excluded {
			others = append(others, actorID)
		}
	}
	return others
}

func nextDescriptionActor(state game.GameState) (game.ActorID, bool) {
	for _, actorID := range state.DescriptionOrder {
		described := false
		for _, description := range state.Descriptions {
			if description.Round == state.Round &&
				description.TieBreakAttempt == state.TieBreakAttempt &&
				description.ActorID == actorID {
				described = true
				break
			}
		}
		if !described {
			return actorID, true
		}
	}
	return "", false
}

type botVoteResult struct {
	voterID  game.ActorID
	targetID game.ActorID
	err      error
}

func (session *GameSession) collectBotVotes(
	ctx context.Context,
	sessionID string,
	state game.GameState,
	voters []game.ActorID,
) (game.GameState, error) {
	voteCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan botVoteResult, len(voters))
	for _, actorID := range voters {
		input, err := session.voteInput(state, actorID)
		if err != nil {
			results <- botVoteResult{voterID: actorID, err: err}
			continue
		}
		go func(actorID game.ActorID, input ai.VoteInput) {
			targetID, err := session.bot.Vote(voteCtx, input)
			if err != nil {
				results <- botVoteResult{
					voterID: actorID,
					err:     fmt.Errorf("bot vote failed: %w", err),
				}
				return
			}
			results <- botVoteResult{voterID: actorID, targetID: targetID}
		}(actorID, input)
	}

	var firstErr error
	for range voters {
		var result botVoteResult
		select {
		case result = <-results:
		case <-ctx.Done():
			return state, ctx.Err()
		}
		if err := ctx.Err(); err != nil {
			return state, err
		}
		if result.err != nil {
			if firstErr == nil {
				firstErr = result.err
			}
			continue
		}

		next, err := game.SubmitVote(state, result.voterID, result.targetID)
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("%w: vote: %v", ErrInvalidBotProposal, err)
			}
			continue
		}
		if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
			return state, fmt.Errorf("save bot vote: %w", err)
		}
		state = next

		certain, err := game.MainPlayerEliminationIsCertain(state)
		if err != nil {
			return state, fmt.Errorf("check player elimination: %w", err)
		}
		if certain {
			next, err := game.ResolveCertainMainPlayerElimination(state)
			if err != nil {
				return state, fmt.Errorf("resolve certain player elimination: %w", err)
			}
			if err := session.store.SaveGame(ctx, sessionID, next); err != nil {
				return state, fmt.Errorf("save resolved vote: %w", err)
			}
			return next, nil
		}
	}
	if firstErr != nil {
		return state, firstErr
	}
	return state, nil
}

func pendingBotVoters(state game.GameState) []game.ActorID {
	var pending []game.ActorID
	for _, actorID := range state.EligibleVoterIDs {
		if actorID == playerActorID {
			continue
		}
		voted := false
		for _, vote := range state.CurrentVotes {
			if vote.VoterID == actorID {
				voted = true
				break
			}
		}
		if !voted {
			pending = append(pending, actorID)
		}
	}
	return pending
}

func HasPendingBotTurn(state game.GameState) bool {
	switch state.Phase {
	case game.PhaseDescribing:
		actorID, found := nextDescriptionActor(state)
		return found && actorID != playerActorID
	case game.PhaseDiscussing:
		actorID, found := game.NextStatementActor(state)
		return found && actorID != playerActorID
	case game.PhaseVoting:
		return len(pendingBotVoters(state)) > 0
	default:
		return false
	}
}

func cloneVoteHistory(rounds []game.ResolvedVoteRound) []game.ResolvedVoteRound {
	cloned := make([]game.ResolvedVoteRound, len(rounds))
	for index, round := range rounds {
		cloned[index] = round
		cloned[index].Votes = slices.Clone(round.Votes)
		cloned[index].TiedActorIDs = slices.Clone(round.TiedActorIDs)
	}
	return cloned
}

func containsBotActor(actorIDs []game.ActorID, target game.ActorID) bool {
	for _, actorID := range actorIDs {
		if actorID == target {
			return true
		}
	}
	return false
}
