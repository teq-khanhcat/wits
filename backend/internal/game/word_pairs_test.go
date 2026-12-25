package game

import (
	"errors"
	"strings"
	"testing"
)

type testWordPairSource struct {
	pairs []WordPair
	err   error
}

func (source testWordPairSource) Load() ([]WordPair, error) {
	return source.pairs, source.err
}

type testRandomIndex struct {
	values []int
	calls  int
}

func (random *testRandomIndex) Intn(n int) int {
	value := random.values[random.calls]
	random.calls++
	return value
}

func TestEmbeddedWordPairSourceLoadsValidDataset(t *testing.T) {
	pairs, err := (EmbeddedWordPairSource{}).Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(pairs) != 200 {
		t.Fatalf("Load() returned %d pairs, want 200", len(pairs))
	}
	counts := map[WordPartOfSpeech]int{}
	for _, pair := range pairs {
		counts[pair.PartOfSpeech]++
	}
	if counts[WordPartOfSpeechNoun] != 141 || counts[WordPartOfSpeechVerb] != 59 {
		t.Fatalf(
			"part-of-speech counts = noun:%d verb:%d, want noun:141 verb:59",
			counts[WordPartOfSpeechNoun],
			counts[WordPartOfSpeechVerb],
		)
	}
}

func TestValidateWordPairs(t *testing.T) {
	tests := []struct {
		name    string
		pairs   []WordPair
		wantErr string
	}{
		{name: "empty dataset", wantErr: "must not be empty"},
		{
			name: "duplicate IDs",
			pairs: []WordPair{
				{ID: "pair-1", Topic: "Chủ đề", PartOfSpeech: WordPartOfSpeechNoun, WordA: "mèo", WordB: "hổ"},
				{ID: "PAIR-1", Topic: "Chủ đề", PartOfSpeech: WordPartOfSpeechNoun, WordA: "chó", WordB: "sói"},
			},
			wantErr: "duplicate word-pair ID",
		},
		{
			name: "identical words ignoring case and spaces",
			pairs: []WordPair{
				{ID: "pair-1", Topic: "Chủ đề", PartOfSpeech: WordPartOfSpeechNoun, WordA: " Mèo ", WordB: "mÈo"},
			},
			wantErr: "identical words",
		},
		{
			name: "duplicate pair ignoring order",
			pairs: []WordPair{
				{ID: "pair-1", Topic: "Chủ đề", PartOfSpeech: WordPartOfSpeechNoun, WordA: "mèo", WordB: "hổ"},
				{ID: "pair-2", Topic: "Chủ đề khác", PartOfSpeech: WordPartOfSpeechNoun, WordA: " HỔ ", WordB: "MÈO"},
			},
			wantErr: "duplicate word pair",
		},
		{
			name: "unsupported part of speech",
			pairs: []WordPair{
				{ID: "pair-1", Topic: "Chủ đề", PartOfSpeech: "adjective", WordA: "mèo", WordB: "hổ"},
			},
			wantErr: "unsupported part of speech",
		},
		{
			name: "valid pair",
			pairs: []WordPair{
				{ID: "pair-1", Topic: "Chủ đề", PartOfSpeech: WordPartOfSpeechNoun, WordA: "mèo", WordB: "hổ"},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateWordPairs(test.pairs)
			if test.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateWordPairs() error = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("ValidateWordPairs() error = %v, want error containing %q", err, test.wantErr)
			}
		})
	}
}

func TestSelectWordAssignmentAvoidsUsedPairsUntilAllAreUsed(t *testing.T) {
	pairs := []WordPair{
		{ID: "pair-1", Topic: "Động vật", PartOfSpeech: WordPartOfSpeechNoun, WordA: "mèo", WordB: "hổ"},
		{ID: "pair-2", Topic: "Đồ ăn", PartOfSpeech: WordPartOfSpeechNoun, WordA: "phở", WordB: "bún"},
	}
	source := testWordPairSource{pairs: pairs}
	random := &testRandomIndex{values: []int{0, 1, 0, 0}}

	first, err := SelectWordAssignment(source, []string{"pair-1"}, random)
	if err != nil {
		t.Fatalf("SelectWordAssignment() error = %v", err)
	}
	if first.Pair.ID != "pair-2" || first.CivilianWord != "bún" || first.SpyWord != "phở" {
		t.Fatalf("first assignment = %+v", first)
	}

	second, err := SelectWordAssignment(source, []string{"pair-1", "pair-2"}, random)
	if err != nil {
		t.Fatalf("SelectWordAssignment() after exhaustion error = %v", err)
	}
	if second.Pair.ID != "pair-1" || second.CivilianWord != "mèo" || second.SpyWord != "hổ" {
		t.Fatalf("assignment after all pairs were used = %+v", second)
	}
}

func TestSelectWordAssignmentErrorsDoNotReturnAssignment(t *testing.T) {
	sourceErr := errors.New("catalog unavailable")
	tests := []struct {
		name   string
		source WordPairSource
		random RandomIndex
	}{
		{
			name:   "source failure",
			source: testWordPairSource{err: sourceErr},
			random: &testRandomIndex{},
		},
		{
			name:   "invalid source data",
			source: testWordPairSource{pairs: []WordPair{}},
			random: &testRandomIndex{},
		},
		{
			name:   "invalid random pair index",
			source: testWordPairSource{pairs: []WordPair{{ID: "pair-1", Topic: "Chủ đề", PartOfSpeech: WordPartOfSpeechNoun, WordA: "mèo", WordB: "hổ"}}},
			random: &testRandomIndex{values: []int{1}},
		},
		{
			name:   "invalid random spy-word index",
			source: testWordPairSource{pairs: []WordPair{{ID: "pair-1", Topic: "Chủ đề", PartOfSpeech: WordPartOfSpeechNoun, WordA: "mèo", WordB: "hổ"}}},
			random: &testRandomIndex{values: []int{0, 2}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assignment, err := SelectWordAssignment(test.source, nil, test.random)
			if err == nil {
				t.Fatal("SelectWordAssignment() error = nil, want error")
			}
			if assignment != (WordAssignment{}) {
				t.Fatalf("assignment on error = %+v, want zero value", assignment)
			}
		})
	}

	_, err := SelectWordAssignment(testWordPairSource{err: sourceErr}, nil, &testRandomIndex{})
	if !errors.Is(err, sourceErr) {
		t.Fatalf("wrapped source error = %v, want %v", err, sourceErr)
	}
}

func TestSelectedAssignmentCreatesGameWithFourSpiesAndMatchingSecrets(t *testing.T) {
	assignment, err := SelectWordAssignment(
		testWordPairSource{pairs: []WordPair{{ID: "pair-1", Topic: "Động vật", PartOfSpeech: WordPartOfSpeechNoun, WordA: "mèo", WordB: "hổ"}}},
		nil,
		&testRandomIndex{values: []int{0, 0}},
	)
	if err != nil {
		t.Fatalf("SelectWordAssignment() error = %v", err)
	}

	state, err := CreateGameState(CreateGameInput{
		Actors:           testActors,
		SpyActorIDs:      testSpyActorIDs,
		CivilianWord:     assignment.CivilianWord,
		SpyWord:          assignment.SpyWord,
		DescriptionOrder: testActorIDs,
	})
	if err != nil {
		t.Fatalf("CreateGameState() error = %v", err)
	}

	spyCount := 0
	for _, actorID := range testActorIDs {
		secret := state.Secrets[actorID]
		if secret.Role == RoleSpy {
			spyCount++
			if secret.Word != assignment.SpyWord {
				t.Errorf("spy word = %q, want %q", secret.Word, assignment.SpyWord)
			}
		} else if secret.Role != RoleCivilian || secret.Word != assignment.CivilianWord {
			t.Errorf("civilian secret for %q = %+v", actorID, secret)
		}
	}
	if spyCount != SpyCount {
		t.Fatalf("spy count = %d, want %d", spyCount, SpyCount)
	}
}
