package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/teq-khanhcat/wits/backend/internal/game"
	"golang.org/x/text/unicode/norm"
)

const (
	defaultGeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"
	geminiRequestTimeout = 20 * time.Second
	geminiMaxAttempts    = 2
	geminiRetryDelay     = time.Second
	geminiMaxRetryDelay  = 30 * time.Second
	geminiMaxConcurrency = 2
	maxGeminiResponse    = 1 << 20
	maxDescriptionRunes  = 120
)

// Gemini calls the Gemini generateContent API from the server.
type Gemini struct {
	apiKey   string
	model    string
	endpoint string
	client   *http.Client
	requests chan struct{}
}

var _ Bot = (*Gemini)(nil)

// NewGemini creates a Gemini provider. The API key is sent only in the
// x-goog-api-key header and is never included in request URLs or errors.
func NewGemini(apiKey, model, baseURL string) (*Gemini, error) {
	return newGemini(apiKey, model, baseURL, geminiRequestTimeout)
}

func newGemini(apiKey, model, baseURL string, timeout time.Duration) (*Gemini, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, errors.New("AI_API_KEY is required when AI_PROVIDER=gemini")
	}
	model = strings.TrimSpace(model)
	if model == "" {
		model = defaultModel
	}
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		baseURL = defaultGeminiBaseURL
	}
	parsedBaseURL, err := url.Parse(baseURL)
	if err != nil ||
		(parsedBaseURL.Scheme != "https" && parsedBaseURL.Scheme != "http") ||
		parsedBaseURL.Host == "" ||
		parsedBaseURL.User != nil ||
		parsedBaseURL.RawQuery != "" ||
		parsedBaseURL.Fragment != "" {
		return nil, errors.New("AI_BASE_URL must be an HTTP or HTTPS URL without credentials, query, or fragment")
	}
	if timeout <= 0 {
		return nil, errors.New("Gemini request timeout must be positive")
	}

	endpoint := strings.TrimRight(baseURL, "/") +
		"/models/" + url.PathEscape(model) + ":generateContent"
	return &Gemini{
		apiKey:   apiKey,
		model:    model,
		endpoint: endpoint,
		client:   &http.Client{Timeout: timeout},
		requests: make(chan struct{}, geminiMaxConcurrency),
	}, nil
}

func (provider *Gemini) Describe(ctx context.Context, input Input) (string, error) {
	systemPrompt := fmt.Sprintf(
		"You are a player in a social deduction game. Speak in Vietnamese. "+
			"Use this consistent voice: %s. Use this reasoning direction: %s. "+
			"Give one short, natural clue about your own word without stating or spelling it. "+
			"Return only JSON with one string field named description.",
		input.Persona.Voice,
		input.Persona.Reasoning,
	)
	prompt, err := marshalPrompt(geminiPrompt{
		BotID:           input.BotID,
		Word:            input.Word,
		Players:         input.Players,
		Round:           input.Round,
		TieBreakAttempt: input.TieBreakAttempt,
		TiedActorIDs:    input.TiedActorIDs,
		Descriptions:    input.Descriptions,
		VoteHistory:     input.VoteHistory,
	})
	if err != nil {
		return "", err
	}

	response, err := provider.generate(ctx, systemPrompt, prompt, descriptionSchema)
	if err != nil {
		return "", err
	}
	var output struct {
		Description string `json:"description"`
	}
	if err := decodeOutput(response, &output); err != nil {
		return "", err
	}
	output.Description = strings.TrimSpace(output.Description)
	if output.Description == "" {
		return "", providerFailure("Gemini returned an empty description")
	}
	if utf8.RuneCountInString(output.Description) > maxDescriptionRunes {
		return "", providerFailure("Gemini returned an excessively long description")
	}
	if containsSecretWord(output.Description, input.Word) {
		return "", providerFailure("Gemini description contains the bot's secret word")
	}
	return output.Description, nil
}

func (provider *Gemini) Vote(ctx context.Context, input VoteInput) (game.ActorID, error) {
	systemPrompt := fmt.Sprintf(
		"You are a player in a social deduction game. Speak and reason consistently "+
			"with this persona. Voice: %s. Reasoning direction: %s. "+
			"Choose exactly one target_id from candidate_ids using only the supplied public history. "+
			"Evaluate every candidate, including the human player, using the same evidence. "+
			"Do not protect the human player or prefer a bot solely because of identity. "+
			"Return only JSON with one string field named target_id.",
		input.Persona.Voice,
		input.Persona.Reasoning,
	)
	prompt, err := marshalPrompt(geminiPrompt{
		BotID:           input.BotID,
		Word:            input.Word,
		Players:         input.Players,
		Round:           input.Round,
		TieBreakAttempt: input.TieBreakAttempt,
		TiedActorIDs:    input.TiedActorIDs,
		Descriptions:    input.Descriptions,
		VoteHistory:     input.VoteHistory,
		CandidateIDs:    input.CandidateIDs,
	})
	if err != nil {
		return "", err
	}

	schema := voteSchema(input.CandidateIDs)
	for attempt := 1; attempt <= geminiMaxAttempts; attempt++ {
		response, err := provider.generate(ctx, systemPrompt, prompt, schema)
		if err != nil {
			return "", err
		}
		var output struct {
			TargetID game.ActorID `json:"target_id"`
		}
		if err := decodeOutput(response, &output); err != nil {
			return "", err
		}
		if slices.Contains(input.CandidateIDs, output.TargetID) {
			return output.TargetID, nil
		}
	}
	return "", providerFailure("Gemini selected an invalid vote target")
}

type geminiPrompt struct {
	BotID           game.ActorID             `json:"bot_id"`
	Word            string                   `json:"own_word"`
	Players         []Player                 `json:"players"`
	Round           int                      `json:"round"`
	TieBreakAttempt game.TieBreakAttempt     `json:"tie_break_attempt"`
	TiedActorIDs    []game.ActorID           `json:"tied_actor_ids"`
	Descriptions    []game.Description       `json:"descriptions"`
	VoteHistory     []game.ResolvedVoteRound `json:"vote_history"`
	CandidateIDs    []game.ActorID           `json:"candidate_ids,omitempty"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiSchema struct {
	Type       string                  `json:"type"`
	Format     string                  `json:"format,omitempty"`
	Enum       []string                `json:"enum,omitempty"`
	Properties map[string]geminiSchema `json:"properties,omitempty"`
	Required   []string                `json:"required,omitempty"`
}

type geminiGenerationConfig struct {
	ResponseMIMEType string       `json:"responseMimeType"`
	ResponseSchema   geminiSchema `json:"responseSchema"`
}

type geminiRequest struct {
	SystemInstruction geminiContent          `json:"systemInstruction"`
	Contents          []geminiContent        `json:"contents"`
	GenerationConfig  geminiGenerationConfig `json:"generationConfig"`
}

type geminiResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
}

var descriptionSchema = geminiSchema{
	Type: "OBJECT",
	Properties: map[string]geminiSchema{
		"description": {Type: "STRING"},
	},
	Required: []string{"description"},
}

func voteSchema(candidateIDs []game.ActorID) geminiSchema {
	allowed := make([]string, len(candidateIDs))
	for index, candidateID := range candidateIDs {
		allowed[index] = string(candidateID)
	}
	return geminiSchema{
		Type: "OBJECT",
		Properties: map[string]geminiSchema{
			"target_id": {Type: "STRING", Format: "enum", Enum: allowed},
		},
		Required: []string{"target_id"},
	}
}

func marshalPrompt(prompt geminiPrompt) (string, error) {
	encoded, err := json.Marshal(prompt)
	if err != nil {
		return "", providerFailure("could not encode Gemini prompt")
	}
	return string(encoded), nil
}

func (provider *Gemini) generate(
	ctx context.Context,
	systemPrompt string,
	userPrompt string,
	schema geminiSchema,
) (string, error) {
	payload := geminiRequest{
		SystemInstruction: geminiContent{Parts: []geminiPart{{Text: systemPrompt}}},
		Contents:          []geminiContent{{Role: "user", Parts: []geminiPart{{Text: userPrompt}}}},
		GenerationConfig: geminiGenerationConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   schema,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", providerFailure("could not encode Gemini request")
	}
	for attempt := 1; attempt <= geminiMaxAttempts; attempt++ {
		request, err := http.NewRequestWithContext(
			ctx,
			http.MethodPost,
			provider.endpoint,
			bytes.NewReader(body),
		)
		if err != nil {
			return "", providerFailure("could not create Gemini request")
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("x-goog-api-key", provider.apiKey)

		response, err := provider.do(ctx, request)
		if err != nil {
			if ctx.Err() != nil {
				return "", providerFailure("Gemini request was interrupted")
			}
			if attempt == geminiMaxAttempts {
				if errors.Is(err, context.DeadlineExceeded) {
					return "", providerFailure("Gemini request timed out")
				}
				return "", providerFailure("Gemini request failed")
			}
			if err := waitGeminiRetry(ctx, geminiRetryDelay); err != nil {
				return "", providerFailure("Gemini retry was interrupted")
			}
			continue
		}
		if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
			failure := providerStatusFailure(response.StatusCode)
			delay, shouldRetry := geminiRetryDelayFor(
				response.Header.Get("Retry-After"),
			)
			_ = response.Body.Close()
			if !failure.Retryable || attempt == geminiMaxAttempts || !shouldRetry {
				return "", failure
			}
			if err := waitGeminiRetry(ctx, delay); err != nil {
				return "", providerFailure("Gemini retry was interrupted")
			}
			continue
		}

		responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxGeminiResponse))
		_ = response.Body.Close()
		if err != nil {
			if ctx.Err() != nil {
				return "", providerFailure("Gemini response read was interrupted")
			}
			if attempt == geminiMaxAttempts {
				return "", providerFailure("could not read Gemini response")
			}
			if err := waitGeminiRetry(ctx, geminiRetryDelay); err != nil {
				return "", providerFailure("Gemini retry was interrupted")
			}
			continue
		}
		var decoded geminiResponse
		if err := json.Unmarshal(responseBody, &decoded); err != nil {
			return "", providerFailure("Gemini returned a malformed response")
		}
		if len(decoded.Candidates) == 0 {
			return "", providerFailure("Gemini returned no candidates")
		}
		var parts []string
		for _, part := range decoded.Candidates[0].Content.Parts {
			if strings.TrimSpace(part.Text) != "" {
				parts = append(parts, part.Text)
			}
		}
		if len(parts) == 0 {
			return "", providerFailure("Gemini returned empty output")
		}
		return strings.Join(parts, "\n"), nil
	}
	return "", providerFailure("Gemini request failed")
}

func (provider *Gemini) do(ctx context.Context, request *http.Request) (*http.Response, error) {
	select {
	case provider.requests <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	response, err := provider.client.Do(request)
	if err != nil {
		<-provider.requests
		return nil, err
	}
	response.Body = &concurrencyLimitedBody{
		ReadCloser: response.Body,
		release:    func() { <-provider.requests },
	}
	return response, nil
}

type concurrencyLimitedBody struct {
	io.ReadCloser
	release func()
	once    sync.Once
}

func (body *concurrencyLimitedBody) Close() error {
	defer body.once.Do(body.release)
	return body.ReadCloser.Close()
}

func decodeOutput(text string, output any) error {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(output); err != nil {
		return providerFailure("Gemini returned unparseable JSON output")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return providerFailure("Gemini returned unparseable JSON output")
	}
	return nil
}

func containsSecretWord(description, word string) bool {
	normalizedDescription := normalizeWords(description)
	normalizedWord := normalizeWords(word)
	if normalizedWord == "" {
		return false
	}
	return strings.Contains(" "+normalizedDescription+" ", " "+normalizedWord+" ")
}

func normalizeWords(value string) string {
	var normalized strings.Builder
	pendingSpace := false
	for _, character := range norm.NFD.String(strings.ToLower(value)) {
		if unicode.Is(unicode.Mn, character) {
			continue
		}
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			if pendingSpace && normalized.Len() > 0 {
				normalized.WriteByte(' ')
			}
			normalized.WriteRune(character)
			pendingSpace = false
			continue
		}
		pendingSpace = true
	}
	return normalized.String()
}

func providerFailure(message string) error {
	return &ProviderFailure{Reason: message}
}

func providerStatusFailure(statusCode int) *ProviderFailure {
	return &ProviderFailure{
		Reason:     "Gemini returned an unsuccessful response",
		HTTPStatus: statusCode,
		Retryable: statusCode == http.StatusTooManyRequests ||
			statusCode >= http.StatusInternalServerError && statusCode < 600,
	}
}

func geminiRetryDelayFor(retryAfter string) (time.Duration, bool) {
	retryAfter = strings.TrimSpace(retryAfter)
	if retryAfter == "" {
		return geminiRetryDelay, true
	}
	if seconds, err := strconv.ParseInt(retryAfter, 10, 64); err == nil {
		if seconds < 0 || seconds > int64(geminiMaxRetryDelay/time.Second) {
			return 0, false
		}
		return time.Duration(seconds) * time.Second, true
	}
	retryAt, err := http.ParseTime(retryAfter)
	if err != nil {
		return geminiRetryDelay, true
	}
	delay := time.Until(retryAt)
	if delay < 0 {
		delay = 0
	}
	if delay > geminiMaxRetryDelay {
		return 0, false
	}
	return delay, true
}

func waitGeminiRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
