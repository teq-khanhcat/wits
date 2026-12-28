package app

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

func TestBotStatementFailureIsNotSavedAndRetryKeepsEarlierStatements(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		proposal  ai.StatementProposal
		err       error
		wantError error
	}{
		{name: "provider error", err: errors.New("provider detail"), wantError: ai.ErrProvider},
		{
			name:      "invented quote",
			proposal:  ai.StatementProposal{SuspectID: "bot-1", Quote: "never said", Reason: "lý do"},
			wantError: ErrInvalidBotProposal,
		},
		{
			name:      "secret word",
			proposal:  ai.StatementProposal{SuspectID: "bot-1", Quote: "public", Reason: "mèo hay hổ"},
			wantError: ai.ErrStatementDisclosure,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			state := actionTestGameState(t, []game.ActorID{
				"bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7", "player",
			})
			store := &sessionTestStore{state: state, hasGame: true}
			service := actionTestGameSession(t, store)
			fake := actionTestBot()
			failing := true
			fake.DiscussFunc = func(input ai.DiscussInput) (ai.StatementProposal, error) {
				if failing && input.BotID == "bot-3" {
					return testCase.proposal, testCase.err
				}
				return testDiscuss(input)
			}
			service.bot = fake

			if _, err := service.RetryBotTurn(context.Background(), "session-a"); err != nil {
				t.Fatalf("RetryBotTurn() error = %v", err)
			}
			_, err := service.SubmitDescription(context.Background(), "session-a", "player clue")
			if !errors.Is(err, testCase.wantError) {
				t.Fatalf("SubmitDescription() error = %v, want %v", err, testCase.wantError)
			}
			before := store.state
			if before.Phase != game.PhaseDiscussing || len(before.Statements) != 2 || !HasPendingBotTurn(before) {
				t.Fatalf("after failure phase = %q with %d statements", before.Phase, len(before.Statements))
			}
			saves := store.saves
			if _, err := service.RetryBotTurn(context.Background(), "session-a"); !errors.Is(err, testCase.wantError) {
				t.Fatalf("repeated RetryBotTurn() error = %v, want %v", err, testCase.wantError)
			}
			if store.saves != saves || !reflect.DeepEqual(store.state, before) {
				t.Fatalf("failed statement changed state: saves %d -> %d", saves, store.saves)
			}

			failing = false
			next, err := service.RetryBotTurn(context.Background(), "session-a")
			if err != nil {
				t.Fatalf("RetryBotTurn() retry error = %v", err)
			}
			if len(next.Statements) != 7 || !reflect.DeepEqual(next.Statements[:2], before.Statements) ||
				next.Statements[2].ActorID != "bot-3" || HasPendingBotTurn(next) {
				t.Fatalf("retry skipped or repeated statements: %+v", next.Statements)
			}

			next, err = service.SkipStatement(context.Background(), "session-a")
			if err != nil {
				t.Fatalf("SkipStatement() error = %v", err)
			}
			voteInputs := fake.VoteInputs()
			if len(voteInputs) == 0 {
				t.Fatal("no bot voted after the discussion")
			}
			for _, input := range voteInputs {
				if len(input.Statements) != 7 {
					t.Errorf("bot %q voted with %d statements, want 7", input.BotID, len(input.Statements))
				}
			}
			for _, input := range fake.DiscussInputs() {
				if input.Word != state.Secrets[input.BotID].Word ||
					containsActionActor(input.SuspectIDs, input.BotID) ||
					len(input.SuspectIDs) != game.ActorCount-1 {
					t.Errorf("bot %q received wrong discussion input %+v", input.BotID, input)
				}
			}
			for _, input := range fake.DescribeInputs() {
				if len(input.Statements) != 0 {
					t.Errorf("bot %q received statements while describing", input.BotID)
				}
			}
		})
	}
}
