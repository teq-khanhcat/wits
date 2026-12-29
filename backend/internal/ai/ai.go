// Package ai defines the boundary between the game server and the bot AI provider.
//
// Inputs carry only one bot's own word and public information. They must never
// gain a field for assigned roles, other actors' words or the server game state.
package ai

import (
	"context"
	"errors"
	"fmt"
	"github.com/teq-khanhcat/wits/backend/internal/game"
	"golang.org/x/text/unicode/norm"
	"strings"
	"time"
	"unicode"
)

// ErrProvider marks a failed provider call. The caller must leave the game
// state unchanged so the same bot turn can be retried manually.
var ErrProvider = errors.New("ai provider failed")

const FailureCodeSecretDisclosure = "secret_disclosure"

// Output rejection codes mark a response the provider returned but the server
// refused. They are safe to report: they never carry the rejected text.
const (
	FailureCodeEmptyOutput     = "empty_output"
	FailureCodeOutputTooLong   = "output_too_long"
	FailureCodeTooManyWords    = "output_too_many_words"
	FailureCodeMalformedOutput = "malformed_output"
)

// IsOutputRejection reports whether code marks model output rejected by the
// server, as opposed to a network, quota, or HTTP failure of the provider.
func IsOutputRejection(code string) bool {
	switch code {
	case FailureCodeSecretDisclosure, FailureCodeEmptyOutput, FailureCodeOutputTooLong,
		FailureCodeTooManyWords, FailureCodeMalformedOutput:
		return true
	}
	return false
}

// ProviderFailure contains only safe diagnostic information about a provider
// failure. It must never include request or response bodies.
type ProviderFailure struct {
	Code          string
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
	// Statements are untrusted public text, supplied for discussion and votes only.
	Statements []game.Statement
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
	Discuss(ctx context.Context, input DiscussInput) (StatementProposal, error)
	Vote(ctx context.Context, input VoteInput) (game.ActorID, error)
}

// ContainsSecretWord detects a secret as a complete word or phrase, ignoring
// case, accents, and punctuation.
func ContainsSecretWord(description, word string) bool {
	return containsNormalizedWord(description, word, true)
}

// ContainsExactSecretWord detects a case-insensitive complete word or phrase
// while preserving accents.
func ContainsExactSecretWord(description, word string) bool {
	return containsNormalizedWord(description, word, false)
}

func containsNormalizedWord(description, word string, stripAccents bool) bool {
	normalizedDescription := normalizeWords(description, stripAccents)
	normalizedWord := normalizeWords(word, stripAccents)
	if normalizedWord == "" {
		return false
	}
	return strings.Contains(" "+normalizedDescription+" ", " "+normalizedWord+" ")
}

func normalizeWords(value string, stripAccents bool) string {
	var normalized strings.Builder
	pendingSpace := false
	value = strings.ToLower(value)
	if stripAccents {
		value = norm.NFD.String(value)
	}
	for _, character := range value {
		if stripAccents && unicode.Is(unicode.Mn, character) {
			continue
		}
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			if pendingSpace && normalized.Len() > 0 {
				normalized.WriteByte(' ')
			}
			normalized.WriteRune(character)
			pendingSpace = false
			continue
		}
		pendingSpace = true
	}
	return normalized.String()
}
