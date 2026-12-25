package ai

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/teq-khanhcat/wits/backend/internal/game"
)

var errScriptExhausted = errors.New("fake has no scripted reply left")

type DescribeReply struct {
	Text string
	Err  error
}

type VoteReply struct {
	TargetID game.ActorID
	Err      error
}

// Fake is a scripted Bot for tests. Each call consumes the next reply and
// records the input it received. A call with no reply left fails.
type Fake struct {
	DescribeReplies []DescribeReply
	VoteReplies     []VoteReply
	// VoteFunc, when set, answers votes by input so concurrent callers stay deterministic.
	VoteFunc func(VoteInput) (game.ActorID, error)

	mu             sync.Mutex
	describeInputs []Input
	voteInputs     []VoteInput
}

var _ Bot = (*Fake)(nil)

func (f *Fake) Describe(ctx context.Context, input Input) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", providerError(err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	call := len(f.describeInputs)
	f.describeInputs = append(f.describeInputs, cloneInput(input))
	if call >= len(f.DescribeReplies) {
		return "", providerError(errScriptExhausted)
	}
	reply := f.DescribeReplies[call]
	if reply.Err != nil {
		return "", providerError(reply.Err)
	}
	return reply.Text, nil
}

func (f *Fake) Vote(ctx context.Context, input VoteInput) (game.ActorID, error) {
	if err := ctx.Err(); err != nil {
		return "", providerError(err)
	}
	f.mu.Lock()
	call := len(f.voteInputs)
	f.voteInputs = append(f.voteInputs, cloneVoteInput(input))
	f.mu.Unlock()
	if f.VoteFunc != nil {
		targetID, err := f.VoteFunc(input)
		if err != nil {
			return "", providerError(err)
		}
		return targetID, nil
	}
	if call >= len(f.VoteReplies) {
		return "", providerError(errScriptExhausted)
	}
	reply := f.VoteReplies[call]
	if reply.Err != nil {
		return "", providerError(reply.Err)
	}
	return reply.TargetID, nil
}

func (f *Fake) DescribeInputs() []Input {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.describeInputs)
}

func (f *Fake) VoteInputs() []VoteInput {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.voteInputs)
}

func providerError(err error) error {
	return fmt.Errorf("%w: %w", ErrProvider, err)
}

func cloneInput(input Input) Input {
	input.Players = slices.Clone(input.Players)
	input.TiedActorIDs = slices.Clone(input.TiedActorIDs)
	input.Descriptions = slices.Clone(input.Descriptions)
	input.VoteHistory = slices.Clone(input.VoteHistory)
	for index := range input.VoteHistory {
		input.VoteHistory[index].Votes = slices.Clone(input.VoteHistory[index].Votes)
		input.VoteHistory[index].TiedActorIDs = slices.Clone(input.VoteHistory[index].TiedActorIDs)
	}
	return input
}

func cloneVoteInput(input VoteInput) VoteInput {
	input.Input = cloneInput(input.Input)
	input.CandidateIDs = slices.Clone(input.CandidateIDs)
	return input
}
