package normalize

import (
	"context"
	"strings"
	"unicode"

	"github.com/kljensen/snowball/english"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Normalize(_ context.Context, phrase string) ([]string, error) {
	tokens := tokenize(phrase)
	if len(tokens) == 0 {
		return []string{}, nil
	}

	normalized := make([]string, 0, len(tokens))
	seen := make(map[string]struct{}, len(tokens))

	for _, token := range tokens {
		word, ok := normalizeToken(token)
		if !ok {
			continue
		}

		if _, exists := seen[word]; exists {
			continue
		}

		seen[word] = struct{}{}
		normalized = append(normalized, word)
	}

	return normalized, nil
}

func normalizeToken(token string) (string, bool) {
	word := strings.ToLower(strings.TrimSpace(token))
	if word == "" {
		return "", false
	}

	if english.IsStopWord(word) {
		return "", false
	}

	stemmed := english.Stem(word, true)
	if stemmed == "" {
		return "", false
	}

	if english.IsStopWord(stemmed) {
		return "", false
	}

	return stemmed, true
}

func tokenize(phrase string) []string {
	return strings.FieldsFunc(phrase, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}
