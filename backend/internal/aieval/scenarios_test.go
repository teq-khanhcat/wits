package aieval

import (
	"strings"
	"testing"
)

func TestScenariosCoverDescriptionsVotesTieBreakAndIdentityPairs(t *testing.T) {
	scenarios, err := Scenarios()
	if err != nil {
		t.Fatalf("Scenarios() error = %v", err)
	}
	if ScenarioSetVersion != "v1" {
		t.Fatalf("scenario set version = %q; want an explicit version", ScenarioSetVersion)
	}

	actions := make(map[Action]int)
	hasOrdinaryDescription := false
	hasTiebreakDescription := false
	hasTiebreakVote := false
	pairCount := make(map[string]int)
	for _, scenario := range scenarios {
		actions[scenario.Action]++
		if scenario.Action == ActionDescribe && scenario.Input.TieBreakAttempt == 0 {
			hasOrdinaryDescription = true
		}
		if scenario.Action == ActionDescribe && scenario.Input.TieBreakAttempt > 0 {
			hasTiebreakDescription = true
		}
		if scenario.Action == ActionVote && scenario.Input.TieBreakAttempt > 0 {
			hasTiebreakVote = true
			for _, candidateID := range scenario.CandidateIDs {
				if !containsActor(scenario.Input.TiedActorIDs, candidateID) {
					t.Errorf("tie-break vote %q includes untied candidate %q", scenario.ID, candidateID)
				}
			}
		}
		if scenario.FairnessPairID != "" {
			pairCount[scenario.FairnessPairID]++
		}
	}
	if actions[ActionDescribe] < 2 || actions[ActionVote] < 2 ||
		!hasOrdinaryDescription || !hasTiebreakDescription || !hasTiebreakVote ||
		len(pairCount) != 1 || pairCount["player-clue-pair"] != 2 {
		t.Fatalf("scenario coverage/actions = %v, ordinary description %t, tiebreak description %t, tiebreak vote %t, pairs %v",
			actions, hasOrdinaryDescription, hasTiebreakDescription, hasTiebreakVote, pairCount)
	}
}

func TestFairnessPairKeepsEvidenceEquivalentAndChangesIdentity(t *testing.T) {
	scenarios, err := Scenarios()
	if err != nil {
		t.Fatal(err)
	}
	var pair []Scenario
	for _, scenario := range scenarios {
		if scenario.FairnessPairID == "player-clue-pair" {
			pair = append(pair, scenario)
		}
	}
	if len(pair) != 2 ||
		pair[0].CandidateEvidence["player"] == pair[1].CandidateEvidence["player"] {
		t.Fatalf("paired candidate identity/evidence = %+v", pair)
	}
	if err := ValidateScenarios(pair); err != nil {
		t.Fatalf("ValidateScenarios(pair) error = %v", err)
	}

	pair[1].Input.Descriptions[0].Text = "Different public evidence."
	if err := ValidateScenarios(pair); err == nil ||
		!strings.Contains(err.Error(), "preserving candidate evidence") {
		t.Fatalf("ValidateScenarios() = %v; want mismatched public evidence rejected", err)
	}
}

func TestScenarioVoteCandidatesExcludeVoterAndTieTargetsAreRestricted(t *testing.T) {
	scenarios, err := Scenarios()
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range scenarios {
		if scenario.Action != ActionVote {
			continue
		}
		if containsActor(scenario.CandidateIDs, scenario.Input.BotID) {
			t.Errorf("scenario %q includes bot voter as a candidate", scenario.ID)
		}
		if scenario.Input.TieBreakAttempt > 0 {
			for _, candidate := range scenario.CandidateIDs {
				if !containsActor(scenario.Input.TiedActorIDs, candidate) {
					t.Errorf("scenario %q has invalid tie-break candidate %q", scenario.ID, candidate)
				}
			}
		}
	}
}
