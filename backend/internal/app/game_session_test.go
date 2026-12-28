package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

type sessionTestStore struct {
	usedPairIDs []string
	state       game.GameState
	hasGame     bool
	saves       int
}

func (store *sessionTestStore) CreateGame(
	_ context.Context,
	_ string,
	factory GameFactory,
) (game.GameState, error) {
	pairID, state, err := factory(append([]string(nil), store.usedPairIDs...))
	if err != nil {
		return game.GameState{}, err
	}
	store.usedPairIDs = append(store.usedPairIDs, pairID)
	store.state = state
	store.hasGame = true
	store.saves++
	return state, nil
}

func (store *sessionTestStore) LoadGame(context.Context, string) (game.GameState, bool, error) {
	return store.state, store.hasGame, nil
}

func (store *sessionTestStore) SaveGame(_ context.Context, _ string, state game.GameState) error {
	store.state = state
	store.saves++
	return nil
}

type sessionTestWordPairs struct {
	pairs []game.WordPair
	err   error
}

func (source sessionTestWordPairs) Load() ([]game.WordPair, error) {
	return source.pairs, source.err
}

type sessionTestRandom struct {
	values []int
	call   int
}

type cancellationAwareBot struct {
	ai.Bot
	waitingVoters map[game.ActorID]struct{}
	cancelled     chan<- game.ActorID
}

func (bot *cancellationAwareBot) Vote(
	ctx context.Context,
	input ai.VoteInput,
) (game.ActorID, error) {
	if _, wait := bot.waitingVoters[input.BotID]; wait {
		<-ctx.Done()
		bot.cancelled <- input.BotID
		return "", ctx.Err()
	}
	return bot.Bot.Vote(ctx, input)
}

func (random *sessionTestRandom) Intn(n int) int {
	value := random.values[random.call]
	random.call++
	return value % n
}

func TestGameSessionStartsAndResumesEightActorGame(t *testing.T) {
	store := &sessionTestStore{}
	service, err := NewGameSession(store, sessionTestWordPairs{pairs: []game.WordPair{{
		ID:           "pair-1",
		Topic:        "Động vật",
		PartOfSpeech: game.WordPartOfSpeechNoun,
		WordA:        "mèo",
		WordB:        "hổ",
	}}}, &sessionTestRandom{values: []int{0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}}, actionTestBot())
	if err != nil {
		t.Fatalf("NewGameSession() error = %v", err)
	}

	created, err := service.Start(context.Background(), "session-a", "  Người chơi  ")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if len(created.Actors) != 8 {
		t.Fatalf("actor count = %d, want 8", len(created.Actors))
	}
	if created.Actors[0].ID != "player" {
		t.Fatalf("player actor ID = %q, want player", created.Actors[0].ID)
	}
	if created.Actors[0].Name != "Người chơi" {
		t.Fatalf("player name = %q, want trimmed name", created.Actors[0].Name)
	}
	for index, actor := range created.Actors[1:] {
		wantID := game.ActorID(fmt.Sprintf("bot-%d", index+1))
		if actor.ID != wantID {
			t.Errorf("bot actor %d ID = %q, want %q", index+1, actor.ID, wantID)
		}
	}
	if len(created.Secrets) != 8 {
		t.Fatalf("secret count = %d, want 8", len(created.Secrets))
	}

	spyCount := 0
	for _, secret := range created.Secrets {
		switch secret.Role {
		case game.RoleSpy:
			spyCount++
			if secret.Word != "mèo" {
				t.Errorf("spy word = %q, want mèo", secret.Word)
			}
		case game.RoleCivilian:
			if secret.Word != "hổ" {
				t.Errorf("civilian word = %q, want hổ", secret.Word)
			}
		default:
			t.Errorf("unexpected actor role %q", secret.Role)
		}
	}
	if spyCount != game.SpyCount {
		t.Fatalf("spy count = %d, want %d", spyCount, game.SpyCount)
	}
	if created.Phase != game.PhaseDescribing || len(created.Descriptions) != game.ActorCount-1 {
		t.Fatalf("start state = phase %q with %d descriptions, want all bots described before the player turn",
			created.Phase, len(created.Descriptions))
	}
	for _, description := range created.Descriptions {
		if description.Round != created.Round || description.ActorID == "player" {
			t.Errorf("initial round description = %+v, want a bot description for round %d",
				description, created.Round)
		}
	}
	if got := created.DescriptionOrder[len(created.DescriptionOrder)-1]; got != "player" {
		t.Errorf("initial round's last actor = %q, want player", got)
	}

	recovered, found, err := service.Resume(context.Background(), "session-a")
	if err != nil {
		t.Fatalf("Resume() error = %v", err)
	}
	if !found || !reflect.DeepEqual(recovered, created) {
		t.Fatalf("recovered game found = %t; state matches created = %t", found, reflect.DeepEqual(recovered, created))
	}
}

func TestGameSessionInvalidWordPairsDoNotPersistGame(t *testing.T) {
	store := &sessionTestStore{}
	service, err := NewGameSession(store, sessionTestWordPairs{}, &sessionTestRandom{}, actionTestBot())
	if err != nil {
		t.Fatalf("NewGameSession() error = %v", err)
	}

	_, err = service.Start(context.Background(), "session-a", "Player")
	if err == nil || !strings.Contains(err.Error(), "word-pair dataset must not be empty") {
		t.Fatalf("Start() error = %v, want clear invalid dataset error", err)
	}
	if store.hasGame || len(store.usedPairIDs) != 0 || store.saves != 0 {
		t.Fatalf("invalid word data persisted state: hasGame=%t usedPairs=%v saves=%d",
			store.hasGame, store.usedPairIDs, store.saves)
	}
	if _, found, err := service.Resume(context.Background(), "session-a"); err != nil || found {
		t.Fatalf("Resume() after rejected creation = found %t, error %v; want no game", found, err)
	}
}

func TestGameSessionPropagatesStoreAndPairSourceErrors(t *testing.T) {
	wantErr := errors.New("database unavailable")
	store := &sessionTestStore{}
	service, err := NewGameSession(store, sessionTestWordPairs{err: wantErr}, &sessionTestRandom{}, actionTestBot())
	if err != nil {
		t.Fatalf("NewGameSession() error = %v", err)
	}
	_, err = service.Start(context.Background(), "session-a", "Player")
	if !errors.Is(err, wantErr) {
		t.Fatalf("Start() error = %v, want wrapped source error %v", err, wantErr)
	}
	if store.hasGame || store.saves != 0 {
		t.Fatalf("source error persisted state: hasGame=%t saves=%d", store.hasGame, store.saves)
	}

	_, err = service.Start(context.Background(), "", "Player")
	if err == nil {
		t.Fatal("Start() with empty session ID must fail")
	}
	_, err = service.Start(context.Background(), "session-a", " ")
	if err == nil {
		t.Fatal("Start() with empty player name must fail")
	}
}

func TestSubmitDescriptionPersistsOnlyValidPlayerTurn(t *testing.T) {
	state := actionTestGameState(t, []game.ActorID{
		"bot-1", "player", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	})
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)

	_, err := service.SubmitDescription(context.Background(), "session-a", "player description")
	requireActionError(t, err, game.ErrNotYourTurn)
	if store.saves != 0 || !reflect.DeepEqual(store.state, state) {
		t.Fatalf("invalid description changed state: saves=%d", store.saves)
	}
}

func TestBotInputsContainOnlyOwnSecretAndPublicGameHistory(t *testing.T) {
	order := []game.ActorID{"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7"}
	state := actionTestGameState(t, order)
	state.Descriptions = []game.Description{{
		Round: 1, ActorID: "player", Text: "player clue",
	}}
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)
	fake := actionTestBot()
	service.bot = fake

	next, err := service.RetryBotTurn(context.Background(), "session-a")
	if err != nil {
		t.Fatalf("RetryBotTurn() error = %v", err)
	}
	if next.Phase != game.PhaseDiscussing || len(next.Statements) != game.ActorCount-1 {
		t.Fatalf("after bot turns phase = %q with %d statements, want the player's statement turn",
			next.Phase, len(next.Statements))
	}
	next, err = service.SkipStatement(context.Background(), "session-a")
	if err != nil {
		t.Fatalf("SkipStatement() error = %v", err)
	}
	if next.Phase != game.PhaseVoting || len(next.CurrentVotes) != 7 {
		t.Fatalf("bot turns left phase %q with %d votes, want voting with 7 bot votes",
			next.Phase, len(next.CurrentVotes))
	}

	describeInputs := fake.DescribeInputs()
	voteInputs := fake.VoteInputs()
	slices.SortFunc(voteInputs, func(a, b ai.VoteInput) int { return strings.Compare(string(a.BotID), string(b.BotID)) })
	if len(describeInputs) != 7 || len(voteInputs) != 7 {
		t.Fatalf("AI calls = %d descriptions and %d votes; want 7 each",
			len(describeInputs), len(voteInputs))
	}
	inputType := reflect.TypeOf(ai.Input{})
	for _, field := range []string{"Role", "Secrets", "GameState"} {
		if _, found := inputType.FieldByName(field); found {
			t.Errorf("AI input exposes private field %q", field)
		}
	}
	for index, botID := range order[1:] {
		descriptionInput := describeInputs[index]
		voteInput := voteInputs[index]
		if descriptionInput.BotID != botID || voteInput.BotID != botID {
			t.Errorf("bot inputs at index %d target %q and %q, want %q",
				index, descriptionInput.BotID, voteInput.BotID, botID)
		}
		wantWord := state.Secrets[botID].Word
		if descriptionInput.Word != wantWord || voteInput.Word != wantWord {
			t.Errorf("bot %q received words %q/%q, want only its own word %q",
				botID, descriptionInput.Word, voteInput.Word, wantWord)
		}
		if len(descriptionInput.Players) != game.ActorCount ||
			len(descriptionInput.Descriptions) != index+1 ||
			len(voteInput.Descriptions) != game.ActorCount {
			t.Errorf("bot %q received unexpected public game history lengths %d/%d",
				botID, len(descriptionInput.Descriptions), len(voteInput.Descriptions))
		}
		if voteInput.Persona != descriptionInput.Persona {
			t.Errorf("bot %q changed persona between description and vote", botID)
		}
		if len(voteInput.CandidateIDs) != game.ActorCount-1 ||
			containsActionActor(voteInput.CandidateIDs, botID) {
			t.Errorf("bot %q received invalid vote candidates %v", botID, voteInput.CandidateIDs)
		}
		if len(voteInput.VoteHistory) != 0 {
			t.Errorf("bot %q received unpublished current-round votes", botID)
		}
	}
}

func TestBotVotesRunConcurrently(t *testing.T) {
	order := []game.ActorID{"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7"}
	state := actionTestGameState(t, order)
	state.Descriptions = []game.Description{{Round: 1, ActorID: "player", Text: "player clue"}}
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)
	fake := actionTestBot()
	// Every vote blocks until all seven are in flight, so a sequential loop would deadlock.
	var arrived sync.WaitGroup
	arrived.Add(game.ActorCount - 1)
	fake.VoteFunc = func(input ai.VoteInput) (game.ActorID, error) {
		arrived.Done()
		arrived.Wait()
		if input.BotID == "bot-1" {
			return "player", nil
		}
		return "bot-1", nil
	}
	service.bot = fake

	done := make(chan error, 1)
	go func() {
		_, err := service.RetryBotTurn(context.Background(), "session-a")
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("RetryBotTurn() error = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("bot votes did not run concurrently")
	}
}

func TestBotsCanVoteToEliminatePlayer(t *testing.T) {
	order := []game.ActorID{"bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7", "player"}
	state := actionTestGameState(t, order)
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)
	votes := make([]ai.VoteReply, game.ActorCount-1)
	for index := range votes {
		votes[index] = ai.VoteReply{TargetID: "player"}
	}
	fake := &ai.Fake{
		DescribeReplies: make([]ai.DescribeReply, game.ActorCount-1),
		VoteReplies:     votes,
		DiscussFunc:     testDiscuss,
	}
	for index := range fake.DescribeReplies {
		fake.DescribeReplies[index] = ai.DescribeReply{Text: "a public clue"}
	}
	service.bot = fake

	state, err := service.RetryBotTurn(context.Background(), "session-a")
	if err != nil {
		t.Fatalf("RetryBotTurn() before player description error = %v", err)
	}
	state, err = service.SubmitDescription(context.Background(), "session-a", "a suspicious clue")
	if err != nil {
		t.Fatalf("SubmitDescription() error = %v", err)
	}
	state, err = service.SkipStatement(context.Background(), "session-a")
	if err != nil {
		t.Fatalf("SkipStatement() error = %v", err)
	}
	if state.Phase != game.PhaseFinished ||
		state.Outcome == nil ||
		state.Outcome.EliminatedActorID != playerActorID ||
		state.Outcome.Winner != "" {
		t.Fatalf("state after certain player elimination = phase %q outcome %+v",
			state.Phase, state.Outcome)
	}

	voteInputs := fake.VoteInputs()
	if len(voteInputs) < 5 || len(voteInputs) > game.ActorCount-1 {
		t.Fatalf("bot vote inputs = %d, want at least five and at most seven", len(voteInputs))
	}
	for _, voteInput := range voteInputs {
		if !containsActionActor(voteInput.CandidateIDs, playerActorID) {
			t.Errorf("bot %q was not given the player as a vote candidate: %v",
				voteInput.BotID, voteInput.CandidateIDs)
		}
		if !containsDescription(voteInput.Descriptions, playerActorID, "a suspicious clue") {
			t.Errorf("bot %q did not receive the player's public description", voteInput.BotID)
		}
	}
	if len(state.ResolvedVoteRounds) != 1 ||
		len(state.ResolvedVoteRounds[0].Votes) < 5 {
		t.Fatalf("resolved ballots = %+v, want at least five received votes", state.ResolvedVoteRounds)
	}
	for _, vote := range state.ResolvedVoteRounds[0].Votes {
		if vote.TargetID != playerActorID {
			t.Errorf("bot %q vote target = %q, want player", vote.VoterID, vote.TargetID)
		}
	}
	if !reflect.DeepEqual(store.state, state) {
		t.Fatal("early player elimination was not saved")
	}
}

func TestCertainPlayerEliminationCancelsPendingBotVotes(t *testing.T) {
	state := actionTestGameState(t, []game.ActorID{
		"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	})
	state.Phase = game.PhaseVoting
	state.EligibleVoterIDs = slices.Clone(state.AliveActorIDs)
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)
	fake := &ai.Fake{
		VoteFunc: func(ai.VoteInput) (game.ActorID, error) {
			return playerActorID, nil
		},
	}
	cancelled := make(chan game.ActorID, 2)
	service.bot = &cancellationAwareBot{
		Bot:           fake,
		waitingVoters: map[game.ActorID]struct{}{"bot-6": {}, "bot-7": {}},
		cancelled:     cancelled,
	}

	result := make(chan game.GameState, 1)
	errs := make(chan error, 1)
	go func() {
		next, err := service.RetryBotTurn(context.Background(), "session-a")
		result <- next
		errs <- err
	}()

	var resolved game.GameState
	select {
	case resolved = <-result:
	case <-time.After(5 * time.Second):
		t.Fatal("RetryBotTurn() waited for bot votes after player elimination was certain")
	}
	if err := <-errs; err != nil {
		t.Fatalf("RetryBotTurn() error = %v", err)
	}
	if resolved.Phase != game.PhaseFinished ||
		resolved.Outcome == nil ||
		resolved.Outcome.EliminatedActorID != playerActorID {
		t.Fatalf("resolved state = phase %q outcome %+v", resolved.Phase, resolved.Outcome)
	}
	for range 2 {
		select {
		case <-cancelled:
		case <-time.After(5 * time.Second):
			t.Fatal("pending bot vote was not cancelled")
		}
	}
}

func TestBotProviderFailureAndInvalidProposalCanBeRetriedWithoutSkippingTurn(t *testing.T) {
	tests := []struct {
		name      string
		first     ai.DescribeReply
		wantError error
	}{
		{
			name:      "provider error",
			first:     ai.DescribeReply{Err: errors.New("provider detail with private word")},
			wantError: ai.ErrProvider,
		},
		{
			name:      "invalid description",
			first:     ai.DescribeReply{Text: "   "},
			wantError: ErrInvalidBotProposal,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			state := actionTestGameState(t, []game.ActorID{
				"bot-1", "player", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
			})
			store := &sessionTestStore{state: state, hasGame: true}
			service := actionTestGameSession(t, store)
			service.bot = &ai.Fake{DescribeReplies: []ai.DescribeReply{
				testCase.first,
				{Text: "valid clue"},
			}}

			_, err := service.RetryBotTurn(context.Background(), "session-a")
			if !errors.Is(err, testCase.wantError) {
				t.Fatalf("RetryBotTurn() error = %v, want %v", err, testCase.wantError)
			}
			if store.saves != 0 || !reflect.DeepEqual(store.state, state) {
				t.Fatalf("failed bot action changed state: saves=%d", store.saves)
			}

			next, err := service.RetryBotTurn(context.Background(), "session-a")
			if err != nil {
				t.Fatalf("RetryBotTurn() retry error = %v", err)
			}
			if len(next.Descriptions) != 1 ||
				next.Descriptions[0].ActorID != "bot-1" ||
				next.Descriptions[0].Text != "valid clue" {
				t.Fatalf("retry skipped or changed pending bot turn: %+v", next.Descriptions)
			}
			if store.saves != 1 || next.Phase != game.PhaseDescribing {
				t.Fatalf("retry state = phase %q, saves %d; want pending player description and one save",
					next.Phase, store.saves)
			}
		})
	}
}

func TestBotVoteFailureAndInvalidTargetCanBeRetriedWithoutSkippingTurn(t *testing.T) {
	tests := []struct {
		name      string
		first     ai.VoteReply
		wantError error
	}{
		{
			name:      "provider error",
			first:     ai.VoteReply{Err: errors.New("provider detail with private word")},
			wantError: ai.ErrProvider,
		},
		{
			name:      "invalid target",
			first:     ai.VoteReply{TargetID: "missing-actor"},
			wantError: ErrInvalidBotProposal,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			state := actionTestGameState(t, []game.ActorID{
				"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
			})
			state.Phase = game.PhaseVoting
			for _, actorID := range state.AliveActorIDs {
				if actorID != "player" && actorID != "bot-1" {
					targetID := game.ActorID("bot-2")
					if actorID == "bot-2" {
						targetID = "bot-3"
					}
					state.CurrentVotes = append(state.CurrentVotes, game.Vote{
						VoterID: actorID, TargetID: targetID,
					})
				}
			}
			store := &sessionTestStore{state: state, hasGame: true}
			service := actionTestGameSession(t, store)
			service.bot = &ai.Fake{VoteReplies: []ai.VoteReply{
				testCase.first,
				{TargetID: "player"},
			}}

			_, err := service.RetryBotTurn(context.Background(), "session-a")
			if !errors.Is(err, testCase.wantError) {
				t.Fatalf("RetryBotTurn() error = %v, want %v", err, testCase.wantError)
			}
			if store.saves != 0 || !reflect.DeepEqual(store.state, state) {
				t.Fatalf("failed bot vote changed state: saves=%d", store.saves)
			}

			next, err := service.RetryBotTurn(context.Background(), "session-a")
			if err != nil {
				t.Fatalf("RetryBotTurn() retry error = %v", err)
			}
			if len(next.CurrentVotes) != 7 ||
				next.CurrentVotes[6].VoterID != "bot-1" ||
				next.CurrentVotes[6].TargetID != "player" {
				t.Fatalf("retry skipped or changed pending bot vote: %+v", next.CurrentVotes)
			}
			if store.saves != 1 || next.Phase != game.PhaseVoting {
				t.Fatalf("retry state = phase %q, saves %d; want pending player vote and one save",
					next.Phase, store.saves)
			}
		})
	}
}

func TestSuccessfulBotVotesAreSavedWhenAnotherBotFails(t *testing.T) {
	state := actionTestGameState(t, []game.ActorID{
		"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	})
	state.Phase = game.PhaseVoting
	state.EligibleVoterIDs = slices.Clone(state.AliveActorIDs)
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)
	var mu sync.Mutex
	calls := make(map[game.ActorID]int)
	fake := &ai.Fake{}
	fake.VoteFunc = func(input ai.VoteInput) (game.ActorID, error) {
		mu.Lock()
		calls[input.BotID]++
		call := calls[input.BotID]
		mu.Unlock()
		if input.BotID == "bot-1" && call == 1 {
			return "", errors.New("temporary provider failure")
		}
		if input.BotID == "bot-1" {
			return "bot-2", nil
		}
		return "bot-1", nil
	}
	service.bot = fake

	_, err := service.RetryBotTurn(context.Background(), "session-a")
	if !errors.Is(err, ai.ErrProvider) {
		t.Fatalf("RetryBotTurn() error = %v, want provider error", err)
	}
	if len(store.state.CurrentVotes) != game.ActorCount-2 ||
		store.saves != game.ActorCount-2 {
		t.Fatalf("successful votes were not saved: votes=%d saves=%d",
			len(store.state.CurrentVotes), store.saves)
	}

	next, err := service.RetryBotTurn(context.Background(), "session-a")
	if err != nil {
		t.Fatalf("RetryBotTurn() after partial success error = %v", err)
	}
	if len(next.CurrentVotes) != game.ActorCount-1 {
		t.Fatalf("votes after retry = %d, want %d", len(next.CurrentVotes), game.ActorCount-1)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, botID := range []game.ActorID{
		"bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	} {
		want := 1
		if botID == "bot-1" {
			want = 2
		}
		if calls[botID] != want {
			t.Errorf("bot %q calls = %d, want %d", botID, calls[botID], want)
		}
	}
}

func TestTieBreakBotVoteCandidatesIncludeOnlyTiedActors(t *testing.T) {
	state := actionTestGameState(t, []game.ActorID{
		"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	})
	state.Phase = game.PhaseVoting
	state.TiedActorIDs = []game.ActorID{"bot-1", "bot-2"}
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)

	input, err := service.voteInput(state, "bot-3")
	if err != nil {
		t.Fatalf("voteInput() error = %v", err)
	}
	if !reflect.DeepEqual(input.CandidateIDs, []game.ActorID{"bot-1", "bot-2"}) {
		t.Fatalf("bot vote candidates = %v, want only tied actors", input.CandidateIDs)
	}
}

func TestSubmitDescriptionAndVoteRejectRepeatedOrInvalidActionsWithoutSaving(t *testing.T) {
	state := actionTestGameState(t, []game.ActorID{
		"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	})
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)
	service.random = &sessionTestRandom{values: []int{0, 0, 0, 0, 0, 0, 0}}

	accepted, err := service.SubmitDescription(context.Background(), "session-a", "  my clue  ")
	if err != nil {
		t.Fatalf("SubmitDescription() error = %v", err)
	}
	if got := accepted.Descriptions[0].Text; got != "my clue" {
		t.Fatalf("saved description = %q, want trimmed value", got)
	}
	if accepted.Phase != game.PhaseDiscussing || len(accepted.Statements) != 7 {
		t.Fatalf("automated bot turns left state at phase %q with %d statements, want the player's statement turn",
			accepted.Phase, len(accepted.Statements))
	}
	_, err = service.SubmitDescription(context.Background(), "session-a", "another clue")
	requireActionError(t, err, game.ErrInvalidPhase)
	if store.saves != 15 || !reflect.DeepEqual(store.state, accepted) {
		t.Fatalf("repeated description changed state: saves=%d", store.saves)
	}

	_, err = service.SubmitStatement(context.Background(), "session-a", "player", "me")
	requireActionError(t, err, game.ErrInvalidTarget)
	if store.saves != 15 || !reflect.DeepEqual(store.state, accepted) {
		t.Fatalf("invalid statement changed state: saves=%d", store.saves)
	}
	accepted, err = service.SubmitStatement(context.Background(), "session-a", "bot-1", "  lý do  ")
	if err != nil {
		t.Fatalf("SubmitStatement() error = %v", err)
	}
	if got := accepted.Statements[7].Text; got != "lý do" {
		t.Fatalf("saved statement = %q, want normalized and trimmed value", got)
	}
	if accepted.Phase != game.PhaseVoting || len(accepted.CurrentVotes) != 7 {
		t.Fatalf("automated bot turns left state at phase %q with %d votes, want voting with 7 bot votes",
			accepted.Phase, len(accepted.CurrentVotes))
	}

	beforeVote := store.state
	_, err = service.SubmitVote(context.Background(), "session-a", "player")
	requireActionError(t, err, game.ErrSelfVote)
	if store.saves != 23 || !reflect.DeepEqual(store.state, beforeVote) {
		t.Fatalf("self-vote changed state: saves=%d", store.saves)
	}

	voted, err := service.SubmitVote(context.Background(), "session-a", "bot-1")
	if err != nil {
		t.Fatalf("SubmitVote() error = %v", err)
	}
	if voted.Phase != game.PhaseDescribing || voted.Round != 2 || voted.Outcome != nil {
		t.Fatalf("completed bot vote did not advance to the next round: %+v", voted)
	}
	roundTwoBotDescriptions := 0
	for _, description := range voted.Descriptions {
		if description.Round == voted.Round {
			if description.ActorID == "player" {
				t.Errorf("player already described in new round: %+v", description)
			} else {
				roundTwoBotDescriptions++
			}
		}
	}
	if want := len(voted.AliveActorIDs) - 1; roundTwoBotDescriptions != want {
		t.Errorf("new-round bot descriptions = %d, want %d living bots",
			roundTwoBotDescriptions, want)
	}
	if got := voted.DescriptionOrder[len(voted.DescriptionOrder)-1]; got != "player" {
		t.Errorf("new round's last actor = %q, want player", got)
	}
	_, err = service.SubmitVote(context.Background(), "session-a", "bot-2")
	requireActionError(t, err, game.ErrInvalidPhase)
	if store.saves != 31 || !reflect.DeepEqual(store.state, voted) {
		t.Fatalf("repeated vote changed state: saves=%d", store.saves)
	}
}

func TestSubmitFinalVoteAppliesServerTieBreakTransition(t *testing.T) {
	tests := []struct {
		name                     string
		tieBreakAttempt          game.TieBreakAttempt
		wantStateTieBreakAttempt game.TieBreakAttempt
	}{
		{
			name:                     "starts another tie-break description",
			tieBreakAttempt:          0,
			wantStateTieBreakAttempt: 1,
		},
		{
			name:                     "randomly eliminates after final tie",
			tieBreakAttempt:          game.MaxTieBreakAttempt,
			wantStateTieBreakAttempt: 0,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			state := actionTestGameState(t, []game.ActorID{
				"player", "bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
			})
			state.Phase = game.PhaseVoting
			state.TieBreakAttempt = testCase.tieBreakAttempt
			state.CurrentVotes = []game.Vote{
				{VoterID: "bot-1", TargetID: "bot-2"},
				{VoterID: "bot-2", TargetID: "bot-1"},
				{VoterID: "bot-3", TargetID: "bot-1"},
				{VoterID: "bot-4", TargetID: "bot-1"},
				{VoterID: "bot-5", TargetID: "bot-2"},
				{VoterID: "bot-6", TargetID: "bot-2"},
				{VoterID: "bot-7", TargetID: "bot-3"},
			}
			store := &sessionTestStore{state: state, hasGame: true}
			service := actionTestGameSession(t, store)
			service.random = &sessionTestRandom{values: []int{1, 0, 0, 0, 0, 0, 0}}

			next, err := service.SubmitVote(context.Background(), "session-a", "bot-3")
			if err != nil {
				t.Fatalf("SubmitVote() error = %v", err)
			}
			if next.TieBreakAttempt != testCase.wantStateTieBreakAttempt {
				t.Fatalf("tie-break attempt = %d, want %d", next.TieBreakAttempt, testCase.wantStateTieBreakAttempt)
			}
			if len(next.ResolvedVoteRounds) != 1 {
				t.Fatalf("resolved vote rounds = %d, want 1", len(next.ResolvedVoteRounds))
			}
			if testCase.tieBreakAttempt == 0 {
				if next.Phase != game.PhaseTieBreakPending ||
					len(next.CurrentVotes) != 0 ||
					len(next.TiedActorIDs) != 2 ||
					len(next.Descriptions) != 0 {
					t.Fatalf("tie-break state = %+v, want pending confirmation before bot descriptions", next)
				}
				if !containsActionActor(next.DescriptionOrder, "bot-1") ||
					!containsActionActor(next.DescriptionOrder, "bot-2") {
					t.Fatalf("tie-break description order = %v, want tied actors", next.DescriptionOrder)
				}
			} else {
				if next.Phase != game.PhaseDescribing || next.Round != 2 || len(next.Descriptions) != 6 {
					t.Fatalf("state after final tie = %q in round %d with %d descriptions, want next round at player turn",
						next.Phase, next.Round, len(next.Descriptions))
				}
				if len(next.EliminatedActorIDs) != 1 || next.EliminatedActorIDs[0] != "bot-2" {
					t.Fatalf("final tie elimination = %v, want server-selected bot-2", next.EliminatedActorIDs)
				}
			}
			if store.saves == 0 || !reflect.DeepEqual(store.state, next) {
				t.Fatalf("resolved vote progression was not saved: saves=%d", store.saves)
			}
		})
	}
}

func TestContinueTieBreakResumesBotDescriptionsAfterConfirmation(t *testing.T) {
	state := actionTestGameState(t, []game.ActorID{
		"bot-1", "player", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7",
	})
	state.Phase = game.PhaseTieBreakPending
	state.TieBreakAttempt = 1
	state.TiedActorIDs = []game.ActorID{"bot-1", "player"}
	state.DescriptionOrder = []game.ActorID{"bot-1", "player"}
	state.EligibleVoterIDs = []game.ActorID{"bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7"}
	store := &sessionTestStore{state: state, hasGame: true}
	service := actionTestGameSession(t, store)

	next, err := service.ContinueTieBreak(context.Background(), "session-a")
	if err != nil {
		t.Fatalf("ContinueTieBreak() error = %v", err)
	}
	if next.Phase != game.PhaseDescribing ||
		!reflect.DeepEqual(next.Descriptions, []game.Description{{
			Round: 1, TieBreakAttempt: 1, ActorID: "bot-1", Text: "a public clue",
		}}) {
		t.Fatalf("continued tie-break state = %+v, want bot description and player's turn", next)
	}
	if store.state.Phase != game.PhaseDescribing || store.saves != 2 {
		t.Fatalf("stored phase/saves = %q/%d, want describing after resume", store.state.Phase, store.saves)
	}
}

func actionTestGameSession(t *testing.T, store GameStore) *GameSession {
	t.Helper()
	service, err := NewGameSession(
		store,
		sessionTestWordPairs{pairs: []game.WordPair{{
			ID: "pair-1", Topic: "Động vật", PartOfSpeech: game.WordPartOfSpeechNoun,
			WordA: "mèo", WordB: "hổ",
		}}},
		&sessionTestRandom{},
		actionTestBot(),
	)
	if err != nil {
		t.Fatalf("NewGameSession() error = %v", err)
	}
	return service
}

func testDiscuss(input ai.DiscussInput) (ai.StatementProposal, error) {
	proposal := ai.StatementProposal{SuspectID: input.SuspectIDs[0], Reason: "gợi ý chưa rõ"}
	for _, description := range input.Descriptions {
		if description.ActorID == proposal.SuspectID {
			proposal.Quote = strings.Fields(description.Text)[0]
			break
		}
	}
	return proposal, nil
}

func actionTestBot() *ai.Fake {
	descriptions := make([]ai.DescribeReply, 128)
	for index := range descriptions {
		descriptions[index] = ai.DescribeReply{Text: "a public clue"}
	}
	return &ai.Fake{
		DescribeReplies: descriptions,
		DiscussFunc:     testDiscuss,
		VoteFunc: func(input ai.VoteInput) (game.ActorID, error) {
			if input.BotID == "bot-1" {
				return "player", nil
			}
			return "bot-1", nil
		},
	}
}

func actionTestGameState(t *testing.T, order []game.ActorID) game.GameState {
	t.Helper()
	actors := make([]game.Actor, game.ActorCount)
	for index := range actors {
		actorID := game.ActorID(fmt.Sprintf("bot-%d", index))
		if index == 0 {
			actorID = "player"
		}
		actors[index] = game.Actor{ID: actorID, Name: string(actorID)}
	}
	state, err := game.CreateGameState(game.CreateGameInput{
		Actors: actors, SpyActorIDs: []game.ActorID{"bot-1", "bot-2", "bot-3", "bot-4"}, CivilianWord: "mèo",
		SpyWord: "hổ", DescriptionOrder: order,
	})
	if err != nil {
		t.Fatalf("CreateGameState() error = %v", err)
	}
	return state
}

func containsActionActor(actorIDs []game.ActorID, target game.ActorID) bool {
	for _, actorID := range actorIDs {
		if actorID == target {
			return true
		}
	}
	return false
}

func containsDescription(descriptions []game.Description, actorID game.ActorID, text string) bool {
	for _, description := range descriptions {
		if description.ActorID == actorID && description.Text == text {
			return true
		}
	}
	return false
}

func requireActionError(t *testing.T, err error, code game.GameErrorCode) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected game error %q, got nil", code)
	}
	var gameError *game.GameError
	if !errors.As(err, &gameError) || gameError.Code != code {
		t.Fatalf("action error = %v, want game error %q", err, code)
	}
}
