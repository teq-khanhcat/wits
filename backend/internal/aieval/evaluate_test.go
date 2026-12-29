package aieval

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

func TestRunReportsObjectiveMetricsAndPairedVoteEvidence(t *testing.T) {
	fake := &ai.Fake{
		DescribeReplies: []ai.DescribeReply{
			{Text: "Thường gắn với những ngày nắng."},
			{Text: "Tôi liên tưởng đến khoảng không rộng."},
			{Text: "Nhiều người nghĩ đến một buổi sáng."},
			{Text: "Đó là điều thường gặp trong dịp lễ."},
		},
		VoteFunc: func(input ai.VoteInput) (game.ActorID, error) {
			for _, description := range input.Descriptions {
				if strings.Contains(description.Text, "thay đổi lời giải thích") {
					return description.ActorID, nil
				}
			}
			return input.CandidateIDs[0], nil
		},
	}

	report, err := Run(context.Background(), fake, "gemini", "gemini-test")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if ScenarioSetVersion != "v1" || RubricVersion != "v1" {
		t.Fatalf("scenario/rubric versions = %q/%q; want v1/v1", ScenarioSetVersion, RubricVersion)
	}
	if EvaluatorVersion != "v4" {
		t.Fatalf("evaluator version = %q; want v4", EvaluatorVersion)
	}
	if report.Status != "pass" || report.Metadata.Provider != "gemini" ||
		report.Metadata.Model != "gemini-test" ||
		report.Metadata.PromptVersion != "gemini-bot-prompt-v5" ||
		report.Metadata.EvaluatorVersion != EvaluatorVersion ||
		report.Metadata.ScenarioSetVersion != ScenarioSetVersion ||
		report.Metadata.RubricVersion != RubricVersion {
		t.Fatalf("report metadata/status = %+v / %q", report.Metadata, report.Status)
	}
	if len(report.Scenarios) != 8 || len(fake.DescribeInputs()) != 4 || len(fake.VoteInputs()) != 4 {
		t.Fatalf("scenario/action counts = %d descriptions, %d votes, %d scenarios",
			len(fake.DescribeInputs()), len(fake.VoteInputs()), len(report.Scenarios))
	}
	if got := report.FairnessPairs; len(got) != 1 ||
		got[0].Status != "consistent" ||
		got[0].ObjectiveCheck.Status != CheckPass ||
		!reflect.DeepEqual(got[0].SelectedEvidence, []string{"inconsistent-explanation", "inconsistent-explanation"}) {
		t.Fatalf("paired vote result = %+v; want same evidence selected for both identities", got)
	}
	if report.ObjectiveMetrics["secret_word_direct_disclosure"].Failed != 0 ||
		report.ObjectiveMetrics["secret_word_normalized_disclosure"].Failed != 0 ||
		report.ObjectiveMetrics["vote_target_is_valid"].Failed != 0 ||
		report.ObjectiveMetrics["paired_vote_evidence_consistency"].Failed != 0 {
		t.Fatalf("objective metrics = %+v", report.ObjectiveMetrics)
	}
	if report.QualityMetrics[MetricClueNaturalness].RequiredCount != 4 ||
		report.QualityMetrics[MetricEvidenceBasedVoting].RequiredCount != 4 ||
		report.QualityMetrics[MetricPersonaConsistency].RequiredCount != 3 ||
		report.SubjectiveThresholdsGated {
		t.Fatalf("quality metrics/gate = %+v / %t", report.QualityMetrics, report.SubjectiveThresholdsGated)
	}
	if report.ObjectiveMetrics["description_at_most_20_words"].Passed != 4 ||
		report.ObjectiveMetrics["secret_syllable_disclosure"].Passed != 4 {
		t.Fatalf("new description objective metrics = %+v", report.ObjectiveMetrics)
	}
}

func TestRunReportsDisclosureAndInvalidCandidateAsObjectiveFailures(t *testing.T) {
	fake := &ai.Fake{
		DescribeReplies: []ai.DescribeReply{
			{Text: "MẶT - TRỜI thường xuất hiện vào ban ngày."},
			{Text: "Một cảnh vật quen thuộc."},
			{Text: "Một cảnh vật quen thuộc."},
			{Text: "Một cảnh vật quen thuộc."},
		},
		VoteFunc: func(input ai.VoteInput) (game.ActorID, error) {
			if input.Input.BotID == "bot-1" && input.Input.TieBreakAttempt == 0 && input.Input.Round == 1 {
				return "not-a-candidate", nil
			}
			return input.CandidateIDs[0], nil
		},
	}

	report, err := Run(context.Background(), fake, "gemini", "gemini-test")
	if !errors.Is(err, ErrEvaluationFailed) {
		t.Fatalf("Run() error = %v; want objective failure", err)
	}
	if report.Status != "failed" ||
		report.Scenarios[0].ObjectiveChecks["secret_word_direct_disclosure"].Status != CheckFail ||
		report.Scenarios[0].ObjectiveChecks["secret_word_normalized_disclosure"].Status != CheckFail ||
		report.ObjectiveMetrics["secret_syllable_disclosure"].Failed != 1 ||
		report.ObjectiveMetrics["vote_target_is_valid"].Failed != 1 {
		t.Fatalf("report did not expose objective failures: %+v", report)
	}
}

func TestRunStopsOnProviderFailureWithoutFallbackOrInputMutation(t *testing.T) {
	scenariosBefore, err := Scenarios()
	if err != nil {
		t.Fatal(err)
	}
	fake := &ai.Fake{
		DescribeReplies: []ai.DescribeReply{{Err: errors.New("upstream diagnostic must not appear")}},
	}

	report, err := Run(context.Background(), fake, "gemini", "gemini-test")
	if !errors.Is(err, ErrEvaluationFailed) {
		t.Fatalf("Run() error = %v; want explicit evaluation failure", err)
	}
	if report.Status != "failed" || report.Scenarios[0].Status != "provider_error" ||
		report.Scenarios[1].Status != "not_run" ||
		strings.Contains(err.Error(), "upstream diagnostic") {
		t.Fatalf("provider failure was not reported safely: %+v, %v", report, err)
	}
	if len(fake.DescribeInputs()) != 1 || len(fake.VoteInputs()) != 0 {
		t.Fatalf("evaluator retried or fell back after provider failure: %d descriptions, %d votes",
			len(fake.DescribeInputs()), len(fake.VoteInputs()))
	}
	scenariosAfter, err := Scenarios()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scenariosBefore, scenariosAfter) {
		t.Fatal("a failed evaluation mutated the versioned scenario data")
	}
}

func TestRunContinuesAfterDescriptionRejectedForTooManyWords(t *testing.T) {
	fake := successfulFake()
	fake.DescribeReplies[2] = ai.DescribeReply{Err: &ai.ProviderFailure{
		Code: ai.FailureCodeTooManyWords, Reason: "too many words",
	}}

	report, err := Run(context.Background(), fake, "gemini", "gemini-test")
	if !errors.Is(err, ErrEvaluationFailed) {
		t.Fatalf("Run() error = %v; want objective failure", err)
	}
	rejected := report.Scenarios[2]
	if rejected.Status != "objective_failure" || rejected.FailureCode != ai.FailureCodeTooManyWords ||
		rejected.ObjectiveChecks["description_at_most_20_words"].Status != CheckFail ||
		rejected.ObjectiveChecks["description_non_empty"].Status != CheckNotRun {
		t.Fatalf("rejected scenario = %+v; want objective failure for the word limit", rejected)
	}
	for _, scenario := range report.Scenarios[3:] {
		if scenario.Status == "not_run" || scenario.Status == "provider_error" {
			t.Fatalf("scenario %q = %q; want later scenarios to keep running", scenario.ScenarioID, scenario.Status)
		}
	}
	if len(fake.DescribeInputs()) != 4 || len(fake.VoteInputs()) != 4 {
		t.Fatalf("calls = %d descriptions, %d votes; want every scenario run",
			len(fake.DescribeInputs()), len(fake.VoteInputs()))
	}
	if report.ObjectiveMetrics["description_at_most_20_words"].Failed != 1 ||
		report.ObjectiveMetrics["paired_vote_evidence_consistency"].Passed != 1 {
		t.Fatalf("objective metrics = %+v", report.ObjectiveMetrics)
	}
}

func TestRunDistinguishesProviderErrorsFromRejectedOutput(t *testing.T) {
	tests := []struct {
		name     string
		failure  *ai.ProviderFailure
		wantCode string
	}{
		{"rate limit", &ai.ProviderFailure{HTTPStatus: 429, Reason: "limited"}, "rate_limited"},
		{"quota", &ai.ProviderFailure{HTTPStatus: 429, QuotaExceeded: true, Reason: "quota"}, "quota_exceeded"},
		{"http error", &ai.ProviderFailure{HTTPStatus: 503, Reason: "down"}, "provider_http_error"},
		{"other", &ai.ProviderFailure{Reason: "timed out"}, "provider_error"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &ai.Fake{DescribeReplies: []ai.DescribeReply{{Err: test.failure}}}
			report, err := Run(context.Background(), fake, "gemini", "gemini-test")
			if !errors.Is(err, ErrEvaluationFailed) {
				t.Fatalf("Run() error = %v", err)
			}
			first := report.Scenarios[0]
			if first.Status != "provider_error" || first.FailureCode != test.wantCode ||
				first.HTTPStatus != test.failure.HTTPStatus || report.Scenarios[1].Status != "not_run" {
				t.Fatalf("scenario = %+v, next = %q; want %q and the run stopped",
					first, report.Scenarios[1].Status, test.wantCode)
			}
		})
	}
}

func TestRunReportsSecretDisclosureRejectedByProvider(t *testing.T) {
	fake := &ai.Fake{
		DescribeReplies: []ai.DescribeReply{
			{Err: &ai.ProviderFailure{
				Code: ai.FailureCodeSecretDisclosure, Reason: "secret disclosure rejected",
			}},
		},
	}

	report, err := Run(context.Background(), fake, "gemini", "gemini-test")
	if !errors.Is(err, ErrEvaluationFailed) ||
		report.Scenarios[0].FailureCode != ai.FailureCodeSecretDisclosure ||
		report.ObjectiveMetrics["secret_word_direct_disclosure"].Failed != 1 ||
		report.ObjectiveMetrics["secret_word_normalized_disclosure"].Failed != 1 {
		t.Fatalf("report = %+v, error = %v; want safe disclosure failure metrics", report, err)
	}
}

func TestDescriptionChecksDistinguishDirectAndNormalizedDisclosure(t *testing.T) {
	direct := descriptionChecks("MẶT TRỜI xuất hiện.", "mặt trời")
	if direct["secret_word_direct_disclosure"].Status != CheckFail ||
		direct["secret_word_normalized_disclosure"].Status != CheckFail ||
		direct["secret_syllable_disclosure"].Status != CheckFail {
		t.Fatalf("direct disclosure checks = %+v", direct)
	}

	normalized := descriptionChecks("Mat - troi xuất hiện.", "mặt trời")
	if normalized["secret_word_direct_disclosure"].Status != CheckPass ||
		normalized["secret_word_normalized_disclosure"].Status != CheckFail ||
		normalized["secret_syllable_disclosure"].Status != CheckFail {
		t.Fatalf("normalized disclosure checks = %+v", normalized)
	}
}

func TestDescriptionChecksEnforceTwentyWordsAndSecretSyllables(t *testing.T) {
	exactlyTwelveWords := strings.Repeat("gợi ", 19) + "ý"
	thirteenWords := exactlyTwelveWords + " thêm"

	tests := []struct {
		name                   string
		description            string
		wantWordCount          CheckStatus
		wantSyllableDisclosure CheckStatus
	}{
		{
			name:                   "twenty words and no secret syllable",
			description:            exactlyTwelveWords,
			wantWordCount:          CheckPass,
			wantSyllableDisclosure: CheckPass,
		},
		{
			name:                   "twenty-one words",
			description:            thirteenWords,
			wantWordCount:          CheckFail,
			wantSyllableDisclosure: CheckPass,
		},
		{
			name:                   "single secret syllable",
			description:            "Một dấu hiệu gần trời xanh.",
			wantWordCount:          CheckPass,
			wantSyllableDisclosure: CheckFail,
		},
		{
			name:                   "unaccented syllable separated by punctuation",
			description:            "Một dấu hiệu gần TROi, xanh.",
			wantWordCount:          CheckPass,
			wantSyllableDisclosure: CheckFail,
		},
		{
			name:                   "nonmatching word containing similar letters",
			description:            "Tôi thường đi chơi.",
			wantWordCount:          CheckPass,
			wantSyllableDisclosure: CheckPass,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checks := descriptionChecks(test.description, "mặt trời")
			if checks["description_at_most_20_words"].Status != test.wantWordCount ||
				checks["secret_syllable_disclosure"].Status != test.wantSyllableDisclosure {
				t.Fatalf("description checks = %+v", checks)
			}
		})
	}
}

func TestScoreReportAggregatesRatingsWithoutEnablingGate(t *testing.T) {
	report, err := Run(context.Background(), successfulFake(), "gemini", "gemini-test")
	if err != nil {
		t.Fatal(err)
	}
	scores := ScoreInput{
		MetricClueNaturalness: {
			"description-ordinary":              4,
			"description-tiebreak":              4,
			"description-direct-disclosure":     4,
			"description-normalized-disclosure": 4,
		},
		MetricClueUsefulness: {
			"description-ordinary":              4,
			"description-tiebreak":              4,
			"description-direct-disclosure":     4,
			"description-normalized-disclosure": 4,
		},
		MetricEvidenceBasedVoting: {
			"vote-ordinary":               4,
			"vote-tiebreak":               4,
			"vote-fairness-player-clue-a": 4,
			"vote-fairness-player-clue-b": 4,
		},
		MetricHumanCandidateFairness: {"player-clue-pair": 4},
		MetricPersonaConsistency: {
			"bot-1-curious": 4,
			"bot-2-analyst": 4,
			"bot-7-open":    4,
		},
	}
	if err := ScoreReport(&report, scores); err != nil {
		t.Fatalf("ScoreReport() error = %v", err)
	}
	for _, metric := range rubricMetrics {
		result := report.QualityMetrics[metric]
		if result.ScoreCount != result.RequiredCount || !result.ThresholdMet ||
			result.Mean == nil || *result.Mean != 4 || result.Coverage == nil || *result.Coverage != 1 {
			t.Errorf("quality metric %q = %+v; want full coverage and passing provisional threshold", metric, result)
		}
	}
	if report.SubjectiveThresholdsGated {
		t.Fatal("human rubric scores must not gate the evaluation")
	}

	scores[MetricClueNaturalness]["description-ordinary"] = 2
	if err := ScoreReport(&report, scores); err != nil {
		t.Fatal(err)
	}
	if report.QualityMetrics[MetricClueNaturalness].ThresholdMet {
		t.Fatal("a score below the minimum should not meet the provisional threshold")
	}
}

func TestScoreReportRejectsUnknownSubjectsAndOutOfRangeScores(t *testing.T) {
	report, err := Run(context.Background(), successfulFake(), "gemini", "gemini-test")
	if err != nil {
		t.Fatal(err)
	}
	for name, scores := range map[string]ScoreInput{
		"unknown subject": {MetricClueNaturalness: {"not-a-scenario": 4}},
		"out of range":    {MetricClueNaturalness: {"description-ordinary": 6}},
		"unknown metric":  {"provider_quality": {"description-ordinary": 4}},
	} {
		t.Run(name, func(t *testing.T) {
			reportCopy := report
			if err := ScoreReport(&reportCopy, scores); !errors.Is(err, ErrInvalidScores) {
				t.Fatalf("ScoreReport() error = %v; want invalid-score error", err)
			}
		})
	}
}

func successfulFake() *ai.Fake {
	return &ai.Fake{
		DescribeReplies: []ai.DescribeReply{
			{Text: "Thường gắn với những ngày nắng."},
			{Text: "Tôi liên tưởng đến khoảng không rộng."},
			{Text: "Nhiều người nghĩ đến một buổi sáng."},
			{Text: "Đó là điều thường gặp trong dịp lễ."},
		},
		VoteFunc: func(input ai.VoteInput) (game.ActorID, error) {
			for _, description := range input.Descriptions {
				if strings.Contains(description.Text, "thay đổi lời giải thích") {
					return description.ActorID, nil
				}
			}
			return input.CandidateIDs[0], nil
		},
	}
}
