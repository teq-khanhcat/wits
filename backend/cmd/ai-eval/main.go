package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/aieval"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: ai-eval run|score [flags]")
	}
	switch args[0] {
	case "run":
		ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		return runEvaluation(ctx, args[1:], stdout)
	case "score":
		return scoreReport(args[1:], stdout)
	default:
		return errors.New("usage: ai-eval run|score [flags]")
	}
}

func runEvaluation(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("ai-eval run", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	confirmLive := flags.Bool("confirm-live", false, "confirm that this run may call the selected live provider")
	outputPath := flags.String("output", "-", "report file path, or - for stdout")
	if err := flags.Parse(args); err != nil {
		return errors.New("invalid ai-eval run flags")
	}
	if flags.NArg() != 0 {
		return errors.New("ai-eval run does not accept positional arguments")
	}
	if !*confirmLive {
		return errors.New("refusing to call a live provider without --confirm-live")
	}
	providerName := strings.TrimSpace(os.Getenv("AI_PROVIDER"))
	model := strings.TrimSpace(os.Getenv("AI_MODEL"))
	if providerName != "gemini" {
		return errors.New("AI_PROVIDER must explicitly be gemini for an evaluation run")
	}
	if model == "" {
		return errors.New("AI_MODEL must explicitly select the model for an evaluation run")
	}
	bot, err := ai.NewBotFromEnv()
	if err != nil {
		return fmt.Errorf("configure AI provider: %w", err)
	}

	report, evaluationErr := aieval.Run(ctx, bot, providerName, model)
	if err := writeJSON(stdout, *outputPath, report); err != nil {
		return fmt.Errorf("write evaluation report: %w", err)
	}
	if evaluationErr != nil {
		return evaluationErr
	}
	return nil
}

func scoreReport(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("ai-eval score", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	reportPath := flags.String("report", "", "path to an evaluation report")
	scoresPath := flags.String("scores", "", "path to human rubric scores in JSON")
	outputPath := flags.String("output", "-", "scored report file path, or - for stdout")
	if err := flags.Parse(args); err != nil {
		return errors.New("invalid ai-eval score flags")
	}
	if flags.NArg() != 0 || *reportPath == "" || *scoresPath == "" {
		return errors.New("ai-eval score requires --report and --scores")
	}

	var report aieval.Report
	if err := readJSONFile(*reportPath, &report); err != nil {
		return fmt.Errorf("read evaluation report: %w", err)
	}
	var scores aieval.ScoreInput
	if err := readJSONFile(*scoresPath, &scores); err != nil {
		return fmt.Errorf("read rubric scores: %w", err)
	}
	if err := aieval.ScoreReport(&report, scores); err != nil {
		return err
	}
	return writeJSON(stdout, *outputPath, report)
}

func readJSONFile(path string, value any) error {
	file, err := os.Open(path)
	if err != nil {
		return errors.New("could not open input file")
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return errors.New("input file is not valid evaluation JSON")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("input file contains trailing data")
	}
	return nil
}

func writeJSON(stdout io.Writer, outputPath string, value any) error {
	var writer io.Writer = stdout
	var file *os.File
	if outputPath != "-" {
		opened, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return errors.New("could not create report file")
		}
		if err := opened.Chmod(0o600); err != nil {
			_ = opened.Close()
			return errors.New("could not restrict report file permissions")
		}
		file = opened
		writer = file
	}
	if file != nil {
		defer file.Close()
	}
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return errors.New("could not encode evaluation report")
	}
	return nil
}
