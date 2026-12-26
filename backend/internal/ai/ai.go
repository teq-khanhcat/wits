// Package ai defines the boundary between the game server and the bot AI provider.
//
// Inputs carry only one bot's own word and public information. They must never
// gain a field for assigned roles, other actors' words or the server game state.
package ai

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/teq-khanhcat/wits/backend/internal/game"
)

// ErrProvider marks a failed provider call. The caller must leave the game
// state unchanged so the same bot turn can be retried manually.
var ErrProvider = errors.New("ai provider failed")

// ProviderFailure contains only safe diagnostic information about a provider
// failure. It must never include request or response bodies.
type ProviderFailure struct {
	Reason        string
	HTTPStatus    int
	Retryable     bool
	QuotaExceeded bool
	RetryAfter    time.Duration
}

func (failure *ProviderFailure) Error() string {
	if failure.HTTPStatus != 0 {
		return fmt.Sprintf("%s: HTTP status %d", failure.Reason, failure.HTTPStatus)
	}
	return failure.Reason
}

func (*ProviderFailure) Unwrap() error {
	return ErrProvider
}

// Persona shapes how a bot talks and reasons. The caller passes the same
// persona for a bot on every call of one game.
type Persona struct {
	Voice     string
	Reasoning string
}

type Player struct {
	ID    game.ActorID
	Name  string
	Alive bool
}

// Input is what a bot may know when it acts.
type Input struct {
	BotID           game.ActorID
	Persona         Persona
	Word            string
	Players         []Player
	Round           int
	TieBreakAttempt game.TieBreakAttempt
	TiedActorIDs    []game.ActorID
	Descriptions    []game.Description
	// VoteHistory holds resolved rounds only; votes still being cast are not public.
	VoteHistory []game.ResolvedVoteRound
}

type VoteInput struct {
	Input
	CandidateIDs []game.ActorID
}

// Bot proposes actions. Proposals are untrusted: the caller validates them
// against the game rules before storing or publishing them. A non-nil error
// means there is no proposal.
type Bot interface {
	Describe(ctx context.Context, input Input) (string, error)
	Vote(ctx context.Context, input VoteInput) (game.ActorID, error)
}
