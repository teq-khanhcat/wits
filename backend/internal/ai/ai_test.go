package ai

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/teq-khanhcat/wits/backend/internal/game"
)

func TestSecretWordDetectionSupportsExactAndNormalizedForms(t *testing.T) {
	for _, test := range []struct {
		description       string
		word              string
		exact, normalized bool
	}{
		{description: "MẶT TRỜI lên cao", word: "mặt trời", exact: true, normalized: true},
		{description: "Mat - troi lên cao", word: "mặt trời", exact: false, normalized: true},
		{description: "A sunny day", word: "sun", exact: false, normalized: false},
	} {
		if got := ContainsExactSecretWord(test.description, test.word); got != test.exact {
			t.Errorf("ContainsExactSecretWord(%q, %q) = %t, want %t",
				test.description, test.word, got, test.exact)
		}
		if got := ContainsSecretWord(test.description, test.word); got != test.normalized {
			t.Errorf("ContainsSecretWord(%q, %q) = %t, want %t",
				test.description, test.word, got, test.normalized)
		}
	}
}

func TestFakeFailureIsExplicitAndRetryable(t *testing.T) {
	cause := errors.New("unavailable")
	fake := &Fake{
		DescribeReplies: []DescribeReply{{Text: "ignored", Err: cause}, {Text: "clue"}},
		VoteReplies:     []VoteReply{{TargetID: "ignored", Err: cause}, {TargetID: "actor-2"}},
	}
	ctx := context.Background()

	text, err := fake.Describe(ctx, Input{BotID: "actor-1"})
	if text != "" || !errors.Is(err, ErrProvider) || !errors.Is(err, cause) {
		t.Fatalf("Describe() = %q, %v; want empty proposal and provider error", text, err)
	}
	text, err = fake.Describe(ctx, Input{BotID: "actor-1"})
	if err != nil || text != "clue" {
		t.Fatalf("retried Describe() = %q, %v", text, err)
	}

	target, err := fake.Vote(ctx, VoteInput{})
	if target != "" || !errors.Is(err, ErrProvider) || !errors.Is(err, cause) {
		t.Fatalf("Vote() = %q, %v; want empty proposal and provider error", target, err)
	}
	target, err = fake.Vote(ctx, VoteInput{})
	if err != nil || target != "actor-2" {
		t.Fatalf("retried Vote() = %q, %v", target, err)
	}
}

func TestFakeFailsWithoutScriptOrWithCancelledContext(t *testing.T) {
	_, err := (&Fake{}).Describe(context.Background(), Input{})
	if !errors.Is(err, ErrProvider) {
		t.Fatalf("Describe() without a reply error = %v", err)
	}
	_, err = (&Fake{}).Vote(context.Background(), VoteInput{})
	if !errors.Is(err, ErrProvider) {
		t.Fatalf("Vote() without a reply error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fake := &Fake{DescribeReplies: []DescribeReply{{Text: "clue"}}}
	text, err := fake.Describe(ctx, Input{})
	if text != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("Describe() with cancelled context = %q, %v", text, err)
	}
}

func TestFakeRecordsInputSnapshot(t *testing.T) {
	fake := &Fake{VoteReplies: []VoteReply{{TargetID: "actor-2"}}}
	input := VoteInput{
		Input: Input{
			BotID: "actor-1",
			Word:  "mèo",
			VoteHistory: []game.ResolvedVoteRound{
				{Votes: []game.Vote{{VoterID: "actor-1", TargetID: "actor-2"}}},
			},
		},
		CandidateIDs: []game.ActorID{"actor-2"},
	}
	if _, err := fake.Vote(context.Background(), input); err != nil {
		t.Fatalf("Vote() error = %v", err)
	}
	input.CandidateIDs[0] = "changed"
	input.VoteHistory[0].Votes[0].TargetID = "changed"

	recorded := fake.VoteInputs()
	if len(recorded) != 1 ||
		recorded[0].CandidateIDs[0] != "actor-2" ||
		recorded[0].VoteHistory[0].Votes[0].TargetID != "actor-2" {
		t.Fatalf("recorded inputs = %+v", recorded)
	}
}

// Guards the information boundary: a new input field needs a deliberate update
// here after checking it cannot carry roles or another actor's secret.
func TestBotInputsExposeOnlyAllowedFields(t *testing.T) {
	allowed := map[reflect.Type][]string{
		reflect.TypeOf(Input{}): {
			"BotID", "Persona", "Word", "Players", "Round",
			"TieBreakAttempt", "TiedActorIDs", "Descriptions", "VoteHistory",
			"Statements",
		},
		reflect.TypeOf(DiscussInput{}): {"Input", "SuspectIDs"},
		reflect.TypeOf(VoteInput{}):    {"Input", "CandidateIDs"},
		reflect.TypeOf(Player{}):       {"ID", "Name", "Alive"},
	}
	for inputType, want := range allowed {
		var got []string
		for index := range inputType.NumField() {
			got = append(got, inputType.Field(index).Name)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s fields = %v, want %v", inputType.Name(), got, want)
		}
	}
}
