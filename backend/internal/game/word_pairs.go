package game

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed word-pairs.json
var embeddedWordPairs []byte

type WordPartOfSpeech string

const (
	WordPartOfSpeechNoun WordPartOfSpeech = "noun"
	WordPartOfSpeechVerb WordPartOfSpeech = "verb"
)

type WordPair struct {
	ID           string           `json:"id"`
	Topic        string           `json:"topic"`
	PartOfSpeech WordPartOfSpeech `json:"partOfSpeech"`
	WordA        string           `json:"wordA"`
	WordB        string           `json:"wordB"`
}

type WordPairSource interface {
	Load() ([]WordPair, error)
}

type EmbeddedWordPairSource struct{}

func (EmbeddedWordPairSource) Load() ([]WordPair, error) {
	var pairs []WordPair
	if err := json.Unmarshal(embeddedWordPairs, &pairs); err != nil {
		return nil, fmt.Errorf("decode embedded word pairs: %w", err)
	}
	if err := ValidateWordPairs(pairs); err != nil {
		return nil, fmt.Errorf("validate embedded word pairs: %w", err)
	}
	return pairs, nil
}

type RandomIndex interface {
	Intn(n int) int
}

type WordAssignment struct {
	Pair         WordPair
	CivilianWord string
	SpyWord      string
}

func ValidateWordPairs(pairs []WordPair) error {
	if len(pairs) == 0 {
		return fmt.Errorf("word-pair dataset must not be empty")
	}

	ids := make(map[string]struct{}, len(pairs))
	uniquePairs := make(map[string]struct{}, len(pairs))
	for index, pair := range pairs {
		id := normalizeWordPairValue(pair.ID)
		if id == "" {
			return fmt.Errorf("word pair at index %d has an empty ID", index)
		}
		if _, exists := ids[id]; exists {
			return fmt.Errorf("duplicate word-pair ID %q", pair.ID)
		}
		ids[id] = struct{}{}

		if strings.TrimSpace(pair.Topic) == "" {
			return fmt.Errorf("word pair %q has an empty topic", pair.ID)
		}
		if pair.PartOfSpeech != WordPartOfSpeechNoun && pair.PartOfSpeech != WordPartOfSpeechVerb {
			return fmt.Errorf("word pair %q has unsupported part of speech %q", pair.ID, pair.PartOfSpeech)
		}
		wordA := normalizeWordPairValue(pair.WordA)
		wordB := normalizeWordPairValue(pair.WordB)
		if wordA == "" || wordB == "" {
			return fmt.Errorf("word pair %q must have two non-empty words", pair.ID)
		}
		if wordA == wordB {
			return fmt.Errorf("word pair %q contains identical words", pair.ID)
		}
		if wordA > wordB {
			wordA, wordB = wordB, wordA
		}
		key := wordA + "\x00" + wordB
		if _, exists := uniquePairs[key]; exists {
			return fmt.Errorf("duplicate word pair %q and %q", pair.WordA, pair.WordB)
		}
		uniquePairs[key] = struct{}{}
	}

	return nil
}

func normalizeWordPairValue(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func SelectWordAssignment(
	source WordPairSource,
	usedPairIDs []string,
	random RandomIndex,
) (WordAssignment, error) {
	if source == nil {
		return WordAssignment{}, fmt.Errorf("word-pair source must not be nil")
	}
	if random == nil {
		return WordAssignment{}, fmt.Errorf("random index source must not be nil")
	}

	pairs, err := source.Load()
	if err != nil {
		return WordAssignment{}, fmt.Errorf("load word pairs: %w", err)
	}
	if err := ValidateWordPairs(pairs); err != nil {
		return WordAssignment{}, fmt.Errorf("validate word pairs: %w", err)
	}

	used := make(map[string]struct{}, len(usedPairIDs))
	for _, id := range usedPairIDs {
		used[normalizeWordPairValue(id)] = struct{}{}
	}
	available := make([]WordPair, 0, len(pairs))
	for _, pair := range pairs {
		if _, exists := used[normalizeWordPairValue(pair.ID)]; !exists {
			available = append(available, pair)
		}
	}
	if len(available) == 0 {
		available = pairs
	}

	pairIndex := random.Intn(len(available))
	if pairIndex < 0 || pairIndex >= len(available) {
		return WordAssignment{}, fmt.Errorf("random pair index %d is out of range", pairIndex)
	}
	wordIndex := random.Intn(2)
	if wordIndex < 0 || wordIndex >= 2 {
		return WordAssignment{}, fmt.Errorf("random spy-word index %d is out of range", wordIndex)
	}

	pair := available[pairIndex]
	assignment := WordAssignment{Pair: pair}
	if wordIndex == 0 {
		assignment.CivilianWord = pair.WordA
		assignment.SpyWord = pair.WordB
	} else {
		assignment.CivilianWord = pair.WordB
		assignment.SpyWord = pair.WordA
	}
	return assignment, nil
}
