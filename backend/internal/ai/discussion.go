package ai

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/teq-khanhcat/wits/backend/internal/game"
	"golang.org/x/text/unicode/norm"
)

// ErrStatementDisclosure marks a statement that contains the bot's secret word.
var ErrStatementDisclosure = errors.New("statement contains the bot's secret word")

const (
	quoteMarks = "\"“”„‟«»‘’‚‛'「」『』"
	// Longer tokens cannot be expected to fit next to a reason in a statement.
	maxQuotableRunes = 100
)

// StatementProposal is a bot's untrusted discussion turn. BuildStatement
// verifies it and produces the public text.
type StatementProposal struct {
	SuspectID game.ActorID
	Quote     string
	Reason    string
}

type DiscussInput struct {
	Input
	SuspectIDs []game.ActorID
}

// BuildStatement checks a proposal against the public history available to the
// bot. It cannot verify the meaning of the free-text reason.
func BuildStatement(input DiscussInput, proposal StatementProposal) (string, error) {
	if proposal.SuspectID == input.BotID || !slices.Contains(input.SuspectIDs, proposal.SuspectID) {
		return "", errors.New("statement suspect is not allowed")
	}
	quote := strings.TrimSpace(norm.NFC.String(proposal.Quote))
	reason := strings.TrimSpace(norm.NFC.String(proposal.Reason))
	if reason == "" {
		return "", errors.New("statement reason is empty")
	}
	if strings.ContainsAny(reason, quoteMarks) {
		return "", errors.New("statement reason contains quotation marks")
	}

	var clues []string
	for _, description := range input.Descriptions {
		if description.ActorID == proposal.SuspectID {
			clues = append(clues, norm.NFC.String(description.Text))
		}
	}
	text := reason
	switch {
	case quote == "":
		if hasQuotableText(clues, input.Word) {
			return "", errors.New("statement is missing a quote from the suspect")
		}
	case !hasLetterOrDigit(quote) || !slices.ContainsFunc(clues, func(clue string) bool {
		return containsWholeWords(clue, quote)
	}):
		return "", errors.New("statement quote is not in the suspect's public descriptions")
	default:
		text = fmt.Sprintf("“%s” – %s", quote, reason)
	}

	if utf8.RuneCountInString(text) > game.MaxStatementRunes {
		return "", errors.New("statement is too long")
	}
	if strings.ContainsFunc(text, func(character rune) bool {
		return unicode.IsControl(character) || unicode.In(character, unicode.Zl, unicode.Zp)
	}) {
		return "", errors.New("statement contains a control character")
	}
	if ContainsSecretWord(text, input.Word) {
		return "", ErrStatementDisclosure
	}
	return text, nil
}

func hasQuotableText(clues []string, word string) bool {
	for _, clue := range clues {
		for _, token := range strings.Fields(clue) {
			if hasLetterOrDigit(token) &&
				utf8.RuneCountInString(token) <= maxQuotableRunes &&
				!strings.ContainsFunc(token, unicode.IsControl) &&
				!ContainsSecretWord(token, word) {
				return true
			}
		}
	}
	return false
}

func hasLetterOrDigit(value string) bool {
	return strings.ContainsFunc(value, func(character rune) bool {
		return unicode.IsLetter(character) || unicode.IsDigit(character)
	})
}

// containsWholeWords finds phrase in text, ignoring case, without cutting a word.
func containsWholeWords(text, phrase string) bool {
	haystack := []rune(strings.ToLower(text))
	needle := []rune(strings.ToLower(phrase))
	for start := 0; start+len(needle) <= len(haystack); start++ {
		end := start + len(needle)
		if slices.Equal(haystack[start:end], needle) &&
			(start == 0 || !isWordRune(haystack[start-1])) &&
			(end == len(haystack) || !isWordRune(haystack[end])) {
			return true
		}
	}
	return false
}

func isWordRune(character rune) bool {
	return unicode.IsLetter(character) || unicode.IsDigit(character) || unicode.IsMark(character)
}
