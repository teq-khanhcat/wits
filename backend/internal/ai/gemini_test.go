package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/teq-khanhcat/wits/backend/internal/game"
)

func TestGeminiDescribeUsesOnlyOwnWordAndPublicHistory(t *testing.T) {
	const apiKey = "test-api-key"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assertGeminiRequest(t, request, apiKey)
		payload := decodeGeminiRequest(t, request)
		if request.URL.Path != "/models/gemini-3.5-flash-lite:generateContent" {
			t.Errorf("request path = %q; want Gemini generateContent endpoint", request.URL.Path)
		}
		systemPrompt := ""
		if len(payload.SystemInstruction.Parts) == 1 {
			systemPrompt = payload.SystemInstruction.Parts[0].Text
		}
		if systemPrompt == "" || !strings.Contains(systemPrompt, "thân thiện") {
			t.Errorf("system instruction = %+v; want fixed persona", payload.SystemInstruction)
		}
		for _, want := range []string{
			"Output only a clue about your own word",
			"Never mention or comment on other players or their clues",
			"Write Vietnamese with full diacritics",
			"Describe exactly one trait in at most 20 whitespace-separated words",
			"Do not write a dictionary definition",
			"Avoid the most famous or defining trait of the word, and avoid synonyms or near-synonyms",
			"Do not use any syllable of your secret word",
		} {
			if !strings.Contains(systemPrompt, want) {
				t.Errorf("system instruction does not contain %q: %s", want, systemPrompt)
			}
		}
		userPrompt := payload.Contents[0].Parts[0].Text
		for _, want := range []string{"mặt trời", "actor-2", "đi biển"} {
			if !strings.Contains(userPrompt, want) {
				t.Errorf("prompt does not contain public/own value %q: %s", want, userPrompt)
			}
		}
		for _, forbidden := range []string{"secret-other-word", "role", "spy", "full-game-state"} {
			if strings.Contains(strings.ToLower(userPrompt), forbidden) {
				t.Errorf("prompt contains forbidden value %q: %s", forbidden, userPrompt)
			}
		}
		if payload.GenerationConfig.ResponseMIMEType != "application/json" ||
			payload.GenerationConfig.ResponseSchema.Properties["description"].Type != "STRING" {
			t.Errorf("generation config = %+v; want structured description JSON", payload.GenerationConfig)
		}
		writeGeminiResponse(writer, `{"description":"Thường xuất hiện vào ban ngày."}`)
	}))
	defer server.Close()

	provider := mustTestGemini(t, apiKey, server.URL, time.Second)
	description, err := provider.Describe(context.Background(), Input{
		BotID: "bot-1",
		Persona: Persona{
			Voice:     "thân thiện",
			Reasoning: "liên tưởng đến công dụng",
		},
		Word:         "mặt trời",
		Players:      []Player{{ID: "bot-1", Name: "Bot 1", Alive: true}, {ID: "actor-2", Name: "Bot 2", Alive: true}},
		Round:        1,
		Descriptions: []game.Description{{ActorID: "actor-2", Text: "đi biển", Round: 1}},
		VoteHistory:  []game.ResolvedVoteRound{{Votes: []game.Vote{{VoterID: "actor-2", TargetID: "bot-1"}}}},
	})
	if err != nil || description != "Thường xuất hiện vào ban ngày." {
		t.Fatalf("Describe() = %q, %v", description, err)
	}
}

func TestGeminiDescribeRejectsSecretWord(t *testing.T) {
	for _, descriptionText := range []string{
		"Trời sáng và mặt trời chiếu sáng.",
		"MẶT - TRỜI xuất hiện vào ban ngày.",
		"Mat troi thường xuất hiện vào ban ngày.",
	} {
		t.Run(descriptionText, func(t *testing.T) {
			server := geminiServerWithText(t, `{"description":`+strconv.Quote(descriptionText)+`}`, nil)
			defer server.Close()
			provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

			description, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
			if description != "" || !errors.Is(err, ErrProvider) {
				t.Fatalf("Describe() = %q, %v; want empty description and provider error", description, err)
			}
			var failure *ProviderFailure
			if !errors.As(err, &failure) || failure.Code != FailureCodeSecretDisclosure {
				t.Fatalf("Describe() error = %v; want safe secret-disclosure failure code", err)
			}
			if strings.Contains(err.Error(), "mặt trời") {
				t.Fatalf("error reveals secret word: %v", err)
			}
		})
	}
}

func TestGeminiRejectsLongDescription(t *testing.T) {
	longDescription, err := json.Marshal(map[string]string{
		"description": strings.Repeat("a", maxDescriptionRunes+1),
	})
	if err != nil {
		t.Fatal(err)
	}
	server := geminiServerWithText(t, string(longDescription), nil)
	defer server.Close()
	provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

	description, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
	var failure *ProviderFailure
	if description != "" || !errors.Is(err, ErrProvider) ||
		!errors.As(err, &failure) || failure.Code != FailureCodeOutputTooLong {
		t.Fatalf("Describe() = %q, %v; want %q rejection", description, err, FailureCodeOutputTooLong)
	}
}

func TestGeminiDescribeEnforcesTwentyWords(t *testing.T) {
	twentyWords := strings.Repeat("gợi ", 19) + "ý"
	tests := []struct {
		name        string
		description string
		wantErr     bool
	}{
		{name: "twenty words", description: twentyWords},
		{name: "twenty-one words", description: twentyWords + " thêm", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := geminiServerWithText(t, `{"description":`+strconv.Quote(test.description)+`}`, nil)
			defer server.Close()
			provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

			description, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
			if test.wantErr {
				var failure *ProviderFailure
				if description != "" || !errors.Is(err, ErrProvider) ||
					!errors.As(err, &failure) || failure.Code != FailureCodeTooManyWords {
					t.Fatalf("Describe() = %q, %v; want %q rejection", description, err, FailureCodeTooManyWords)
				}
				return
			}
			if err != nil || description != test.description {
				t.Fatalf("Describe() = %q, %v", description, err)
			}
		})
	}
}

func TestGeminiVoteParsesAndValidatesCandidate(t *testing.T) {
	t.Run("valid candidate", func(t *testing.T) {
		server := geminiServerWithText(t, `{"target_id":"actor-2"}`, nil)
		defer server.Close()
		provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

		target, err := provider.Vote(context.Background(), VoteInput{
			Input:        Input{BotID: "bot-1", Word: "mặt trời"},
			CandidateIDs: []game.ActorID{"actor-2", "actor-3"},
		})
		if err != nil || target != "actor-2" {
			t.Fatalf("Vote() = %q, %v", target, err)
		}
	})

	t.Run("invalid candidate", func(t *testing.T) {
		server := geminiServerWithText(t, `{"target_id":"actor-9"}`, nil)
		defer server.Close()
		provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

		target, err := provider.Vote(context.Background(), VoteInput{
			Input:        Input{BotID: "bot-1", Word: "mặt trời"},
			CandidateIDs: []game.ActorID{"actor-2"},
		})
		if target != "" || !errors.Is(err, ErrProvider) {
			t.Fatalf("Vote() = %q, %v; want provider error for invalid target", target, err)
		}
	})
}

func TestGeminiRetriesInvalidVoteTargetOnce(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			writeGeminiResponse(writer, `{"target_id":"Bot 2"}`)
			return
		}
		writeGeminiResponse(writer, `{"target_id":"actor-2"}`)
	}))
	defer server.Close()
	provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

	target, err := provider.Vote(context.Background(), VoteInput{
		CandidateIDs: []game.ActorID{"actor-2"},
	})
	if err != nil || target != "actor-2" || requests != 2 {
		t.Fatalf("Vote() = %q, %v after %d requests; want actor-2 after one retry", target, err, requests)
	}
}

func TestGeminiVotePromptIncludesOnlyCandidatesAndPublicInputs(t *testing.T) {
	const apiKey = "test-api-key"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		payload := decodeGeminiRequest(t, request)
		userPrompt := payload.Contents[0].Parts[0].Text
		systemPrompt := payload.SystemInstruction.Parts[0].Text
		for _, want := range []string{"own_word", "mặt trời", "candidate_ids", "actor-2", "actor-3"} {
			if !strings.Contains(userPrompt, want) {
				t.Errorf("vote prompt does not contain %q: %s", want, userPrompt)
			}
		}
		for _, want := range []string{
			"including the human player",
			"using the same evidence",
			"Do not protect the human player",
		} {
			if !strings.Contains(systemPrompt, want) {
				t.Errorf("system prompt does not contain %q: %s", want, systemPrompt)
			}
		}
		for _, forbidden := range []string{"secret-other-word", "assigned_role", "spy"} {
			if strings.Contains(strings.ToLower(userPrompt), forbidden) {
				t.Errorf("vote prompt contains forbidden value %q: %s", forbidden, userPrompt)
			}
		}
		target := payload.GenerationConfig.ResponseSchema.Properties["target_id"]
		if target.Type != "STRING" || !slices.Equal(target.Enum, []string{"actor-2", "actor-3"}) {
			t.Errorf("vote response schema = %+v; want candidates as enum", target)
		}
		writeGeminiResponse(writer, `{"target_id":"actor-2"}`)
	}))
	defer server.Close()
	provider := mustTestGemini(t, apiKey, server.URL, time.Second)

	_, err := provider.Vote(context.Background(), VoteInput{
		Input:        Input{BotID: "bot-1", Word: "mặt trời"},
		CandidateIDs: []game.ActorID{"actor-2", "actor-3"},
	})
	if err != nil {
		t.Fatalf("Vote() error = %v", err)
	}
}

func TestGeminiMapsTimeoutAndRateLimitToErrProvider(t *testing.T) {
	t.Run("timeout", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			time.Sleep(100 * time.Millisecond)
		}))
		defer server.Close()
		provider := mustTestGemini(t, "test-api-key", server.URL, 10*time.Millisecond)

		_, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
		if !errors.Is(err, ErrProvider) || !strings.Contains(err.Error(), "timed out") {
			t.Fatalf("Describe() error = %v; want timeout provider error", err)
		}
	})

	t.Run("rate limit", func(t *testing.T) {
		requests := 0
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			requests++
			writer.WriteHeader(http.StatusTooManyRequests)
			_, _ = writer.Write([]byte(`{"error":"test-api-key"}`))
		}))
		defer server.Close()
		provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

		_, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
		if !errors.Is(err, ErrProvider) || !strings.Contains(err.Error(), "429") {
			t.Fatalf("Describe() error = %v; want rate-limit provider error", err)
		}
		if strings.Contains(err.Error(), "test-api-key") {
			t.Fatalf("error contains API key: %v", err)
		}
		var failure *ProviderFailure
		if !errors.As(err, &failure) || !failure.Retryable {
			t.Fatalf("provider failure = %v; want retryable rate-limit error", err)
		}
		if requests != geminiMaxAttempts {
			t.Fatalf("Gemini requests = %d, want %d attempts", requests, geminiMaxAttempts)
		}
	})
}

func TestGeminiRetriesTemporaryHTTPFailuresOnce(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			writer.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writeGeminiResponse(writer, `{"description":"A valid clue."}`)
	}))
	defer server.Close()
	provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

	description, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
	if err != nil || description != "A valid clue." {
		t.Fatalf("Describe() = %q, %v; want successful retry", description, err)
	}
	if requests != 2 {
		t.Fatalf("Gemini requests = %d, want exactly one retry", requests)
	}
}

func TestGeminiReportsSafeRateLimitDiagnostics(t *testing.T) {
	for _, test := range []struct {
		name       string
		body       string
		retryAfter string
		quota      bool
		delay      time.Duration
		reason     string
	}{
		{
			name: "quota and structured retry delay",
			body: `{"error":{"message":"test-api-key private-word","details":[
				{"@type":"type.googleapis.com/google.rpc.QuotaFailure","violations":[{"quotaId":"private-project","description":"private-word"}]},
				{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":"45.5s"}]}}`,
			quota: true, delay: 45500 * time.Millisecond, reason: "Gemini quota exceeded",
		},
		{
			name:       "long Retry-After without structured diagnostics",
			body:       `{"error":{"message":"test-api-key private-word"}}`,
			retryAfter: "60", delay: time.Minute, reason: "Gemini rate limit exceeded",
		},
		{
			name:       "longer header wins",
			body:       `{"error":{"details":[{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":"31s"}]}}`,
			retryAfter: "60", delay: time.Minute, reason: "Gemini rate limit exceeded",
		},
		{
			name:       "malformed diagnostics",
			body:       `{"error":"test-api-key private-word"}`,
			retryAfter: "31", delay: 31 * time.Second, reason: "diagnostic response was malformed",
		},
		{
			name:       "oversized diagnostics",
			body:       strings.Repeat("private-word", maxGeminiErrorResponse),
			retryAfter: "31", delay: 31 * time.Second, reason: "diagnostic response exceeded size limit",
		},
		{
			name:       "invalid retry info",
			body:       `{"error":{"details":[{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":"private-word"}]}}`,
			retryAfter: "31", delay: 31 * time.Second, reason: "retry delay was invalid",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				requests++
				if test.retryAfter != "" {
					writer.Header().Set("Retry-After", test.retryAfter)
				}
				writer.WriteHeader(http.StatusTooManyRequests)
				_, _ = writer.Write([]byte(test.body))
			}))
			defer server.Close()
			provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

			description, err := provider.Describe(context.Background(), Input{Word: "private-word"})
			var failure *ProviderFailure
			if description != "" || !errors.Is(err, ErrProvider) || !errors.As(err, &failure) {
				t.Fatalf("Describe() = %q, %v; want provider failure", description, err)
			}
			if failure.HTTPStatus != 429 || failure.QuotaExceeded != test.quota ||
				failure.RetryAfter != test.delay || !strings.Contains(failure.Reason, test.reason) {
				t.Fatalf("failure = %+v; want quota %t, delay %s, reason %q",
					failure, test.quota, test.delay, test.reason)
			}
			for _, secret := range []string{"test-api-key", "private-word", "private-project"} {
				if strings.Contains(err.Error(), secret) {
					t.Fatalf("provider error exposed private details: %v", err)
				}
			}
			if requests != 1 {
				t.Fatalf("requests = %d; must not retry before a delay above 30 seconds", requests)
			}
		})
	}
}

func TestGeminiHonorsStructuredRetryDelay(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			writer.WriteHeader(http.StatusTooManyRequests)
			_, _ = writer.Write([]byte(`{"error":{"details":[{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":"1.1s"}]}}`))
			return
		}
		writeGeminiResponse(writer, `{"description":"A valid clue."}`)
	}))
	defer server.Close()
	provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)
	start := time.Now()
	description, err := provider.Describe(context.Background(), Input{Word: "private-word"})
	if err != nil || description != "A valid clue." || requests != 2 {
		t.Fatalf("Describe() = %q, %v, requests %d; want successful retry", description, err, requests)
	}
	if time.Since(start) < 1100*time.Millisecond {
		t.Fatal("Gemini retried before its structured retry delay elapsed")
	}
}

func TestGeminiHonorsRetryAfter(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			writer.Header().Set("Retry-After", "0")
			writer.WriteHeader(http.StatusTooManyRequests)
			return
		}
		writeGeminiResponse(writer, `{"description":"A valid clue."}`)
	}))
	defer server.Close()
	provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

	description, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
	if err != nil || description != "A valid clue." {
		t.Fatalf("Describe() = %q, %v; want successful retry", description, err)
	}
	if requests != 2 {
		t.Fatalf("Gemini requests = %d, want exactly one retry", requests)
	}

	if _, shouldRetry := geminiRetryDelayFor("31"); shouldRetry {
		t.Fatal("Retry-After above the 30-second limit should not be retried early")
	}
}

func TestGeminiRetriesTemporaryTransportFailure(t *testing.T) {
	server := geminiServerWithText(t, `{"description":"A valid clue."}`, nil)
	defer server.Close()
	provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)
	var requests atomic.Int32
	provider.client.Transport = roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		if requests.Add(1) == 1 {
			return nil, errors.New("temporary network failure")
		}
		return http.DefaultTransport.RoundTrip(request)
	})

	description, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
	if err != nil || description != "A valid clue." {
		t.Fatalf("Describe() = %q, %v; want successful retry", description, err)
	}
	if requests.Load() != 2 {
		t.Fatalf("Gemini transport attempts = %d, want exactly one retry", requests.Load())
	}
}

func TestGeminiLimitsConcurrentRequests(t *testing.T) {
	var active, peak atomic.Int32
	releaseRequests := make(chan struct{})
	twoRequestsActive := make(chan struct{})
	var arrived sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		current := active.Add(1)
		for {
			maximum := peak.Load()
			if current <= maximum || peak.CompareAndSwap(maximum, current) {
				break
			}
		}
		if current == geminiMaxConcurrency {
			arrived.Do(func() { close(twoRequestsActive) })
		}
		<-releaseRequests
		active.Add(-1)
		writeGeminiResponse(writer, `{"description":"A valid clue."}`)
	}))
	defer server.Close()
	provider := mustTestGemini(t, "test-api-key", server.URL, 3*time.Second)

	const callers = 6
	var wait sync.WaitGroup
	errorsByCall := make(chan error, callers)
	for range callers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
			errorsByCall <- err
		}()
	}

	select {
	case <-twoRequestsActive:
	case <-time.After(2 * time.Second):
		close(releaseRequests)
		t.Fatal("Gemini did not start two concurrent requests")
	}
	close(releaseRequests)
	wait.Wait()
	close(errorsByCall)
	for err := range errorsByCall {
		if err != nil {
			t.Errorf("Describe() error = %v", err)
		}
	}
	if peak.Load() != geminiMaxConcurrency {
		t.Fatalf("peak concurrent requests = %d, want %d", peak.Load(), geminiMaxConcurrency)
	}
}

func TestGeminiPacesRequestsIncludingRetries(t *testing.T) {
	var arrivals []time.Time
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		arrivals = append(arrivals, time.Now())
		if len(arrivals) == 1 {
			writer.Header().Set("Retry-After", "0")
			writer.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writeGeminiResponse(writer, `{"description":"A valid clue."}`)
	}))
	defer server.Close()
	provider, err := NewGemini("test-key", "", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	provider.interval = 40 * time.Millisecond
	for range 2 {
		if _, err := provider.Describe(context.Background(), Input{Word: "sun"}); err != nil {
			t.Fatal(err)
		}
	}
	if len(arrivals) != 3 {
		t.Fatalf("requests = %d; want two descriptions and one retry", len(arrivals))
	}
	for index := 1; index < len(arrivals); index++ {
		if arrivals[index].Sub(arrivals[index-1]) < 35*time.Millisecond {
			t.Fatal("requests or retries bypassed the rate limiter")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := provider.Describe(ctx, Input{Word: "sun"}); err == nil {
		t.Fatal("canceled request unexpectedly succeeded")
	}
	if len(arrivals) != 3 {
		t.Fatal("canceled waiter consumed an upstream request")
	}
}

func TestGeminiSharesCooldownAcrossBotsAndManualRetries(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		writer.Header().Set("Retry-After", "31")
		writer.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	provider, err := NewGemini("test-key", "", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	provider.interval = time.Millisecond
	var callers sync.WaitGroup
	for range 7 {
		callers.Add(1)
		go func() {
			defer callers.Done()
			_, err := provider.Describe(context.Background(), Input{Word: "sun"})
			var failure *ProviderFailure
			if !errors.As(err, &failure) || failure.HTTPStatus != 429 || failure.RetryAfter <= 0 {
				t.Errorf("error = %v; want safe 429 with remaining cooldown", err)
			}
		}()
	}
	callers.Wait()
	_, _ = provider.Describe(context.Background(), Input{Word: "sun"})
	if requests.Load() != 1 {
		t.Fatalf("upstream requests = %d; want one request, not a retry storm", requests.Load())
	}
	provider.mu.Lock()
	provider.cooldownUntil = time.Now().Add(-time.Second)
	provider.mu.Unlock()
	_, _ = provider.Describe(context.Background(), Input{Word: "sun"})
	if requests.Load() != 2 {
		t.Fatalf("upstream requests = %d; want retry allowed after cooldown expires", requests.Load())
	}
}

func TestGeminiRepeatedRateLimitsPauseInsteadOfRetryingEveryBot(t *testing.T) {
	provider, err := NewGemini("test-key", "", "https://example.test")
	if err != nil {
		t.Fatal(err)
	}
	first := providerStatusFailure(429)
	if delay := provider.rateLimited(first, time.Second); delay != 30*time.Second {
		t.Fatalf("first delay = %s; want conservative shared cooldown", delay)
	}
	second := providerStatusFailure(429)
	if delay := provider.rateLimited(second, time.Second); delay != time.Minute || provider.paused == nil {
		t.Fatalf("second delay = %s; want provider-wide pause", delay)
	}
}

func TestGeminiDoesNotRetryNonRetryableHTTPFailures(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		writer.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

	_, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
	var failure *ProviderFailure
	if !errors.Is(err, ErrProvider) || !errors.As(err, &failure) {
		t.Fatalf("Describe() error = %v; want provider failure", err)
	}
	if failure.HTTPStatus != http.StatusNotFound || failure.Retryable {
		t.Fatalf("provider failure = %+v; want non-retryable 404", failure)
	}
	if requests != 1 {
		t.Fatalf("Gemini requests = %d, want no retry", requests)
	}
}

func TestGeminiMapsMalformedAndEmptyResponsesToErrProvider(t *testing.T) {
	for _, test := range []struct {
		name          string
		body          string
		generatedText bool
	}{
		{name: "malformed provider response", body: `not-json`},
		{name: "no candidates", body: `{"candidates":[]}`},
		{name: "empty provider output", body: `{"candidates":[{"content":{"parts":[{"text":"  "}]}}]}`},
		{name: "malformed generated JSON", body: `{"description":`, generatedText: true},
		{name: "empty generated output", body: `{"description":""}`, generatedText: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var rawBody *string
			if !test.generatedText {
				rawBody = &test.body
			}
			server := geminiServerWithText(t, test.body, rawBody)
			defer server.Close()
			provider := mustTestGemini(t, "test-api-key", server.URL, time.Second)

			_, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
			if !errors.Is(err, ErrProvider) {
				t.Fatalf("Describe() error = %v; want ErrProvider", err)
			}
		})
	}
}

func TestGeminiNeverIncludesKeyInRequestURLOrError(t *testing.T) {
	const apiKey = "test-api-key"
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assertGeminiRequest(t, request, apiKey)
		writer.WriteHeader(http.StatusInternalServerError)
		_, _ = writer.Write([]byte(apiKey))
	}))
	defer server.Close()
	provider := mustTestGemini(t, apiKey, server.URL, time.Second)

	_, err := provider.Describe(context.Background(), Input{Word: "mặt trời"})
	if !errors.Is(err, ErrProvider) {
		t.Fatalf("Describe() error = %v; want ErrProvider", err)
	}
	if strings.Contains(err.Error(), apiKey) {
		t.Fatalf("error contains API key: %v", err)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (roundTripper roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTripper(request)
}

func mustTestGemini(t *testing.T, apiKey, baseURL string, timeout time.Duration) *Gemini {
	t.Helper()
	provider, err := newGemini(apiKey, "", baseURL, timeout)
	if err != nil {
		t.Fatalf("newGemini() error = %v", err)
	}
	return provider
}

func geminiServerWithText(t *testing.T, text string, rawBody *string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		if rawBody != nil {
			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte(*rawBody))
			return
		}
		writeGeminiResponse(writer, text)
	}))
}

func geminiServerWithTexts(t *testing.T, texts []string, calls *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		index := int(calls.Add(1)) - 1
		writeGeminiResponse(writer, texts[min(index, len(texts)-1)])
	}))
}

func writeGeminiResponse(writer http.ResponseWriter, text string) {
	writer.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(writer).Encode(map[string]any{
		"candidates": []any{
			map[string]any{
				"content": map[string]any{
					"parts": []any{map[string]string{"text": text}},
				},
			},
		},
	})
}

func decodeGeminiRequest(t *testing.T, request *http.Request) geminiRequest {
	t.Helper()
	var payload geminiRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	return payload
}

func assertGeminiRequest(t *testing.T, request *http.Request, apiKey string) {
	t.Helper()
	if request.Method != http.MethodPost {
		t.Errorf("request method = %s, want POST", request.Method)
	}
	if request.Header.Get("x-goog-api-key") != apiKey {
		t.Errorf("x-goog-api-key = %q, want configured key", request.Header.Get("x-goog-api-key"))
	}
	if strings.Contains(request.URL.String(), apiKey) {
		t.Errorf("request URL contains API key: %q", request.URL.String())
	}
}
