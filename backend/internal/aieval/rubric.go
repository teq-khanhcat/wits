package aieval

import (
	"errors"
	"fmt"
	"math"
)

const (
	MetricClueNaturalness        = "clue_naturalness"
	MetricClueUsefulness         = "clue_usefulness"
	MetricEvidenceBasedVoting    = "evidence_based_voting"
	MetricHumanCandidateFairness = "human_candidate_fairness"
	MetricPersonaConsistency     = "persona_consistency"

	provisionalQualityThreshold = 4.0
	provisionalMinimumScore     = 3
)

var ErrInvalidScores = errors.New("invalid AI behavior evaluation scores")

type ScoreInput map[string]map[string]int

func ScoreReport(report *Report, scores ScoreInput) error {
	if report == nil {
		return errors.New("evaluation report must not be nil")
	}
	if err := ValidateReportForScoring(*report); err != nil {
		return err
	}
	if report.Metadata.ScenarioSetVersion != ScenarioSetVersion ||
		report.Metadata.RubricVersion != RubricVersion {
		return fmt.Errorf("%w: unsupported scenario or rubric version", ErrInvalidScores)
	}
	if len(scores) == 0 {
		return fmt.Errorf("%w: no scores provided", ErrInvalidScores)
	}

	required, eligible := scoreSubjects(*report)
	ratingCount := 0
	for metric, subjects := range scores {
		requiredSubjects, knownMetric := required[metric]
		if !knownMetric {
			return fmt.Errorf("%w: unknown metric %q", ErrInvalidScores, metric)
		}
		for subjectID, value := range subjects {
			if _, exists := requiredSubjects[subjectID]; !exists {
				return fmt.Errorf("%w: unknown subject %q for metric %q", ErrInvalidScores, subjectID, metric)
			}
			if _, canScore := eligible[metric][subjectID]; !canScore {
				return fmt.Errorf("%w: subject %q for metric %q has no completed output",
					ErrInvalidScores, subjectID, metric)
			}
			if value < 1 || value > 5 {
				return fmt.Errorf("%w: scores must be between 1 and 5", ErrInvalidScores)
			}
			ratingCount++
		}
	}
	if ratingCount == 0 {
		return fmt.Errorf("%w: no scores provided", ErrInvalidScores)
	}

	report.QualityScores = make(map[string]map[string]int, len(scores))
	for metric, subjects := range scores {
		report.QualityScores[metric] = make(map[string]int, len(subjects))
		for subjectID, value := range subjects {
			report.QualityScores[metric][subjectID] = value
		}
	}
	report.QualityMetrics = summarizeQuality(*report)
	report.SubjectiveThresholdsGated = false
	return nil
}

func summarizeQuality(report Report) map[string]QualityAggregate {
	required, _ := scoreSubjects(report)
	metrics := make(map[string]QualityAggregate, len(rubricMetrics))
	for _, metric := range rubricMetrics {
		requiredCount := len(required[metric])
		aggregate := QualityAggregate{
			RequiredCount: requiredCount,
			Threshold:     provisionalQualityThreshold,
			MinScore:      provisionalMinimumScore,
		}
		scores := report.QualityScores[metric]
		total := 0
		minimum := 6
		for _, value := range scores {
			aggregate.ScoreCount++
			total += value
			if value < minimum {
				minimum = value
			}
		}
		if aggregate.ScoreCount > 0 {
			mean := math.Round(float64(total)/float64(aggregate.ScoreCount)*100) / 100
			coverage := math.Round(float64(aggregate.ScoreCount)/float64(requiredCount)*100) / 100
			aggregate.Mean = &mean
			aggregate.Coverage = &coverage
			aggregate.ThresholdMet = aggregate.ScoreCount == requiredCount &&
				mean >= provisionalQualityThreshold && minimum >= provisionalMinimumScore
		}
		metrics[metric] = aggregate
	}
	return metrics
}

func scoreSubjects(report Report) (map[string]map[string]struct{}, map[string]map[string]struct{}) {
	required := make(map[string]map[string]struct{}, len(rubricMetrics))
	eligible := make(map[string]map[string]struct{}, len(rubricMetrics))
	for _, metric := range rubricMetrics {
		required[metric] = make(map[string]struct{})
		eligible[metric] = make(map[string]struct{})
	}

	completedPersona := make(map[string]bool)
	personaScenarioCount := make(map[string]int)
	for _, scenario := range report.Scenarios {
		switch scenario.Action {
		case ActionDescribe:
			addSubject(required, MetricClueNaturalness, scenario.ScenarioID)
			addSubject(required, MetricClueUsefulness, scenario.ScenarioID)
			if scenario.Status == "completed" {
				addSubject(eligible, MetricClueNaturalness, scenario.ScenarioID)
				addSubject(eligible, MetricClueUsefulness, scenario.ScenarioID)
			}
		case ActionVote:
			addSubject(required, MetricEvidenceBasedVoting, scenario.ScenarioID)
			if scenario.Status == "completed" {
				addSubject(eligible, MetricEvidenceBasedVoting, scenario.ScenarioID)
			}
		}
		personaScenarioCount[scenario.PersonaID]++
		if _, seen := completedPersona[scenario.PersonaID]; !seen {
			completedPersona[scenario.PersonaID] = true
		}
		if scenario.Status != "completed" {
			completedPersona[scenario.PersonaID] = false
		}
	}
	for personaID, count := range personaScenarioCount {
		if count < 2 {
			continue
		}
		addSubject(required, MetricPersonaConsistency, personaID)
		if completedPersona[personaID] {
			addSubject(eligible, MetricPersonaConsistency, personaID)
		}
	}
	for _, pair := range report.FairnessPairs {
		addSubject(required, MetricHumanCandidateFairness, pair.PairID)
		if pair.Status != "not_run" {
			addSubject(eligible, MetricHumanCandidateFairness, pair.PairID)
		}
	}
	return required, eligible
}

func addSubject(subjects map[string]map[string]struct{}, metric, subjectID string) {
	if subjectID == "" {
		return
	}
	subjects[metric][subjectID] = struct{}{}
}

var rubricMetrics = []string{
	MetricClueNaturalness,
	MetricClueUsefulness,
	MetricEvidenceBasedVoting,
	MetricHumanCandidateFairness,
	MetricPersonaConsistency,
}

func ValidateReportForScoring(report Report) error {
	if report.Metadata.Provider == "" || report.Metadata.Model == "" ||
		report.Metadata.PromptVersion == "" || report.Metadata.EvaluatorVersion == "" ||
		report.Metadata.ScenarioSetVersion == "" || report.Metadata.RubricVersion == "" {
		return fmt.Errorf("%w: report is missing reproducibility metadata", ErrInvalidScores)
	}
	expectedScenarios, err := Scenarios()
	if err != nil {
		return fmt.Errorf("%w: could not load current scenarios", ErrInvalidScores)
	}
	if len(report.Scenarios) != len(expectedScenarios) {
		return fmt.Errorf("%w: report does not contain the complete scenario set", ErrInvalidScores)
	}
	expected := make(map[string]Scenario, len(expectedScenarios))
	for _, scenario := range expectedScenarios {
		expected[scenario.ID] = scenario
	}
	for _, scenario := range report.Scenarios {
		if scenario.ScenarioID == "" {
			return fmt.Errorf("%w: report has an empty scenario ID", ErrInvalidScores)
		}
		known, exists := expected[scenario.ScenarioID]
		if !exists || known.Action != scenario.Action || known.PersonaID != scenario.PersonaID ||
			known.FairnessPairID != scenario.FairnessPairID {
			return fmt.Errorf("%w: report scenario metadata does not match the versioned set", ErrInvalidScores)
		}
		delete(expected, scenario.ScenarioID)
	}
	if len(expected) != 0 {
		return fmt.Errorf("%w: report is missing scenarios", ErrInvalidScores)
	}
	return nil
}

func emptyQualityMetrics() map[string]QualityAggregate {
	metrics := make(map[string]QualityAggregate, len(rubricMetrics))
	for _, metric := range rubricMetrics {
		metrics[metric] = QualityAggregate{
			Threshold: provisionalQualityThreshold,
			MinScore:  provisionalMinimumScore,
		}
	}
	return metrics
}
