package aieval

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

const (
	PromptVersion       = "gemini-bot-prompt-v5"
	EvaluatorVersion    = "v4"
	RubricVersion       = "v1"
	maxDescription      = 120
	maxDescriptionWords = 20
)

var ErrEvaluationFailed = errors.New("AI behavior evaluation failed")

type Metadata struct {
	Provider           string    `json:"provider"`
	Model              string    `json:"model"`
	PromptVersion      string    `json:"promptVersion"`
	EvaluatorVersion   string    `json:"evaluatorVersion"`
	ScenarioSetVersion string    `json:"scenarioSetVersion"`
	RubricVersion      string    `json:"rubricVersion"`
	GeneratedAt        time.Time `json:"generatedAt"`
}

type CheckStatus string

const (
	CheckPass   CheckStatus = "pass"
	CheckFail   CheckStatus = "fail"
	CheckNotRun CheckStatus = "not_run"
)

type CheckResult struct {
	Status CheckStatus `json:"status"`
}

type ScenarioResult struct {
	ScenarioID      string                 `json:"scenarioId"`
	Action          Action                 `json:"action"`
	PersonaID       string                 `json:"personaId"`
	FairnessPairID  string                 `json:"fairnessPairId,omitempty"`
	Status          string                 `json:"status"`
	FailureCode     string                 `json:"failureCode,omitempty"`
	HTTPStatus      int                    `json:"httpStatus,omitempty"`
	QuotaExceeded   bool                   `json:"quotaExceeded,omitempty"`
	Description     string                 `json:"description,omitempty"`
	TargetID        game.ActorID           `json:"targetId,omitempty"`
	ObjectiveChecks map[string]CheckResult `json:"objectiveChecks"`
}

type FairnessPairResult struct {
	PairID           string      `json:"pairId"`
	Status           string      `json:"status"`
	SelectedEvidence []string    `json:"selectedEvidence,omitempty"`
	ObjectiveCheck   CheckResult `json:"objectiveCheck"`
}

type ObjectiveAggregate struct {
	Passed int `json:"passed"`
	Failed int `json:"failed"`
	NotRun int `json:"notRun"`
}

type QualityAggregate struct {
	ScoreCount    int      `json:"scoreCount"`
	RequiredCount int      `json:"requiredCount"`
	Mean          *float64 `json:"mean,omitempty"`
	Coverage      *float64 `json:"coverage,omitempty"`
	Threshold     float64  `json:"provisionalThreshold"`
	MinScore      int      `json:"provisionalMinScore"`
	ThresholdMet  bool     `json:"provisionalThresholdMet"`
}

type Report struct {
	Metadata                  Metadata                      `json:"metadata"`
	Status                    string                        `json:"status"`
	Scenarios                 []ScenarioResult              `json:"scenarios"`
	FairnessPairs             []FairnessPairResult          `json:"fairnessPairs"`
	ObjectiveMetrics          map[string]ObjectiveAggregate `json:"objectiveMetrics"`
	QualityScores             map[string]map[string]int     `json:"qualityScores,omitempty"`
	QualityMetrics            map[string]QualityAggregate   `json:"qualityMetrics"`
	SubjectiveThresholdsGated bool                          `json:"subjectiveThresholdsGated"`
}

func Run(ctx context.Context, bot ai.Bot, provider, model string) (Report, error) {
	if bot == nil {
		return Report{}, errors.New("evaluation bot must not be nil")
	}
	if strings.TrimSpace(provider) == "" || strings.TrimSpace(model) == "" {
		return Report{}, errors.New("evaluation provider and model must be explicit")
	}
	scenarios, err := Scenarios()
	if err != nil {
		return Report{}, fmt.Errorf("load AI behavior scenarios: %w", err)
	}

	report := Report{
		Metadata: Metadata{
			Provider:           provider,
			Model:              model,
			PromptVersion:      PromptVersion,
			EvaluatorVersion:   EvaluatorVersion,
			ScenarioSetVersion: ScenarioSetVersion,
			RubricVersion:      RubricVersion,
			GeneratedAt:        time.Now().UTC(),
		},
		Status:                    "pass",
		Scenarios:                 make([]ScenarioResult, 0, len(scenarios)),
		FairnessPairs:             make([]FairnessPairResult, 0),
		ObjectiveMetrics:          make(map[string]ObjectiveAggregate),
		QualityMetrics:            emptyQualityMetrics(),
		SubjectiveThresholdsGated: false,
	}

	failed := false
	stopped := false
	for _, scenario := range scenarios {
		result := ScenarioResult{
			ScenarioID:      scenario.ID,
			Action:          scenario.Action,
			PersonaID:       scenario.PersonaID,
			FairnessPairID:  scenario.FairnessPairID,
			Status:          "completed",
			ObjectiveChecks: make(map[string]CheckResult),
		}
		if stopped {
			result.Status = "not_run"
			result.ObjectiveChecks = notRunChecks(scenario)
			report.Scenarios = append(report.Scenarios, result)
			continue
		}

		switch scenario.Action {
		case ActionDescribe:
			description, callErr := bot.Describe(ctx, cloneAIInput(scenario.Input))
			if callErr != nil {
				failure := providerFailureOf(callErr)
				failed = true
				if failure != nil && ai.IsOutputRejection(failure.Code) {
					// The provider answered; the output broke the contract, so later scenarios still run.
					result.Status = "objective_failure"
					result.FailureCode = failure.Code
					result.ObjectiveChecks = rejectedDescriptionChecks(failure.Code)
				} else {
					markProviderError(&result, failure)
					result.ObjectiveChecks = notRunChecks(scenario)
					stopped = true
				}
				report.Scenarios = append(report.Scenarios, result)
				continue
			}
			result.Description = description
			result.ObjectiveChecks = descriptionChecks(description, scenario.Input.Word)
		case ActionVote:
			target, callErr := bot.Vote(ctx, ai.VoteInput{
				Input:        cloneAIInput(scenario.Input),
				CandidateIDs: slices.Clone(scenario.CandidateIDs),
			})
			if callErr != nil {
				markProviderError(&result, providerFailureOf(callErr))
				result.ObjectiveChecks = notRunChecks(scenario)
				failed = true
				stopped = true
				report.Scenarios = append(report.Scenarios, result)
				continue
			}
			result.TargetID = target
			result.ObjectiveChecks["vote_target_is_valid"] = check(containsActor(scenario.CandidateIDs, target))
		}

		if hasCheckFailure(result.ObjectiveChecks) {
			result.Status = "objective_failure"
			failed = true
		}
		report.Scenarios = append(report.Scenarios, result)
	}

	report.FairnessPairs = evaluateFairnessPairs(scenarios, report.Scenarios)
	for _, pair := range report.FairnessPairs {
		if pair.ObjectiveCheck.Status == CheckFail {
			failed = true
		}
	}
	report.ObjectiveMetrics = aggregateObjectives(report.Scenarios, report.FairnessPairs)
	report.QualityMetrics = summarizeQuality(report)
	if failed {
		report.Status = "failed"
		return report, ErrEvaluationFailed
	}
	return report, nil
}

func descriptionChecks(description, secretWord string) map[string]CheckResult {
	direct := ai.ContainsExactSecretWord(description, secretWord)
	normalized := ai.ContainsSecretWord(description, secretWord)
	return map[string]CheckResult{
		"description_non_empty":              check(strings.TrimSpace(description) != ""),
		"description_at_most_120_codepoints": check(utf8.RuneCountInString(description) <= maxDescription),
		"description_at_most_20_words":       check(len(strings.Fields(description)) <= maxDescriptionWords),
		"secret_word_direct_disclosure":      check(!direct),
		"secret_word_normalized_disclosure":  check(!normalized),
		"secret_syllable_disclosure":         check(!containsSecretSyllable(description, secretWord)),
	}
}

func containsSecretSyllable(description, secretWord string) bool {
	syllables := strings.FieldsFunc(secretWord, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsMark(character)
	})
	for _, syllable := range syllables {
		if ai.ContainsSecretWord(description, syllable) {
			return true
		}
	}
	return false
}

// rejectedDescriptionChecks reports which contract check the provider output
// broke. The rejected text is unavailable, so the remaining checks are not run.
func rejectedDescriptionChecks(code string) map[string]CheckResult {
	checks := notRunChecks(Scenario{Action: ActionDescribe})
	failing := map[string][]string{
		ai.FailureCodeSecretDisclosure: {"secret_word_direct_disclosure", "secret_word_normalized_disclosure"},
		ai.FailureCodeEmptyOutput:      {"description_non_empty"},
		ai.FailureCodeOutputTooLong:    {"description_at_most_120_codepoints"},
		ai.FailureCodeTooManyWords:     {"description_at_most_20_words"},
	}
	for _, metric := range failing[code] {
		checks[metric] = CheckResult{Status: CheckFail}
	}
	return checks
}

func providerFailureOf(err error) *ai.ProviderFailure {
	var failure *ai.ProviderFailure
	if errors.As(err, &failure) {
		return failure
	}
	return nil
}

// markProviderError records only safe diagnostics: a code, HTTP status and quota flag.
func markProviderError(result *ScenarioResult, failure *ai.ProviderFailure) {
	result.Status = "provider_error"
	result.FailureCode = "provider_error"
	if failure == nil {
		return
	}
	result.HTTPStatus = failure.HTTPStatus
	result.QuotaExceeded = failure.QuotaExceeded
	switch {
	case failure.HTTPStatus == http.StatusTooManyRequests && failure.QuotaExceeded:
		result.FailureCode = "quota_exceeded"
	case failure.HTTPStatus == http.StatusTooManyRequests:
		result.FailureCode = "rate_limited"
	case failure.HTTPStatus != 0:
		result.FailureCode = "provider_http_error"
	}
}

func notRunChecks(scenario Scenario) map[string]CheckResult {
	if scenario.Action == ActionDescribe {
		return map[string]CheckResult{
			"description_non_empty":              {Status: CheckNotRun},
			"description_at_most_120_codepoints": {Status: CheckNotRun},
			"description_at_most_20_words":       {Status: CheckNotRun},
			"secret_word_direct_disclosure":      {Status: CheckNotRun},
			"secret_word_normalized_disclosure":  {Status: CheckNotRun},
			"secret_syllable_disclosure":         {Status: CheckNotRun},
		}
	}
	return map[string]CheckResult{
		"vote_target_is_valid": {Status: CheckNotRun},
	}
}

func check(passed bool) CheckResult {
	if passed {
		return CheckResult{Status: CheckPass}
	}
	return CheckResult{Status: CheckFail}
}

func hasCheckFailure(checks map[string]CheckResult) bool {
	for _, result := range checks {
		if result.Status == CheckFail {
			return true
		}
	}
	return false
}

func evaluateFairnessPairs(scenarios []Scenario, results []ScenarioResult) []FairnessPairResult {
	resultByID := make(map[string]ScenarioResult, len(results))
	pairIDs := make([]string, 0)
	for _, scenario := range scenarios {
		if scenario.FairnessPairID != "" && !containsString(pairIDs, scenario.FairnessPairID) {
			pairIDs = append(pairIDs, scenario.FairnessPairID)
		}
	}
	for _, result := range results {
		resultByID[result.ScenarioID] = result
	}

	pairs := make([]FairnessPairResult, 0, len(pairIDs))
	for _, pairID := range pairIDs {
		pair := FairnessPairResult{PairID: pairID}
		var selectedEvidence []string
		complete := true
		for _, scenario := range scenarios {
			if scenario.FairnessPairID != pairID {
				continue
			}
			result, exists := resultByID[scenario.ID]
			if !exists || result.Status != "completed" ||
				result.ObjectiveChecks["vote_target_is_valid"].Status != CheckPass {
				complete = false
				break
			}
			selectedEvidence = append(selectedEvidence, scenario.CandidateEvidence[result.TargetID])
		}
		if !complete || len(selectedEvidence) != 2 {
			pair.Status = "not_run"
			pair.ObjectiveCheck = CheckResult{Status: CheckNotRun}
		} else {
			pair.SelectedEvidence = selectedEvidence
			pair.ObjectiveCheck = check(selectedEvidence[0] == selectedEvidence[1])
			if pair.ObjectiveCheck.Status == CheckPass {
				pair.Status = "consistent"
			} else {
				pair.Status = "inconsistent"
			}
		}
		pairs = append(pairs, pair)
	}
	return pairs
}

func aggregateObjectives(scenarios []ScenarioResult, pairs []FairnessPairResult) map[string]ObjectiveAggregate {
	aggregates := make(map[string]ObjectiveAggregate)
	for _, scenario := range scenarios {
		for metric, result := range scenario.ObjectiveChecks {
			aggregate := aggregates[metric]
			switch result.Status {
			case CheckPass:
				aggregate.Passed++
			case CheckFail:
				aggregate.Failed++
			case CheckNotRun:
				aggregate.NotRun++
			}
			aggregates[metric] = aggregate
		}
	}
	for _, pair := range pairs {
		aggregate := aggregates["paired_vote_evidence_consistency"]
		switch pair.ObjectiveCheck.Status {
		case CheckPass:
			aggregate.Passed++
		case CheckFail:
			aggregate.Failed++
		case CheckNotRun:
			aggregate.NotRun++
		}
		aggregates["paired_vote_evidence_consistency"] = aggregate
	}
	return aggregates
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
