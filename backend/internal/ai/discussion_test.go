package ai

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/teq-khanhcat/wits/backend/internal/game"
)

func discussTestInput() DiscussInput {
	return DiscussInput{
		Input: Input{
			BotID: "bot-1",
			Word:  "mặt trời",
			Descriptions: []game.Description{
				{Round: 1, ActorID: "bot-2", Text: "Thường thấy khi đi biển."},
				{Round: 1, ActorID: "bot-3", Text: "Mặt-trời!"},
			},
		},
		SuspectIDs: []game.ActorID{"bot-2", "bot-3", "bot-4"},
	}
}

func TestBuildStatement(t *testing.T) {
	for _, test := range []struct {
		name     string
		proposal StatementProposal
		want     string
	}{
		{"verbatim quote", StatementProposal{"bot-2", "Đi Biển", "gợi ý quá rộng"}, "“Đi Biển” – gợi ý quá rộng"},
		{"no description to quote", StatementProposal{"bot-4", "", "chưa rõ ý"}, "chưa rõ ý"},
		{"only the secret to quote", StatementProposal{"bot-3", "", "lộ liễu"}, "lộ liễu"},
		{"self", StatementProposal{"bot-1", "", "lý do"}, ""},
		{"unknown suspect", StatementProposal{"bot-9", "", "lý do"}, ""},
		{"missing quote", StatementProposal{"bot-2", "", "lý do"}, ""},
		{"invented quote", StatementProposal{"bot-2", "lên núi", "lý do"}, ""},
		{"partial word quote", StatementProposal{"bot-2", "đi biể", "lý do"}, ""},
		{"other player's quote", StatementProposal{"bot-4", "đi biển", "lý do"}, ""},
		{"empty reason", StatementProposal{"bot-2", "đi biển", " "}, ""},
		{"quoted claim in reason", StatementProposal{"bot-2", "đi biển", "đã nói \"lên núi\""}, ""},
		{"multiline reason", StatementProposal{"bot-2", "đi biển", "một\nhai"}, ""},
		{"too long", StatementProposal{"bot-2", "đi biển", strings.Repeat("a", game.MaxStatementRunes)}, ""},
		{"secret in reason", StatementProposal{"bot-2", "đi biển", "không giống MAT TROI"}, ""},
		{"secret in quote", StatementProposal{"bot-3", "Mặt-trời", "lộ liễu"}, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := BuildStatement(discussTestInput(), test.proposal)
			if got != test.want || (err == nil) != (test.want != "") {
				t.Fatalf("BuildStatement() = %q, %v; want %q", got, err, test.want)
			}
		})
	}
}

func TestGeminiDiscuss(t *testing.T) {
	const valid = `{"suspect_id":"bot-2","quote":"đi biển","reason":"gợi ý quá rộng"}`

	t.Run("retries one rejected statement", func(t *testing.T) {
		var calls atomic.Int32
		server := geminiServerWithTexts(t, []string{
			`{"suspect_id":"bot-2","quote":"lên núi","reason":"bịa"}`, valid,
		}, &calls)
		defer server.Close()
		provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

		proposal, err := provider.Discuss(context.Background(), discussTestInput())
		if err != nil || proposal.Quote != "đi biển" || calls.Load() != 2 {
			t.Fatalf("Discuss() = %+v, %v after %d calls", proposal, err, calls.Load())
		}
	})

	t.Run("reports disclosure without the word", func(t *testing.T) {
		server := geminiServerWithText(t, `{"suspect_id":"bot-2","quote":"đi biển","reason":"không phải mặt trời"}`, nil)
		defer server.Close()
		provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

		_, err := provider.Discuss(context.Background(), discussTestInput())
		var failure *ProviderFailure
		if !errors.As(err, &failure) || failure.Code != FailureCodeSecretDisclosure ||
			strings.Contains(err.Error(), "mặt trời") {
			t.Fatalf("Discuss() error = %v; want safe secret-disclosure failure", err)
		}
	})
}
