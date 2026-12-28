package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/aieval"
	"github.com/teq-khanhcat/wits/backend/internal/game"
)

func TestRunRequiresExplicitLiveConfirmation(t *testing.T) {
	t.Setenv("AI_PROVIDER", "gemini")
	t.Setenv("AI_MODEL", "gemini-test")
	t.Setenv("AI_API_KEY", "must-not-be-used")
	var output bytes.Buffer

	err := run(context.Background(), []string{"run"}, &output)
	if err == nil || !strings.Contains(err.Error(), "--confirm-live") || output.Len() != 0 {
		t.Fatalf("run() error/output = %v / %q; want opt-in refusal and no report", err, output.String())
	}
}

func TestRunRequiresExplicitGeminiModelWithoutCallingProvider(t *testing.T) {
	t.Setenv("AI_PROVIDER", "gemini")
	t.Setenv("AI_MODEL", "")
	t.Setenv("AI_API_KEY", "")
	var output bytes.Buffer

	err := run(context.Background(), []string{"run", "--confirm-live"}, &output)
	if err == nil || !strings.Contains(err.Error(), "AI_MODEL") || output.Len() != 0 {
		t.Fatalf("run() error/output = %v / %q; want explicit model requirement", err, output.String())
	}
}

func TestRunRejectsMissingKeyWithoutCallingProvider(t *testing.T) {
	t.Setenv("AI_PROVIDER", "gemini")
	t.Setenv("AI_MODEL", "gemini-test")
	t.Setenv("AI_API_KEY", "")
	var output bytes.Buffer

	err := run(context.Background(), []string{"run", "--confirm-live"}, &output)
	if err == nil || !strings.Contains(err.Error(), "AI_API_KEY") || output.Len() != 0 {
		t.Fatalf("run() error/output = %v / %q; want missing-key failure and no report", err, output.String())
	}
}

func TestRunRejectsFakeProviderInsteadOfFallingBack(t *testing.T) {
	t.Setenv("AI_PROVIDER", "fake")
	t.Setenv("AI_MODEL", "fake-model")
	t.Setenv("AI_API_KEY", "")
	var output bytes.Buffer

	err := run(context.Background(), []string{"run", "--confirm-live"}, &output)
	if err == nil || !strings.Contains(err.Error(), "AI_PROVIDER") || output.Len() != 0 {
		t.Fatalf("run() error/output = %v / %q; want explicit Gemini selection and no fake run", err, output.String())
	}
}

func TestScoreCommandWorksOffline(t *testing.T) {
	t.Setenv("AI_PROVIDER", "")
	t.Setenv("AI_API_KEY", "")
	report, err := aieval.Run(context.Background(), completedFake(), "gemini", "gemini-test")
	if err != nil {
		t.Fatal(err)
	}

	directory := t.TempDir()
	reportPath := filepath.Join(directory, "report.json")
	scoresPath := filepath.Join(directory, "scores.json")
	writeJSONFile(t, reportPath, report)
	writeJSONFile(t, scoresPath, aieval.ScoreInput{
		aieval.MetricClueNaturalness: {"description-ordinary": 4},
	})
	var output bytes.Buffer
	if err := run(context.Background(), []string{
		"score", "--report", reportPath, "--scores", scoresPath,
	}, &output); err != nil {
		t.Fatalf("score command error = %v", err)
	}

	var scored aieval.Report
	if err := json.Unmarshal(output.Bytes(), &scored); err != nil {
		t.Fatalf("score output is not JSON: %v", err)
	}
	metric := scored.QualityMetrics[aieval.MetricClueNaturalness]
	if metric.ScoreCount != 1 || metric.RequiredCount != 4 ||
		metric.Coverage == nil || *metric.Coverage != 0.25 ||
		scored.SubjectiveThresholdsGated {
		t.Fatalf("scored metric/gate = %+v / %t", metric, scored.SubjectiveThresholdsGated)
	}
}

func completedFake() *ai.Fake {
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

func writeJSONFile(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}
