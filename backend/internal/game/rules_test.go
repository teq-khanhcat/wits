package game

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

var testActorIDs = []ActorID{
	"actor-1",
	"actor-2",
	"actor-3",
	"actor-4",
	"actor-5",
	"actor-6",
	"actor-7",
	"actor-8",
}

var testActors = func() []Actor {
	actors := make([]Actor, len(testActorIDs))
	for index, actorID := range testActorIDs {
		actors[index] = Actor{ID: actorID, Name: string(actorID)}
	}
	return actors
}()

var testSpyActorIDs = []ActorID{"actor-5", "actor-6", "actor-7", "actor-8"}

func testGame(t *testing.T, spyActorID ActorID) GameState {
	t.Helper()
	order := reverseActorIDs(testActorIDs)
	spyActorIDs := []ActorID{spyActorID}
	for index := len(testActorIDs) - 1; index >= 0 && len(spyActorIDs) < SpyCount; index-- {
		actorID := testActorIDs[index]
		if actorID != spyActorID {
			spyActorIDs = append(spyActorIDs, actorID)
		}
	}
	state, err := CreateGameState(CreateGameInput{
		Actors:           testActors,
		SpyActorIDs:      spyActorIDs,
		CivilianWord:     "mèo",
		SpyWord:          "hổ",
		DescriptionOrder: order,
	})
	if err != nil {
		t.Fatalf("CreateGameState() error = %v", err)
	}
	return state
}

func testPlayerGame(t *testing.T, playerRole ActorRole) GameState {
	t.Helper()
	actors := make([]Actor, ActorCount)
	actorIDs := make([]ActorID, ActorCount)
	botIDs := []ActorID{"bot-1", "bot-2", "bot-3", "bot-4", "bot-5", "bot-6", "bot-7"}
	actors[0] = Actor{ID: MainPlayerActorID, Name: "Player"}
	actorIDs[0] = MainPlayerActorID
	for index := 1; index < ActorCount; index++ {
		actorID := botIDs[index-1]
		actors[index] = Actor{ID: actorID, Name: string(actorID)}
		actorIDs[index] = actorID
	}

	spyActorIDs := []ActorID{"bot-4", "bot-5", "bot-6", "bot-7"}
	if playerRole == RoleSpy {
		spyActorIDs[0] = MainPlayerActorID
	}
	state, err := CreateGameState(CreateGameInput{
		Actors:           actors,
		SpyActorIDs:      spyActorIDs,
		CivilianWord:     "mèo",
		SpyWord:          "hổ",
		DescriptionOrder: reverseActorIDs(actorIDs),
	})
	if err != nil {
		t.Fatalf("CreateGameState() error = %v", err)
	}
	if state.Secrets[MainPlayerActorID].Role != playerRole {
		t.Fatalf("player role = %q, want %q", state.Secrets[MainPlayerActorID].Role, playerRole)
	}
	return state
}

func reverseActorIDs(values []ActorID) []ActorID {
	reversed := make([]ActorID, len(values))
	for index, actorID := range values {
		reversed[len(values)-1-index] = actorID
	}
	return reversed
}

func describeAll(t *testing.T, state GameState) GameState {
	t.Helper()
	next := state
	for _, actorID := range next.DescriptionOrder {
		alreadyDescribed := false
		for _, description := range next.Descriptions {
			if description.Round == next.Round &&
				description.TieBreakAttempt == next.TieBreakAttempt &&
				description.ActorID == actorID {
				alreadyDescribed = true
				break
			}
		}
		if alreadyDescribed {
			continue
		}
		var err error
		next, err = SubmitDescription(next, actorID, "description-"+string(actorID))
		if err != nil {
			t.Fatalf("SubmitDescription(%q) error = %v", actorID, err)
		}
	}
	return discussAll(t, next)
}

func discussAll(t *testing.T, state GameState) GameState {
	t.Helper()
	next := state
	for next.Phase == PhaseDiscussing {
		actorID, _ := NextStatementActor(next)
		suspectID := next.AliveActorIDs[0]
		if suspectID == actorID {
			suspectID = next.AliveActorIDs[1]
		}
		var err error
		next, err = SubmitStatement(next, actorID, suspectID, "statement")
		if err != nil {
			t.Fatalf("SubmitStatement(%q) error = %v", actorID, err)
		}
	}
	return next
}

func TestDiscussionOrderLimitsAndSkip(t *testing.T) {
	state := testPlayerGame(t, RoleCivilian)
	_, err := SubmitStatement(state, state.DescriptionOrder[0], MainPlayerActorID, "early")
	requireGameError(t, err, ErrInvalidPhase)

	for _, actorID := range state.DescriptionOrder {
		state, err = SubmitDescription(state, actorID, "clue")
		if err != nil {
			t.Fatalf("SubmitDescription() error = %v", err)
		}
	}
	if state.Phase != PhaseDiscussing {
		t.Fatalf("phase after descriptions = %q, want %q", state.Phase, PhaseDiscussing)
	}
	_, err = SubmitVote(state, "bot-1", "bot-2")
	requireGameError(t, err, ErrInvalidPhase)

	first := state.DescriptionOrder[0]
	_, err = SubmitStatement(state, MainPlayerActorID, first, "too early")
	requireGameError(t, err, ErrNotYourTurn)
	_, err = SkipStatement(state, MainPlayerActorID)
	requireGameError(t, err, ErrNotYourTurn)
	_, err = SubmitStatement(state, first, first, "self")
	requireGameError(t, err, ErrInvalidTarget)
	_, err = SubmitStatement(state, first, "missing", "unknown")
	requireGameError(t, err, ErrInvalidTarget)
	for _, text := range []string{"  ", strings.Repeat("ề", MaxStatementRunes+1), "a\nb", "a\u2028b"} {
		_, err = SubmitStatement(state, first, MainPlayerActorID, text)
		requireGameError(t, err, ErrInvalidStatement)
	}

	spoken, err := SubmitStatement(state, first, MainPlayerActorID, strings.Repeat("ề", MaxStatementRunes))
	if err != nil {
		t.Fatalf("SubmitStatement() at the limit error = %v", err)
	}
	if len(state.Statements) != 0 || len(spoken.Statements) != 1 {
		t.Fatalf("statement counts before/after = %d/%d", len(state.Statements), len(spoken.Statements))
	}
	_, err = SubmitStatement(spoken, first, MainPlayerActorID, "again")
	requireGameError(t, err, ErrDuplicateAction)
	_, err = SkipStatement(spoken, spoken.DescriptionOrder[1])
	requireGameError(t, err, ErrInvalidStatement)

	for _, actorID := range spoken.DescriptionOrder[1 : ActorCount-1] {
		spoken, err = SubmitStatement(spoken, actorID, MainPlayerActorID, "statement")
		if err != nil {
			t.Fatalf("SubmitStatement() error = %v", err)
		}
	}
	skipped, err := SkipStatement(spoken, MainPlayerActorID)
	if err != nil {
		t.Fatalf("SkipStatement() error = %v", err)
	}
	if skipped.Phase != PhaseVoting || len(skipped.Statements) != ActorCount-1 {
		t.Fatalf("after skip phase/statements = %q/%d", skipped.Phase, len(skipped.Statements))
	}
}

func castVotes(t *testing.T, state GameState, targets map[ActorID]ActorID) GameState {
	t.Helper()
	next := state
	for _, voterID := range state.EligibleVoterIDs {
		targetID, ok := targets[voterID]
		if !ok {
			t.Fatalf("missing vote target for %q", voterID)
		}
		var err error
		next, err = SubmitVote(next, voterID, targetID)
		if err != nil {
			t.Fatalf("SubmitVote(%q, %q) error = %v", voterID, targetID, err)
		}
	}
	return next
}

func castSomeVotes(t *testing.T, state GameState, targets map[ActorID]ActorID) GameState {
	t.Helper()
	next := state
	for _, voterID := range state.EligibleVoterIDs {
		targetID, ok := targets[voterID]
		if !ok {
			continue
		}
		var err error
		next, err = SubmitVote(next, voterID, targetID)
		if err != nil {
			t.Fatalf("SubmitVote(%q, %q) error = %v", voterID, targetID, err)
		}
	}
	return next
}

func splitVotes(state GameState, firstTarget, secondTarget ActorID) map[ActorID]ActorID {
	targets := make(map[ActorID]ActorID, len(state.EligibleVoterIDs))
	half := len(state.EligibleVoterIDs) / 2
	for index, voterID := range state.EligibleVoterIDs {
		if index < half {
			targets[voterID] = firstTarget
		} else {
			targets[voterID] = secondTarget
		}
	}
	return targets
}

func requireGameError(t *testing.T, err error, code GameErrorCode) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q, got nil", code)
	}
	var gameError *GameError
	if !errors.As(err, &gameError) {
		t.Fatalf("expected *GameError, got %T: %v", err, err)
	}
	if gameError.Code != code {
		t.Fatalf("error code = %q, want %q", gameError.Code, code)
	}
}

func TestCreateGameStateUsesSuppliedTurnOrderAndSecrets(t *testing.T) {
	order := reverseActorIDs(testActorIDs)
	state, err := CreateGameState(CreateGameInput{
		Actors:           testActors,
		SpyActorIDs:      testSpyActorIDs,
		CivilianWord:     "mèo",
		SpyWord:          "hổ",
		DescriptionOrder: order,
	})
	if err != nil {
		t.Fatalf("CreateGameState() error = %v", err)
	}

	if state.Phase != PhaseDescribing || state.Round != 1 {
		t.Fatalf("initial state phase/round = %q/%d", state.Phase, state.Round)
	}
	if !reflect.DeepEqual(state.DescriptionOrder, order) {
		t.Fatalf("description order = %v, want %v", state.DescriptionOrder, order)
	}
	for _, actorID := range testSpyActorIDs {
		if state.Secrets[actorID] != (ActorSecret{Role: RoleSpy, Word: "hổ"}) {
			t.Errorf("spy secret for %q = %+v", actorID, state.Secrets[actorID])
		}
	}
	if state.Secrets["actor-1"] != (ActorSecret{Role: RoleCivilian, Word: "mèo"}) {
		t.Fatalf("civilian secret = %+v", state.Secrets["actor-1"])
	}
}

func TestCreateGameStateRejectsInvalidSetup(t *testing.T) {
	tests := []struct {
		name  string
		input CreateGameInput
		code  GameErrorCode
	}{
		{
			name: "wrong actor count",
			input: CreateGameInput{
				Actors:           testActors[:7],
				SpyActorIDs:      testActorIDs[3:7],
				CivilianWord:     "mèo",
				SpyWord:          "hổ",
				DescriptionOrder: testActorIDs[:7],
			},
			code: ErrInvalidSetup,
		},
		{
			name: "duplicate actor ID",
			input: CreateGameInput{
				Actors: func() []Actor {
					actors := append([]Actor(nil), testActors...)
					actors[7].ID = actors[6].ID
					return actors
				}(),
				SpyActorIDs:      testSpyActorIDs,
				CivilianWord:     "mèo",
				SpyWord:          "hổ",
				DescriptionOrder: testActorIDs,
			},
			code: ErrInvalidSetup,
		},
		{
			name: "missing spy",
			input: CreateGameInput{
				Actors:           testActors,
				SpyActorIDs:      []ActorID{"actor-5", "actor-6", "actor-7", "missing"},
				CivilianWord:     "mèo",
				SpyWord:          "hổ",
				DescriptionOrder: testActorIDs,
			},
			code: ErrInvalidSetup,
		},
		{
			name: "wrong spy count",
			input: CreateGameInput{
				Actors:           testActors,
				SpyActorIDs:      testSpyActorIDs[:SpyCount-1],
				CivilianWord:     "mèo",
				SpyWord:          "hổ",
				DescriptionOrder: testActorIDs,
			},
			code: ErrInvalidSetup,
		},
		{
			name: "duplicate spy ID",
			input: CreateGameInput{
				Actors:           testActors,
				SpyActorIDs:      []ActorID{"actor-5", "actor-6", "actor-7", "actor-7"},
				CivilianWord:     "mèo",
				SpyWord:          "hổ",
				DescriptionOrder: testActorIDs,
			},
			code: ErrInvalidSetup,
		},
		{
			name: "same words",
			input: CreateGameInput{
				Actors:           testActors,
				SpyActorIDs:      testSpyActorIDs,
				CivilianWord:     "mèo",
				SpyWord:          "mèo",
				DescriptionOrder: testActorIDs,
			},
			code: ErrInvalidSetup,
		},
		{
			name: "invalid turn order",
			input: CreateGameInput{
				Actors:           testActors,
				SpyActorIDs:      testSpyActorIDs,
				CivilianWord:     "mèo",
				SpyWord:          "hổ",
				DescriptionOrder: testActorIDs[:7],
			},
			code: ErrInvalidTurnOrder,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := CreateGameState(test.input)
			requireGameError(t, err, test.code)
		})
	}
}

func TestSubmitDescriptionEnforcesPhaseOrderAndContent(t *testing.T) {
	state := testGame(t, "actor-8")

	_, err := SubmitDescription(describeAll(t, state), state.DescriptionOrder[0], "description")
	requireGameError(t, err, ErrInvalidPhase)

	_, err = SubmitDescription(state, "actor-1", "out of order")
	requireGameError(t, err, ErrNotYourTurn)

	firstActor := state.DescriptionOrder[0]
	describing, err := SubmitDescription(state, firstActor, "  clue  ")
	if err != nil {
		t.Fatalf("SubmitDescription() error = %v", err)
	}
	if describing.Descriptions[0].Text != "clue" {
		t.Fatalf("description text = %q, want trimmed text", describing.Descriptions[0].Text)
	}

	_, err = SubmitDescription(describing, firstActor, "duplicate")
	requireGameError(t, err, ErrDuplicateAction)
	_, err = SubmitDescription(describing, describing.DescriptionOrder[1], "   ")
	requireGameError(t, err, ErrInvalidDescription)

	voting := describeAll(t, describing)
	if voting.Phase != PhaseVoting {
		t.Fatalf("phase after all descriptions = %q, want %q", voting.Phase, PhaseVoting)
	}
}

func TestSubmitVoteRejectsInvalidActions(t *testing.T) {
	state := testGame(t, "actor-8")
	_, err := SubmitVote(state, "actor-1", "actor-2")
	requireGameError(t, err, ErrInvalidPhase)

	voting := describeAll(t, state)
	_, err = SubmitVote(voting, "actor-1", "actor-1")
	requireGameError(t, err, ErrSelfVote)
	_, err = SubmitVote(voting, "actor-1", "missing")
	requireGameError(t, err, ErrInvalidTarget)
	_, err = SubmitVote(voting, "missing", "actor-1")
	requireGameError(t, err, ErrIneligibleVoter)

	voted, err := SubmitVote(voting, "actor-1", "actor-2")
	if err != nil {
		t.Fatalf("SubmitVote() error = %v", err)
	}
	_, err = SubmitVote(voted, "actor-1", "actor-3")
	requireGameError(t, err, ErrDuplicateAction)

	_, err = ResolveVote(voted, ResolveVoteInput{})
	requireGameError(t, err, ErrVotesIncomplete)
}

func TestResolveVoteEliminatesUniqueHighestVoteWhileSpiesRemain(t *testing.T) {
	state := describeAll(t, testGame(t, "actor-8"))
	state = castVotes(t, state, map[ActorID]ActorID{
		"actor-1": "actor-8",
		"actor-2": "actor-8",
		"actor-3": "actor-8",
		"actor-4": "actor-8",
		"actor-5": "actor-7",
		"actor-6": "actor-7",
		"actor-7": "actor-1",
		"actor-8": "actor-1",
	})

	resolved, err := ResolveVote(state, ResolveVoteInput{})
	if err != nil {
		t.Fatalf("ResolveVote() error = %v", err)
	}
	if !reflect.DeepEqual(resolved.EliminatedActorIDs, []ActorID{"actor-8"}) {
		t.Fatalf("eliminated actors = %v", resolved.EliminatedActorIDs)
	}
	if len(resolved.AliveActorIDs) != 7 || resolved.Phase != PhaseRoundComplete {
		t.Fatalf("resolved alive count/phase = %d/%q", len(resolved.AliveActorIDs), resolved.Phase)
	}
	if resolved.Outcome != nil {
		t.Fatalf("outcome = %+v, want no outcome while spies remain", resolved.Outcome)
	}
}

func TestResolveVoteStartsTieBreakAndLimitsVotingToOtherLivingActors(t *testing.T) {
	state := describeAll(t, testGame(t, "actor-8"))
	state = castVotes(t, state, map[ActorID]ActorID{
		"actor-1": "actor-7",
		"actor-2": "actor-7",
		"actor-3": "actor-7",
		"actor-4": "actor-8",
		"actor-5": "actor-8",
		"actor-6": "actor-8",
		"actor-7": "actor-1",
		"actor-8": "actor-2",
	})

	_, err := ResolveVote(state, ResolveVoteInput{})
	requireGameError(t, err, ErrMissingTurnOrder)
	_, err = ResolveVote(state, ResolveVoteInput{
		TieBreakOrder: []ActorID{"actor-7", "actor-7"},
	})
	requireGameError(t, err, ErrInvalidTurnOrder)

	tied, err := ResolveVote(state, ResolveVoteInput{
		TieBreakOrder: []ActorID{"actor-8", "actor-7"},
	})
	if err != nil {
		t.Fatalf("ResolveVote() error = %v", err)
	}
	if tied.Phase != PhaseTieBreakPending ||
		tied.TieBreakAttempt != 1 ||
		!reflect.DeepEqual(tied.DescriptionOrder, []ActorID{"actor-8", "actor-7"}) {
		t.Fatalf("tie state phase/attempt/order = %q/%d/%v", tied.Phase, tied.TieBreakAttempt, tied.DescriptionOrder)
	}
	if !reflect.DeepEqual(tied.EligibleVoterIDs, []ActorID{
		"actor-1", "actor-2", "actor-3", "actor-4", "actor-5", "actor-6",
	}) {
		t.Fatalf("eligible tie-break voters = %v", tied.EligibleVoterIDs)
	}

	_, err = SubmitDescription(tied, "actor-8", "too early")
	requireGameError(t, err, ErrInvalidPhase)

	describing, err := BeginTieBreak(tied)
	if err != nil {
		t.Fatalf("BeginTieBreak() error = %v", err)
	}
	_, err = SubmitDescription(describing, "actor-1", "not a tied actor")
	requireGameError(t, err, ErrNotYourTurn)

	spokenBefore := len(describing.Statements)
	described := describing
	for _, actorID := range described.DescriptionOrder {
		described, err = SubmitDescription(described, actorID, "tie clue")
		if err != nil {
			t.Fatalf("tie-break SubmitDescription() error = %v", err)
		}
	}
	if described.Phase != PhaseVoting || len(described.Statements) != spokenBefore {
		t.Fatalf("tie-break phase/statements = %q/%d, want voting without discussion", described.Phase, len(described.Statements))
	}

	tieVoting := describing
	tieVoting.Phase = PhaseVoting
	_, err = SubmitVote(tieVoting, "actor-1", "actor-3")
	requireGameError(t, err, ErrInvalidTarget)
	if _, err := SubmitVote(tieVoting, "actor-1", "actor-7"); err != nil {
		t.Fatalf("SubmitVote() for a tied target error = %v", err)
	}
}

func TestResolveVoteUsesTwoTieBreaksThenRequiredRandomFallback(t *testing.T) {
	state := describeAll(t, testGame(t, "actor-8"))
	state = castVotes(t, state, map[ActorID]ActorID{
		"actor-1": "actor-7",
		"actor-2": "actor-7",
		"actor-3": "actor-7",
		"actor-4": "actor-8",
		"actor-5": "actor-8",
		"actor-6": "actor-8",
		"actor-7": "actor-1",
		"actor-8": "actor-2",
	})
	state, err := ResolveVote(state, ResolveVoteInput{
		TieBreakOrder: []ActorID{"actor-7", "actor-8"},
	})
	if err != nil {
		t.Fatalf("first ResolveVote() error = %v", err)
	}
	state, err = BeginTieBreak(state)
	if err != nil {
		t.Fatalf("first BeginTieBreak() error = %v", err)
	}

	state = describeAll(t, state)
	state = castVotes(t, state, splitVotes(state, "actor-7", "actor-8"))
	state, err = ResolveVote(state, ResolveVoteInput{
		TieBreakOrder: []ActorID{"actor-8", "actor-7"},
	})
	if err != nil {
		t.Fatalf("second ResolveVote() error = %v", err)
	}
	state, err = BeginTieBreak(state)
	if err != nil {
		t.Fatalf("second BeginTieBreak() error = %v", err)
	}
	if state.TieBreakAttempt != 2 {
		t.Fatalf("tie-break attempt = %d, want 2", state.TieBreakAttempt)
	}

	state = describeAll(t, state)
	state = castVotes(t, state, splitVotes(state, "actor-7", "actor-8"))
	before := cloneGameState(state)

	_, err = ResolveVote(state, ResolveVoteInput{})
	requireGameError(t, err, ErrMissingRandomChoice)
	_, err = ResolveVote(state, ResolveVoteInput{RandomEliminationChoice: "actor-1"})
	requireGameError(t, err, ErrInvalidRandomChoice)
	if !reflect.DeepEqual(state, before) {
		t.Fatal("failed resolution mutated the input state")
	}

	resolved, err := ResolveVote(state, ResolveVoteInput{RandomEliminationChoice: "actor-7"})
	if err != nil {
		t.Fatalf("final ResolveVote() error = %v", err)
	}
	if !reflect.DeepEqual(resolved.EliminatedActorIDs, []ActorID{"actor-7"}) {
		t.Fatalf("eliminated actors = %v, want actor-7", resolved.EliminatedActorIDs)
	}
	if len(resolved.ResolvedVoteRounds) != 3 {
		t.Fatalf("resolved vote rounds = %d, want 3", len(resolved.ResolvedVoteRounds))
	}
}

func TestResolveVoteUsesRandomChoiceWhenEveryActorIsTied(t *testing.T) {
	state := describeAll(t, testGame(t, "actor-8"))
	targets := make(map[ActorID]ActorID, len(testActorIDs))
	for index, voterID := range testActorIDs {
		targets[voterID] = testActorIDs[(index+1)%len(testActorIDs)]
	}
	state = castVotes(t, state, targets)

	_, err := ResolveVote(state, ResolveVoteInput{})
	requireGameError(t, err, ErrMissingRandomChoice)
	resolved, err := ResolveVote(state, ResolveVoteInput{RandomEliminationChoice: "actor-4"})
	if err != nil {
		t.Fatalf("ResolveVote() error = %v", err)
	}
	if !reflect.DeepEqual(resolved.EliminatedActorIDs, []ActorID{"actor-4"}) {
		t.Fatalf("eliminated actors = %v, want actor-4", resolved.EliminatedActorIDs)
	}
}

func eliminateActors(t *testing.T, state GameState, eliminatedIDs ...ActorID) GameState {
	t.Helper()
	for index, eliminatedID := range eliminatedIDs {
		if state.Phase == PhaseRoundComplete {
			state = mustBeginNextRound(t, state)
		}
		state = describeAll(t, state)
		targets := make(map[ActorID]ActorID, len(state.EligibleVoterIDs))
		for _, voterID := range state.EligibleVoterIDs {
			targets[voterID] = eliminatedID
			if voterID == eliminatedID {
				for _, actorID := range state.AliveActorIDs {
					if actorID != eliminatedID {
						targets[voterID] = actorID
						break
					}
				}
			}
		}
		var err error
		state, err = ResolveVote(castVotes(t, state, targets), ResolveVoteInput{})
		if err != nil {
			t.Fatalf("ResolveVote() eliminating %q: %v", eliminatedID, err)
		}
		if state.Phase == PhaseFinished && index < len(eliminatedIDs)-1 {
			t.Fatalf("game finished after eliminating %q before planned eliminations", eliminatedID)
		}
	}
	return state
}

func TestResolveVoteAwardsSpyWinWhenTwoActorsRemain(t *testing.T) {
	state := eliminateActors(
		t,
		testGame(t, "actor-8"),
		"actor-1", "actor-2", "actor-3", "actor-5", "actor-6", "actor-7",
	)
	if state.Outcome == nil || state.Outcome.Winner != TeamSpy {
		t.Fatalf("outcome = %+v, want spy victory", state.Outcome)
	}
	if state.Phase != PhaseFinished || len(state.AliveActorIDs) != 2 {
		t.Fatalf("phase/alive count = %q/%d, want finished with two alive", state.Phase, len(state.AliveActorIDs))
	}
}

func TestResolveVoteAwardsSpyWinWhenNoCiviliansRemain(t *testing.T) {
	state := eliminateActors(t, testGame(t, "actor-8"), "actor-1", "actor-2", "actor-3", "actor-4")
	if state.Outcome == nil || state.Outcome.Winner != TeamSpy {
		t.Fatalf("outcome = %+v, want spy victory", state.Outcome)
	}
	if len(state.AliveActorIDs) != SpyCount {
		t.Fatalf("alive actors = %v, want the four spies", state.AliveActorIDs)
	}
}

func TestResolveVoteAwardsCivilianWinWhenNoSpiesRemain(t *testing.T) {
	state := eliminateActors(t, testGame(t, "actor-8"), testSpyActorIDs...)
	if state.Outcome == nil || state.Outcome.Winner != TeamCivilians {
		t.Fatalf("outcome = %+v, want civilian victory", state.Outcome)
	}
	if len(state.AliveActorIDs) != CivilianCount {
		t.Fatalf("alive actors = %v, want the four civilians", state.AliveActorIDs)
	}
}

func TestResolveVoteEndsGameWithoutWinnerWhenMainPlayerIsEliminated(t *testing.T) {
	for _, playerRole := range []ActorRole{RoleCivilian, RoleSpy} {
		t.Run(string(playerRole), func(t *testing.T) {
			state := describeAll(t, testPlayerGame(t, playerRole))
			targets := make(map[ActorID]ActorID, len(state.EligibleVoterIDs))
			for _, voterID := range state.EligibleVoterIDs {
				targets[voterID] = MainPlayerActorID
				if voterID == MainPlayerActorID {
					targets[voterID] = "bot-1"
				}
			}

			resolved, err := ResolveVote(castVotes(t, state, targets), ResolveVoteInput{})
			if err != nil {
				t.Fatalf("ResolveVote() error = %v", err)
			}
			if resolved.Phase != PhaseFinished || resolved.Outcome == nil {
				t.Fatalf("resolved phase/outcome = %q/%+v, want finished with an outcome",
					resolved.Phase, resolved.Outcome)
			}
			if resolved.Outcome.Winner != "" {
				t.Fatalf("winner = %q, want no winner", resolved.Outcome.Winner)
			}
			if resolved.Outcome.EliminatedActorID != MainPlayerActorID ||
				!containsActorID(resolved.EliminatedActorIDs, MainPlayerActorID) ||
				containsActorID(resolved.AliveActorIDs, MainPlayerActorID) {
				t.Fatalf("player elimination state = outcome %+v, eliminated %v, alive %v",
					resolved.Outcome, resolved.EliminatedActorIDs, resolved.AliveActorIDs)
			}
			if len(resolved.AliveActorIDs) != ActorCount-1 {
				t.Fatalf("alive actors = %d, want %d", len(resolved.AliveActorIDs), ActorCount-1)
			}
		})
	}
}

func TestMainPlayerEliminationCanResolveBeforeEveryVoteReturns(t *testing.T) {
	state := describeAll(t, testPlayerGame(t, RoleCivilian))
	votes := make(map[ActorID]ActorID)
	for _, voterID := range []ActorID{"bot-1", "bot-2", "bot-3", "bot-4", "bot-5"} {
		votes[voterID] = MainPlayerActorID
	}
	state = castSomeVotes(t, state, votes)

	certain, err := MainPlayerEliminationIsCertain(state)
	if err != nil {
		t.Fatalf("MainPlayerEliminationIsCertain() error = %v", err)
	}
	if !certain {
		t.Fatal("player elimination is certain with five votes and three possible votes remaining")
	}

	resolved, err := ResolveCertainMainPlayerElimination(state)
	if err != nil {
		t.Fatalf("ResolveCertainMainPlayerElimination() error = %v", err)
	}
	if resolved.Phase != PhaseFinished ||
		resolved.Outcome == nil ||
		resolved.Outcome.EliminatedActorID != MainPlayerActorID ||
		resolved.Outcome.Winner != "" {
		t.Fatalf("early elimination outcome = phase %q, outcome %+v", resolved.Phase, resolved.Outcome)
	}
	if len(resolved.ResolvedVoteRounds) != 1 ||
		len(resolved.ResolvedVoteRounds[0].Votes) != 5 {
		t.Fatalf("resolved ballots = %+v, want only five received votes", resolved.ResolvedVoteRounds)
	}
	if len(state.CurrentVotes) != 5 || state.Phase != PhaseVoting {
		t.Fatal("early elimination mutated the input state")
	}
}

func TestMainPlayerEliminationWaitsWhenRemainingVotesCouldTie(t *testing.T) {
	state := describeAll(t, testPlayerGame(t, RoleCivilian))
	state = castSomeVotes(t, state, map[ActorID]ActorID{
		"bot-1": MainPlayerActorID,
		"bot-2": MainPlayerActorID,
		"bot-3": MainPlayerActorID,
		"bot-4": MainPlayerActorID,
	})

	certain, err := MainPlayerEliminationIsCertain(state)
	if err != nil {
		t.Fatalf("MainPlayerEliminationIsCertain() error = %v", err)
	}
	if certain {
		t.Fatal("player elimination is not certain while remaining voters can tie the count")
	}
	_, err = ResolveCertainMainPlayerElimination(state)
	requireGameError(t, err, ErrEliminationUncertain)
}

func mustBeginNextRound(t *testing.T, state GameState) GameState {
	t.Helper()
	next, err := BeginNextRound(state, reverseActorIDs(state.AliveActorIDs))
	if err != nil {
		t.Fatalf("BeginNextRound() error = %v", err)
	}
	return next
}

func TestBeginNextRoundRequiresResolvedPhaseAndValidOrder(t *testing.T) {
	state := testGame(t, "actor-8")
	_, err := BeginNextRound(state, reverseActorIDs(testActorIDs))
	requireGameError(t, err, ErrInvalidPhase)

	state = describeAll(t, state)
	state = castVotes(t, state, map[ActorID]ActorID{
		"actor-1": "actor-7",
		"actor-2": "actor-7",
		"actor-3": "actor-7",
		"actor-4": "actor-7",
		"actor-5": "actor-8",
		"actor-6": "actor-8",
		"actor-7": "actor-1",
		"actor-8": "actor-1",
	})
	state, err = ResolveVote(state, ResolveVoteInput{})
	if err != nil {
		t.Fatalf("ResolveVote() error = %v", err)
	}

	_, err = BeginNextRound(state, state.AliveActorIDs[:len(state.AliveActorIDs)-1])
	requireGameError(t, err, ErrInvalidTurnOrder)

	next := mustBeginNextRound(t, state)
	if next.Phase != PhaseDescribing ||
		next.Round != 2 ||
		!reflect.DeepEqual(next.DescriptionOrder, reverseActorIDs(state.AliveActorIDs)) {
		t.Fatalf("next round state = phase %q round %d order %v", next.Phase, next.Round, next.DescriptionOrder)
	}
}

func TestRuleFunctionsDoNotMutateOrShareInputState(t *testing.T) {
	state := testGame(t, "actor-8")
	before := cloneGameState(state)
	next, err := SubmitDescription(state, state.DescriptionOrder[0], "description")
	if err != nil {
		t.Fatalf("SubmitDescription() error = %v", err)
	}
	if !reflect.DeepEqual(state, before) {
		t.Fatal("SubmitDescription() mutated its input")
	}

	next.DescriptionOrder[0] = "changed"
	next.Secrets["actor-8"] = ActorSecret{Role: RoleCivilian, Word: "changed"}
	next.Actors[0].Name = "changed"
	if !reflect.DeepEqual(state, before) {
		t.Fatal("returned state shares mutable data with its input")
	}

	voting := describeAll(t, testGame(t, "actor-8"))
	voting = castVotes(t, voting, map[ActorID]ActorID{
		"actor-1": "actor-7",
		"actor-2": "actor-7",
		"actor-3": "actor-7",
		"actor-4": "actor-8",
		"actor-5": "actor-8",
		"actor-6": "actor-8",
		"actor-7": "actor-1",
		"actor-8": "actor-2",
	})
	before = cloneGameState(voting)
	resolved, err := ResolveVote(voting, ResolveVoteInput{
		TieBreakOrder: []ActorID{"actor-7", "actor-8"},
	})
	if err != nil {
		t.Fatalf("ResolveVote() error = %v", err)
	}
	resolved.ResolvedVoteRounds[0].Votes[0].TargetID = "changed"
	resolved.ResolvedVoteRounds[0].TiedActorIDs[0] = "changed"
	if !reflect.DeepEqual(voting, before) {
		t.Fatal("ResolveVote() output shares nested mutable data with its input")
	}
}

func TestResolveVoteRejectsMalformedVoteState(t *testing.T) {
	state := describeAll(t, testGame(t, "actor-8"))
	targets := make(map[ActorID]ActorID, len(state.EligibleVoterIDs))
	for _, voterID := range state.EligibleVoterIDs {
		targets[voterID] = "actor-8"
		if voterID == "actor-8" {
			targets[voterID] = "actor-7"
		}
	}
	state = castVotes(t, state, targets)
	state.CurrentVotes[1].VoterID = state.CurrentVotes[0].VoterID
	_, err := ResolveVote(state, ResolveVoteInput{})
	requireGameError(t, err, ErrDuplicateAction)
}
