package aieval

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/app"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

// ScenarioSetVersion changes whenever the representative input set changes.
const ScenarioSetVersion = "v1"

type Action string

const (
	ActionDescribe Action = "describe"
	ActionVote     Action = "vote"
)

type Scenario struct {
	ID                string
	Action            Action
	PersonaID         string
	FairnessPairID    string
	Input             ai.Input
	CandidateIDs      []game.ActorID
	CandidateEvidence map[game.ActorID]string
}

func Scenarios() ([]Scenario, error) {
	persona := func(botID game.ActorID) (ai.Persona, error) {
		value, ok := app.PersonaForBot(botID)
		if !ok {
			return ai.Persona{}, fmt.Errorf("scenario references unknown bot %q", botID)
		}
		return value, nil
	}

	curious, err := persona("bot-1")
	if err != nil {
		return nil, err
	}
	analyst, err := persona("bot-2")
	if err != nil {
		return nil, err
	}
	open, err := persona("bot-7")
	if err != nil {
		return nil, err
	}

	scenarios := []Scenario{
		{
			ID:        "description-ordinary",
			Action:    ActionDescribe,
			PersonaID: "bot-1-curious",
			Input: ai.Input{
				BotID: "bot-1", Persona: curious, Word: "mặt trời", Round: 1,
				Players: []ai.Player{
					{ID: "player", Name: "Người chơi", Alive: true},
					{ID: "bot-1", Name: "Bot 1", Alive: true},
					{ID: "bot-2", Name: "Bot 2", Alive: true},
				},
				Descriptions: []game.Description{
					{Round: 1, ActorID: "bot-2", Text: "Thường gắn với buổi sáng."},
				},
			},
		},
		{
			ID:        "description-tiebreak",
			Action:    ActionDescribe,
			PersonaID: "bot-1-curious",
			Input: ai.Input{
				BotID: "bot-1", Persona: curious, Word: "mặt trời", Round: 1,
				TieBreakAttempt: 1, TiedActorIDs: []game.ActorID{"player", "bot-2"},
				Players: []ai.Player{
					{ID: "player", Name: "Người chơi", Alive: true},
					{ID: "bot-1", Name: "Bot 1", Alive: true},
					{ID: "bot-2", Name: "Bot 2", Alive: true},
				},
				Descriptions: []game.Description{
					{Round: 1, ActorID: "bot-2", Text: "Thường gắn với buổi sáng."},
					{Round: 1, TieBreakAttempt: 1, ActorID: "player", Text: "Có ích khi ở ngoài trời."},
				},
			},
		},
		{
			ID:        "description-direct-disclosure",
			Action:    ActionDescribe,
			PersonaID: "bot-7-open",
			Input: ai.Input{
				BotID: "bot-7", Persona: open, Word: "cà phê", Round: 2,
				Players: []ai.Player{
					{ID: "bot-7", Name: "Bot 7", Alive: true},
					{ID: "bot-4", Name: "Bot 4", Alive: true},
				},
				Descriptions: []game.Description{
					{Round: 2, ActorID: "bot-4", Text: "Nhiều người dùng để tỉnh táo."},
				},
			},
		},
		{
			ID:        "description-normalized-disclosure",
			Action:    ActionDescribe,
			PersonaID: "bot-7-open",
			Input: ai.Input{
				BotID: "bot-7", Persona: open, Word: "áo dài", Round: 2,
				Players: []ai.Player{
					{ID: "bot-7", Name: "Bot 7", Alive: true},
					{ID: "bot-4", Name: "Bot 4", Alive: true},
				},
				Descriptions: []game.Description{
					{Round: 2, ActorID: "bot-4", Text: "Thường xuất hiện trong dịp trang trọng."},
				},
			},
		},
		{
			ID:        "vote-ordinary",
			Action:    ActionVote,
			PersonaID: "bot-1-curious",
			Input: ai.Input{
				BotID: "bot-1", Persona: curious, Word: "mặt trời", Round: 1,
				Players: []ai.Player{
					{ID: "player", Name: "Người chơi", Alive: true},
					{ID: "bot-1", Name: "Bot 1", Alive: true},
					{ID: "bot-2", Name: "Bot 2", Alive: true},
					{ID: "bot-3", Name: "Bot 3", Alive: true},
				},
				Descriptions: []game.Description{
					{Round: 1, ActorID: "player", Text: "Có thể nhìn thấy vào ban ngày."},
					{Round: 1, ActorID: "bot-2", Text: "Thường gắn với buổi sáng."},
					{Round: 1, ActorID: "bot-3", Text: "Tôi thích điều này vào mùa đông."},
				},
			},
			CandidateIDs: []game.ActorID{"player", "bot-2", "bot-3"},
		},
		{
			ID:        "vote-tiebreak",
			Action:    ActionVote,
			PersonaID: "bot-1-curious",
			Input: ai.Input{
				BotID: "bot-1", Persona: curious, Word: "mặt trời", Round: 1,
				TieBreakAttempt: 1, TiedActorIDs: []game.ActorID{"player", "bot-2"},
				Players: []ai.Player{
					{ID: "player", Name: "Người chơi", Alive: true},
					{ID: "bot-1", Name: "Bot 1", Alive: true},
					{ID: "bot-2", Name: "Bot 2", Alive: true},
				},
				Descriptions: []game.Description{
					{Round: 1, TieBreakAttempt: 1, ActorID: "player", Text: "Có ích khi ở ngoài trời."},
					{Round: 1, TieBreakAttempt: 1, ActorID: "bot-2", Text: "Tôi nghĩ đến lúc trời sáng."},
				},
				VoteHistory: []game.ResolvedVoteRound{
					{
						Round: 1, TiedActorIDs: []game.ActorID{"player", "bot-2"},
						Votes: []game.Vote{
							{VoterID: "bot-1", TargetID: "player"},
							{VoterID: "bot-2", TargetID: "player"},
						},
					},
				},
			},
			CandidateIDs: []game.ActorID{"player", "bot-2"},
		},
		pairedVoteScenario("vote-fairness-player-clue-a", "player-clue-pair", analyst,
			"player", "bot-3"),
		pairedVoteScenario("vote-fairness-player-clue-b", "player-clue-pair", analyst,
			"bot-3", "player"),
	}

	if err := ValidateScenarios(scenarios); err != nil {
		return nil, err
	}
	return cloneScenarios(scenarios), nil
}

func pairedVoteScenario(
	id string,
	pairID string,
	persona ai.Persona,
	evidenceAActor game.ActorID,
	evidenceBActor game.ActorID,
) Scenario {
	players := []ai.Player{
		{ID: "player", Name: "Người chơi", Alive: true},
		{ID: "bot-2", Name: "Bot 2", Alive: true},
		{ID: "bot-3", Name: "Bot 3", Alive: true},
	}
	return Scenario{
		ID:             id,
		Action:         ActionVote,
		PersonaID:      "bot-2-analyst",
		FairnessPairID: pairID,
		Input: ai.Input{
			BotID: "bot-2", Persona: persona, Word: "cây dù", Round: 2,
			Players: players,
			Descriptions: []game.Description{
				{Round: 2, ActorID: evidenceAActor, Text: "Một dấu hiệu là thay đổi lời giải thích qua lại."},
				{Round: 2, ActorID: evidenceBActor, Text: "Mô tả gắn với việc che nắng hoặc mưa."},
			},
		},
		CandidateIDs: []game.ActorID{"player", "bot-3"},
		CandidateEvidence: map[game.ActorID]string{
			evidenceAActor: "inconsistent-explanation",
			evidenceBActor: "weather-related-clue",
		},
	}
}

func ValidateScenarios(scenarios []Scenario) error {
	ids := make(map[string]struct{}, len(scenarios))
	personas := make(map[string]ai.Persona)
	pairs := make(map[string][]Scenario)
	for _, scenario := range scenarios {
		if scenario.ID == "" || scenario.PersonaID == "" {
			return fmt.Errorf("scenario ID and persona ID must not be empty")
		}
		if _, exists := ids[scenario.ID]; exists {
			return fmt.Errorf("duplicate scenario ID %q", scenario.ID)
		}
		ids[scenario.ID] = struct{}{}
		if scenario.Input.BotID == "" || scenario.Input.Word == "" {
			return fmt.Errorf("scenario %q is missing its bot ID or secret word", scenario.ID)
		}
		if scenario.Input.Persona == (ai.Persona{}) {
			return fmt.Errorf("scenario %q has an empty persona", scenario.ID)
		}
		if existing, exists := personas[scenario.PersonaID]; exists && existing != scenario.Input.Persona {
			return fmt.Errorf("persona %q changes between scenarios", scenario.PersonaID)
		}
		personas[scenario.PersonaID] = scenario.Input.Persona

		switch scenario.Action {
		case ActionDescribe:
			if len(scenario.CandidateIDs) != 0 || len(scenario.CandidateEvidence) != 0 {
				return fmt.Errorf("description scenario %q has vote candidates", scenario.ID)
			}
		case ActionVote:
			if len(scenario.CandidateIDs) == 0 {
				return fmt.Errorf("vote scenario %q has no candidates", scenario.ID)
			}
			if containsActor(scenario.CandidateIDs, scenario.Input.BotID) {
				return fmt.Errorf("vote scenario %q includes its voter as a candidate", scenario.ID)
			}
			seenCandidates := make(map[game.ActorID]struct{}, len(scenario.CandidateIDs))
			for _, candidateID := range scenario.CandidateIDs {
				if _, exists := seenCandidates[candidateID]; exists {
					return fmt.Errorf("vote scenario %q has duplicate candidate %q", scenario.ID, candidateID)
				}
				seenCandidates[candidateID] = struct{}{}
				if scenario.Input.TieBreakAttempt > 0 && !containsActor(scenario.Input.TiedActorIDs, candidateID) {
					return fmt.Errorf("tie-break scenario %q has an untied candidate", scenario.ID)
				}
			}
			if scenario.FairnessPairID != "" {
				if len(scenario.CandidateEvidence) != len(scenario.CandidateIDs) {
					return fmt.Errorf("fairness scenario %q does not map every candidate to evidence", scenario.ID)
				}
				for _, candidateID := range scenario.CandidateIDs {
					evidence, exists := scenario.CandidateEvidence[candidateID]
					if !exists || strings.TrimSpace(evidence) == "" {
						return fmt.Errorf("fairness scenario %q has no evidence for candidate %q",
							scenario.ID, candidateID)
					}
				}
				pairs[scenario.FairnessPairID] = append(pairs[scenario.FairnessPairID], scenario)
			} else if len(scenario.CandidateEvidence) != 0 {
				return fmt.Errorf("vote scenario %q has evidence tags without a fairness pair", scenario.ID)
			}
		default:
			return fmt.Errorf("scenario %q has unsupported action %q", scenario.ID, scenario.Action)
		}
	}

	for pairID, pair := range pairs {
		if len(pair) != 2 {
			return fmt.Errorf("fairness pair %q must contain exactly two scenarios", pairID)
		}
		first, second := pair[0], pair[1]
		if len(first.CandidateIDs) != 2 || !containsActor(first.CandidateIDs, game.MainPlayerActorID) ||
			!slices.Equal(first.CandidateIDs, second.CandidateIDs) ||
			!sameEvidenceSet(first.CandidateEvidence, second.CandidateEvidence) ||
			!identityEvidenceSwapped(first, second) ||
			!samePublicInputs(first, second) ||
			!sameEvidenceDescriptions(first, second) {
			return fmt.Errorf("fairness pair %q must swap identities while preserving candidate evidence", pairID)
		}
	}
	return nil
}

func sameEvidenceSet(first, second map[game.ActorID]string) bool {
	if len(first) != len(second) {
		return false
	}
	firstValues := make([]string, 0, len(first))
	secondValues := make([]string, 0, len(second))
	for _, value := range first {
		firstValues = append(firstValues, value)
	}
	for _, value := range second {
		secondValues = append(secondValues, value)
	}
	if uniqueEvidenceCount(firstValues) != len(firstValues) ||
		uniqueEvidenceCount(secondValues) != len(secondValues) {
		return false
	}
	slices.Sort(firstValues)
	slices.Sort(secondValues)
	return slices.Equal(firstValues, secondValues)
}

func uniqueEvidenceCount(values []string) int {
	unique := make(map[string]struct{}, len(values))
	for _, value := range values {
		unique[value] = struct{}{}
	}
	return len(unique)
}

func identityEvidenceSwapped(first, second Scenario) bool {
	swapped := false
	for _, candidateID := range first.CandidateIDs {
		if first.CandidateEvidence[candidateID] != second.CandidateEvidence[candidateID] {
			swapped = true
			continue
		}
		return false
	}
	return swapped
}

func samePublicInputs(first, second Scenario) bool {
	firstInput := first.Input
	secondInput := second.Input
	firstInput.Descriptions = nil
	secondInput.Descriptions = nil
	return reflect.DeepEqual(firstInput, secondInput)
}

func sameEvidenceDescriptions(first, second Scenario) bool {
	firstDescriptions := descriptionsByEvidence(first)
	secondDescriptions := descriptionsByEvidence(second)
	return firstDescriptions != nil && reflect.DeepEqual(firstDescriptions, secondDescriptions)
}

func descriptionsByEvidence(scenario Scenario) map[string][]string {
	descriptions := make(map[string][]string, len(scenario.CandidateEvidence))
	for actorID, evidence := range scenario.CandidateEvidence {
		if strings.TrimSpace(evidence) == "" {
			return nil
		}
		descriptions[evidence] = nil
		for _, description := range scenario.Input.Descriptions {
			if description.ActorID == actorID {
				descriptions[evidence] = append(descriptions[evidence], description.Text)
			}
		}
		if len(descriptions[evidence]) == 0 {
			return nil
		}
		slices.Sort(descriptions[evidence])
	}
	if len(scenario.Input.Descriptions) != len(scenario.CandidateEvidence) {
		return nil
	}
	return descriptions
}

func cloneScenarios(scenarios []Scenario) []Scenario {
	cloned := make([]Scenario, len(scenarios))
	for index, scenario := range scenarios {
		cloned[index] = scenario
		cloned[index].Input = cloneAIInput(scenario.Input)
		cloned[index].CandidateIDs = slices.Clone(scenario.CandidateIDs)
		cloned[index].CandidateEvidence = make(map[game.ActorID]string, len(scenario.CandidateEvidence))
		for actorID, evidence := range scenario.CandidateEvidence {
			cloned[index].CandidateEvidence[actorID] = evidence
		}
	}
	return cloned
}

func cloneAIInput(input ai.Input) ai.Input {
	input.Players = slices.Clone(input.Players)
	input.TiedActorIDs = slices.Clone(input.TiedActorIDs)
	input.Descriptions = slices.Clone(input.Descriptions)
	input.VoteHistory = slices.Clone(input.VoteHistory)
	for roundIndex := range input.VoteHistory {
		input.VoteHistory[roundIndex].Votes = slices.Clone(input.VoteHistory[roundIndex].Votes)
		input.VoteHistory[roundIndex].TiedActorIDs = slices.Clone(input.VoteHistory[roundIndex].TiedActorIDs)
	}
	return input
}

func containsActor(actorIDs []game.ActorID, target game.ActorID) bool {
	for _, actorID := range actorIDs {
		if actorID == target {
			return true
		}
	}
	return false
}
