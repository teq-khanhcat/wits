package game

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	ActorCount    = 8
	SpyCount      = 4
	CivilianCount = ActorCount - SpyCount
)

func newError(code GameErrorCode, message string) error {
	return &GameError{Code: code, Message: message}
}

func cloneActorIDs(values []ActorID) []ActorID {
	if values == nil {
		return nil
	}
	cloned := make([]ActorID, len(values))
	copy(cloned, values)
	return cloned
}

func cloneVotes(values []Vote) []Vote {
	if values == nil {
		return nil
	}
	cloned := make([]Vote, len(values))
	copy(cloned, values)
	return cloned
}

func cloneResolvedVoteRounds(values []ResolvedVoteRound) []ResolvedVoteRound {
	if values == nil {
		return nil
	}
	cloned := make([]ResolvedVoteRound, len(values))
	for index, value := range values {
		cloned[index] = value
		cloned[index].Votes = cloneVotes(value.Votes)
		cloned[index].TiedActorIDs = cloneActorIDs(value.TiedActorIDs)
	}
	return cloned
}

func cloneGameState(state GameState) GameState {
	cloned := state
	if state.Actors != nil {
		cloned.Actors = make([]Actor, len(state.Actors))
		copy(cloned.Actors, state.Actors)
	}
	cloned.Secrets = make(map[ActorID]ActorSecret, len(state.Secrets))
	for actorID, secret := range state.Secrets {
		cloned.Secrets[actorID] = secret
	}
	cloned.AliveActorIDs = cloneActorIDs(state.AliveActorIDs)
	cloned.EliminatedActorIDs = cloneActorIDs(state.EliminatedActorIDs)
	cloned.TiedActorIDs = cloneActorIDs(state.TiedActorIDs)
	cloned.DescriptionOrder = cloneActorIDs(state.DescriptionOrder)
	if state.Descriptions != nil {
		cloned.Descriptions = make([]Description, len(state.Descriptions))
		copy(cloned.Descriptions, state.Descriptions)
	}
	if state.Statements != nil {
		cloned.Statements = make([]Statement, len(state.Statements))
		copy(cloned.Statements, state.Statements)
	}
	cloned.EligibleVoterIDs = cloneActorIDs(state.EligibleVoterIDs)
	cloned.CurrentVotes = cloneVotes(state.CurrentVotes)
	cloned.ResolvedVoteRounds = cloneResolvedVoteRounds(state.ResolvedVoteRounds)
	if state.Outcome != nil {
		outcome := *state.Outcome
		cloned.Outcome = &outcome
	}
	return cloned
}

func containsActorID(values []ActorID, actorID ActorID) bool {
	for _, value := range values {
		if value == actorID {
			return true
		}
	}
	return false
}

func isPermutation(candidate, expected []ActorID) bool {
	if len(candidate) != len(expected) {
		return false
	}

	remaining := make(map[ActorID]int, len(expected))
	for _, actorID := range expected {
		remaining[actorID]++
	}
	for _, actorID := range candidate {
		if remaining[actorID] == 0 {
			return false
		}
		remaining[actorID]--
	}
	return true
}

func currentCycleDescriptions(state GameState) []Description {
	var current []Description
	for _, description := range state.Descriptions {
		if description.Round == state.Round &&
			description.TieBreakAttempt == state.TieBreakAttempt {
			current = append(current, description)
		}
	}
	return current
}

func CreateGameState(input CreateGameInput) (GameState, error) {
	actorIDs := make([]ActorID, len(input.Actors))
	seen := make(map[ActorID]struct{}, len(input.Actors))
	for index, actor := range input.Actors {
		if strings.TrimSpace(string(actor.ID)) == "" {
			return GameState{}, newError(ErrInvalidSetup, "Actor IDs must not be empty.")
		}
		if _, exists := seen[actor.ID]; exists {
			return GameState{}, newError(ErrInvalidSetup, "Actor IDs must be unique.")
		}
		seen[actor.ID] = struct{}{}
		actorIDs[index] = actor.ID
	}
	if len(input.Actors) != ActorCount {
		return GameState{}, newError(
			ErrInvalidSetup,
			fmt.Sprintf("A game must have exactly %d actors.", ActorCount),
		)
	}

	if len(input.SpyActorIDs) != SpyCount {
		return GameState{}, newError(
			ErrInvalidSetup,
			fmt.Sprintf("A game must have exactly %d spies.", SpyCount),
		)
	}
	spyActorIDs := make(map[ActorID]struct{}, len(input.SpyActorIDs))
	for _, actorID := range input.SpyActorIDs {
		if !containsActorID(actorIDs, actorID) {
			return GameState{}, newError(ErrInvalidSetup, "Every spy must be one of the game actors.")
		}
		if _, exists := spyActorIDs[actorID]; exists {
			return GameState{}, newError(ErrInvalidSetup, "Spy actor IDs must be unique.")
		}
		spyActorIDs[actorID] = struct{}{}
	}
	if strings.TrimSpace(input.CivilianWord) == "" ||
		strings.TrimSpace(input.SpyWord) == "" ||
		input.CivilianWord == input.SpyWord {
		return GameState{}, newError(ErrInvalidSetup, "The civilian and spy words must be non-empty and different.")
	}
	if !isPermutation(input.DescriptionOrder, actorIDs) {
		return GameState{}, newError(
			ErrInvalidTurnOrder,
			"The description order must contain every actor exactly once.",
		)
	}

	secrets := make(map[ActorID]ActorSecret, len(input.Actors))
	for _, actor := range input.Actors {
		if _, isSpy := spyActorIDs[actor.ID]; isSpy {
			secrets[actor.ID] = ActorSecret{Role: RoleSpy, Word: input.SpyWord}
			continue
		}
		secrets[actor.ID] = ActorSecret{Role: RoleCivilian, Word: input.CivilianWord}
	}

	return GameState{
		Actors:             append([]Actor(nil), input.Actors...),
		Secrets:            secrets,
		AliveActorIDs:      cloneActorIDs(actorIDs),
		EliminatedActorIDs: []ActorID{},
		Phase:              PhaseDescribing,
		Round:              1,
		TieBreakAttempt:    0,
		TiedActorIDs:       []ActorID{},
		DescriptionOrder:   cloneActorIDs(input.DescriptionOrder),
		Descriptions:       []Description{},
		Statements:         []Statement{},
		EligibleVoterIDs:   cloneActorIDs(actorIDs),
		CurrentVotes:       []Vote{},
		ResolvedVoteRounds: []ResolvedVoteRound{},
		Outcome:            nil,
	}, nil
}

func SubmitDescription(state GameState, actorID ActorID, text string) (GameState, error) {
	if state.Phase != PhaseDescribing {
		return GameState{}, newError(ErrInvalidPhase, "Descriptions are only accepted during the description phase.")
	}
	if !containsActorID(state.AliveActorIDs, actorID) {
		return GameState{}, newError(ErrActorNotAlive, "Only a living actor may describe.")
	}
	if strings.TrimSpace(text) == "" {
		return GameState{}, newError(ErrInvalidDescription, "A description must not be empty.")
	}

	cycleDescriptions := currentCycleDescriptions(state)
	for _, description := range cycleDescriptions {
		if description.ActorID == actorID {
			return GameState{}, newError(ErrDuplicateAction, "This actor has already described in this phase.")
		}
	}

	var nextActorID ActorID
	for _, orderedActorID := range state.DescriptionOrder {
		alreadyDescribed := false
		for _, description := range cycleDescriptions {
			if description.ActorID == orderedActorID {
				alreadyDescribed = true
				break
			}
		}
		if !alreadyDescribed {
			nextActorID = orderedActorID
			break
		}
	}
	if nextActorID != actorID {
		return GameState{}, newError(ErrNotYourTurn, "Descriptions must follow the supplied turn order.")
	}

	next := cloneGameState(state)
	next.Descriptions = append(next.Descriptions, Description{
		Round:           state.Round,
		TieBreakAttempt: state.TieBreakAttempt,
		ActorID:         actorID,
		Text:            strings.TrimSpace(text),
	})

	allSubmitted := true
	for _, orderedActorID := range state.DescriptionOrder {
		found := false
		for _, description := range next.Descriptions {
			if description.Round == state.Round &&
				description.TieBreakAttempt == state.TieBreakAttempt &&
				description.ActorID == orderedActorID {
				found = true
				break
			}
		}
		if !found {
			allSubmitted = false
			break
		}
	}
	if allSubmitted {
		next.Phase = PhaseDiscussing
		// Tie-break rounds have no discussion.
		if state.TieBreakAttempt > 0 {
			next.Phase = PhaseVoting
		}
	}
	return next, nil
}

// NextStatementActor returns who speaks next in this round's discussion.
// Statements follow the description order, with the main player always last.
func NextStatementActor(state GameState) (ActorID, bool) {
	spoken := make(map[ActorID]bool)
	for _, statement := range state.Statements {
		if statement.Round == state.Round {
			spoken[statement.ActorID] = true
		}
	}
	playerPending := false
	for _, actorID := range state.DescriptionOrder {
		switch {
		case spoken[actorID]:
		case actorID == MainPlayerActorID:
			playerPending = true
		default:
			return actorID, true
		}
	}
	if playerPending {
		return MainPlayerActorID, true
	}
	return "", false
}

func checkStatementTurn(state GameState, actorID ActorID) error {
	if state.Phase != PhaseDiscussing {
		return newError(ErrInvalidPhase, "Statements are only accepted during the discussion phase.")
	}
	if !containsActorID(state.AliveActorIDs, actorID) {
		return newError(ErrActorNotAlive, "Only a living actor may speak.")
	}
	for _, statement := range state.Statements {
		if statement.Round == state.Round && statement.ActorID == actorID {
			return newError(ErrDuplicateAction, "This actor has already spoken in this round.")
		}
	}
	if nextActorID, found := NextStatementActor(state); !found || nextActorID != actorID {
		return newError(ErrNotYourTurn, "Statements must follow the supplied turn order.")
	}
	return nil
}

func SubmitStatement(state GameState, actorID, suspectID ActorID, text string) (GameState, error) {
	if err := checkStatementTurn(state, actorID); err != nil {
		return GameState{}, err
	}
	if suspectID == actorID || !containsActorID(state.AliveActorIDs, suspectID) {
		return GameState{}, newError(ErrInvalidTarget, "A suspect must be another living actor.")
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return GameState{}, newError(ErrInvalidStatement, "A statement must not be empty.")
	}
	if utf8.RuneCountInString(text) > MaxStatementRunes {
		return GameState{}, newError(
			ErrInvalidStatement,
			fmt.Sprintf("A statement must not be longer than %d characters.", MaxStatementRunes),
		)
	}
	if strings.ContainsFunc(text, isLineBreakOrControl) {
		return GameState{}, newError(ErrInvalidStatement, "A statement must be a single line of text.")
	}

	next := cloneGameState(state)
	next.Statements = append(next.Statements, Statement{
		Round:     state.Round,
		ActorID:   actorID,
		SuspectID: suspectID,
		Text:      text,
	})
	if _, pending := NextStatementActor(next); !pending {
		next.Phase = PhaseVoting
	}
	return next, nil
}

// SkipStatement lets the main player, who speaks last, stay silent.
func SkipStatement(state GameState, actorID ActorID) (GameState, error) {
	if actorID != MainPlayerActorID {
		return GameState{}, newError(ErrInvalidStatement, "Only the main player may skip.")
	}
	if err := checkStatementTurn(state, actorID); err != nil {
		return GameState{}, err
	}

	next := cloneGameState(state)
	next.Phase = PhaseVoting
	return next, nil
}

func isLineBreakOrControl(character rune) bool {
	return unicode.IsControl(character) || character == '\u2028' || character == '\u2029'
}

func SubmitVote(state GameState, voterID, targetID ActorID) (GameState, error) {
	if state.Phase != PhaseVoting {
		return GameState{}, newError(ErrInvalidPhase, "Votes are only accepted during the voting phase.")
	}
	if !containsActorID(state.EligibleVoterIDs, voterID) {
		return GameState{}, newError(ErrIneligibleVoter, "This actor is not eligible to vote in this phase.")
	}
	for _, vote := range state.CurrentVotes {
		if vote.VoterID == voterID {
			return GameState{}, newError(ErrDuplicateAction, "This actor has already voted in this phase.")
		}
	}
	if voterID == targetID {
		return GameState{}, newError(ErrSelfVote, "An actor cannot vote for themselves.")
	}
	if !containsActorID(state.AliveActorIDs, targetID) {
		return GameState{}, newError(ErrInvalidTarget, "A vote target must be a living actor.")
	}
	if len(state.TiedActorIDs) > 0 && !containsActorID(state.TiedActorIDs, targetID) {
		return GameState{}, newError(
			ErrInvalidTarget,
			"A tie-break vote target must be one of the tied actors.",
		)
	}

	next := cloneGameState(state)
	next.CurrentVotes = append(next.CurrentVotes, Vote{VoterID: voterID, TargetID: targetID})
	return next, nil
}

func createResolvedRound(state GameState, tiedActorIDs []ActorID) ResolvedVoteRound {
	return ResolvedVoteRound{
		Round:           state.Round,
		TieBreakAttempt: state.TieBreakAttempt,
		Votes:           cloneVotes(state.CurrentVotes),
		TiedActorIDs:    cloneActorIDs(tiedActorIDs),
	}
}

func eliminateActor(
	state GameState,
	eliminatedActorID ActorID,
	resolvedRound ResolvedVoteRound,
) (GameState, error) {
	if !containsActorID(state.AliveActorIDs, eliminatedActorID) {
		return GameState{}, newError(ErrInvalidTarget, "Only a living actor can be eliminated.")
	}
	_, exists := state.Secrets[eliminatedActorID]
	if !exists {
		return GameState{}, newError(ErrInvalidState, "The eliminated actor is missing a secret.")
	}

	next := cloneGameState(state)
	next.AliveActorIDs = make([]ActorID, 0, len(state.AliveActorIDs)-1)
	for _, actorID := range state.AliveActorIDs {
		if actorID != eliminatedActorID {
			next.AliveActorIDs = append(next.AliveActorIDs, actorID)
		}
	}
	next.EliminatedActorIDs = append(next.EliminatedActorIDs, eliminatedActorID)
	next.TiedActorIDs = []ActorID{}
	next.CurrentVotes = []Vote{}
	next.ResolvedVoteRounds = append(next.ResolvedVoteRounds, resolvedRound)

	if eliminatedActorID == MainPlayerActorID {
		next.Phase = PhaseFinished
		next.Outcome = &GameOutcome{EliminatedActorID: eliminatedActorID}
		return next, nil
	}

	var survivingSpies, survivingCivilians int
	for _, actorID := range next.AliveActorIDs {
		switch next.Secrets[actorID].Role {
		case RoleSpy:
			survivingSpies++
		case RoleCivilian:
			survivingCivilians++
		}
	}

	var winner WinningTeam
	if survivingSpies == 0 {
		winner = TeamCivilians
	} else if survivingCivilians == 0 || len(next.AliveActorIDs) == 2 {
		winner = TeamSpy
	}
	if winner == "" {
		next.Phase = PhaseRoundComplete
		next.Outcome = nil
		return next, nil
	}

	next.Phase = PhaseFinished
	next.Outcome = &GameOutcome{
		Winner:            winner,
		EliminatedActorID: eliminatedActorID,
	}
	return next, nil
}

func eliminateRandomTieChoice(
	state GameState,
	tiedActorIDs []ActorID,
	input ResolveVoteInput,
	resolvedRound ResolvedVoteRound,
) (GameState, error) {
	choice := input.RandomEliminationChoice
	if choice == "" {
		return GameState{}, newError(
			ErrMissingRandomChoice,
			"A server-supplied random choice is required to resolve this tie.",
		)
	}
	if !containsActorID(tiedActorIDs, choice) {
		return GameState{}, newError(
			ErrInvalidRandomChoice,
			"The random elimination choice must be one of the tied actors.",
		)
	}
	return eliminateActor(state, choice, resolvedRound)
}

func currentVoteCounts(
	state GameState,
	requireComplete bool,
) (map[ActorID]int, map[ActorID]struct{}, error) {
	if state.Phase != PhaseVoting {
		return nil, nil, newError(ErrInvalidPhase, "Votes can only be resolved during the voting phase.")
	}
	if requireComplete && (len(state.CurrentVotes) != len(state.EligibleVoterIDs) || len(state.CurrentVotes) == 0) {
		return nil, nil, newError(ErrVotesIncomplete, "Every eligible actor must submit a valid vote before resolution.")
	}

	votedActors := make(map[ActorID]struct{}, len(state.CurrentVotes))
	voteCounts := make(map[ActorID]int)
	for _, vote := range state.CurrentVotes {
		if !containsActorID(state.EligibleVoterIDs, vote.VoterID) {
			return nil, nil, newError(ErrIneligibleVoter, "A vote was submitted by an ineligible actor.")
		}
		if _, exists := votedActors[vote.VoterID]; exists {
			return nil, nil, newError(ErrDuplicateAction, "An actor has already voted in this phase.")
		}
		if vote.VoterID == vote.TargetID {
			return nil, nil, newError(ErrSelfVote, "An actor cannot vote for themselves.")
		}
		if !containsActorID(state.AliveActorIDs, vote.TargetID) {
			return nil, nil, newError(ErrInvalidTarget, "A vote target must be a living actor.")
		}
		if len(state.TiedActorIDs) > 0 && !containsActorID(state.TiedActorIDs, vote.TargetID) {
			return nil, nil, newError(
				ErrInvalidTarget,
				"A tie-break vote target must be one of the tied actors.",
			)
		}
		votedActors[vote.VoterID] = struct{}{}
		voteCounts[vote.TargetID]++
	}
	if requireComplete {
		for _, voterID := range state.EligibleVoterIDs {
			if _, exists := votedActors[voterID]; !exists {
				return nil, nil, newError(
					ErrVotesIncomplete,
					"Every eligible actor must submit a valid vote before resolution.",
				)
			}
		}
	}
	return voteCounts, votedActors, nil
}

func MainPlayerEliminationIsCertain(state GameState) (bool, error) {
	voteCounts, votedActors, err := currentVoteCounts(state, false)
	if err != nil {
		return false, err
	}

	possibleTargets := state.AliveActorIDs
	if len(state.TiedActorIDs) > 0 {
		possibleTargets = state.TiedActorIDs
	}
	if !containsActorID(possibleTargets, MainPlayerActorID) || len(possibleTargets) < 2 {
		return false, nil
	}

	playerVotes := voteCounts[MainPlayerActorID]
	for _, targetID := range possibleTargets {
		if targetID == MainPlayerActorID {
			continue
		}
		maximumPossibleVotes := voteCounts[targetID]
		for _, voterID := range state.EligibleVoterIDs {
			if voterID == targetID {
				continue
			}
			if _, alreadyVoted := votedActors[voterID]; !alreadyVoted {
				maximumPossibleVotes++
			}
		}
		if playerVotes <= maximumPossibleVotes {
			return false, nil
		}
	}
	return true, nil
}

func ResolveCertainMainPlayerElimination(state GameState) (GameState, error) {
	certain, err := MainPlayerEliminationIsCertain(state)
	if err != nil {
		return GameState{}, err
	}
	if !certain {
		return GameState{}, newError(
			ErrEliminationUncertain,
			"The main player is not guaranteed to be eliminated by the current votes.",
		)
	}
	return eliminateActor(
		state,
		MainPlayerActorID,
		createResolvedRound(state, []ActorID{}),
	)
}

func LeadingVoteTargets(state GameState) ([]ActorID, error) {
	voteCounts, _, err := currentVoteCounts(state, true)
	if err != nil {
		return nil, err
	}

	highestVoteCount := 0
	for _, count := range voteCounts {
		if count > highestVoteCount {
			highestVoteCount = count
		}
	}
	leaders := make([]ActorID, 0)
	for _, actorID := range state.AliveActorIDs {
		if voteCounts[actorID] == highestVoteCount {
			leaders = append(leaders, actorID)
		}
	}
	if len(leaders) == 0 {
		return nil, newError(ErrInvalidState, "The votes do not identify a living target.")
	}
	return leaders, nil
}

func ResolveVote(state GameState, input ResolveVoteInput) (GameState, error) {
	leaders, err := LeadingVoteTargets(state)
	if err != nil {
		return GameState{}, err
	}

	tiedActorIDs := []ActorID{}
	if len(leaders) > 1 {
		tiedActorIDs = leaders
	}
	resolvedRound := createResolvedRound(state, tiedActorIDs)
	if len(leaders) == 1 {
		return eliminateActor(state, leaders[0], resolvedRound)
	}

	eligibleTieBreakVoters := make([]ActorID, 0, len(state.AliveActorIDs)-len(leaders))
	for _, actorID := range state.AliveActorIDs {
		if !containsActorID(leaders, actorID) {
			eligibleTieBreakVoters = append(eligibleTieBreakVoters, actorID)
		}
	}
	if len(eligibleTieBreakVoters) == 0 || state.TieBreakAttempt >= MaxTieBreakAttempt {
		return eliminateRandomTieChoice(state, leaders, input, resolvedRound)
	}
	if input.TieBreakOrder == nil {
		return GameState{}, newError(
			ErrMissingTurnOrder,
			"A server-supplied order is required for tied actors to describe again.",
		)
	}
	if !isPermutation(input.TieBreakOrder, leaders) {
		return GameState{}, newError(
			ErrInvalidTurnOrder,
			"The tie-break order must contain each tied actor exactly once.",
		)
	}

	next := cloneGameState(state)
	next.Phase = PhaseTieBreakPending
	next.TieBreakAttempt++
	next.TiedActorIDs = cloneActorIDs(leaders)
	next.DescriptionOrder = cloneActorIDs(input.TieBreakOrder)
	next.EligibleVoterIDs = eligibleTieBreakVoters
	next.CurrentVotes = []Vote{}
	next.ResolvedVoteRounds = append(next.ResolvedVoteRounds, resolvedRound)
	return next, nil
}

func BeginTieBreak(state GameState) (GameState, error) {
	if state.Phase != PhaseTieBreakPending {
		return GameState{}, newError(
			ErrInvalidPhase,
			"A tie-break can only begin after a tied vote is confirmed.",
		)
	}
	if state.TieBreakAttempt == 0 ||
		len(state.TiedActorIDs) < 2 ||
		!isPermutation(state.DescriptionOrder, state.TiedActorIDs) ||
		len(state.CurrentVotes) != 0 {
		return GameState{}, newError(ErrInvalidState, "The pending tie-break state is invalid.")
	}

	next := cloneGameState(state)
	next.Phase = PhaseDescribing
	return next, nil
}

func BeginNextRound(state GameState, descriptionOrder []ActorID) (GameState, error) {
	if state.Phase != PhaseRoundComplete {
		return GameState{}, newError(
			ErrInvalidPhase,
			"A new round can only begin after the previous round is resolved.",
		)
	}
	if !isPermutation(descriptionOrder, state.AliveActorIDs) {
		return GameState{}, newError(
			ErrInvalidTurnOrder,
			"The next round order must contain every living actor exactly once.",
		)
	}

	next := cloneGameState(state)
	next.Phase = PhaseDescribing
	next.Round++
	next.TieBreakAttempt = 0
	next.TiedActorIDs = []ActorID{}
	next.DescriptionOrder = cloneActorIDs(descriptionOrder)
	next.EligibleVoterIDs = cloneActorIDs(state.AliveActorIDs)
	next.CurrentVotes = []Vote{}
	return next, nil
}
