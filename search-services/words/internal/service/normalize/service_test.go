package normalize

import (
	"context"
	"testing"
)

// TestNormalize_EmptyString тестирует пустую строку
func TestNormalize_EmptyString(t *testing.T) {
	t.Parallel()
	svc := NewService()
	ctx := context.Background()
	phrase := ""

	result, err := svc.Normalize(ctx, phrase)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty result, got %v", result)
	}
}

// TestNormalize_WhitespaceOnly тестирует строку только из пробелов
func TestNormalize_WhitespaceOnly(t *testing.T) {
	t.Parallel()
	svc := NewService()
	ctx := context.Background()
	phrase := "   \t\n  "

	result, err := svc.Normalize(ctx, phrase)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty result, got %v", result)
	}
}

// TestNormalize_SingleWord тестирует одно слово
func TestNormalize_SingleWord(t *testing.T) {
	t.Parallel()
	svc := NewService()
	ctx := context.Background()
	phrase := "running"

	result, err := svc.Normalize(ctx, phrase)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if len(result) != 1 {
		t.Errorf("expected 1 word, got %d", len(result))
	}
	if result[0] != "run" {
		t.Errorf("expected 'run', got '%s'", result[0])
	}
}

// TestNormalize_MultipleWords тестирует несколько слов
func TestNormalize_MultipleWords(t *testing.T) {
	t.Parallel()
	svc := NewService()
	ctx := context.Background()
	phrase := "running jumping"

	result, err := svc.Normalize(ctx, phrase)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 words, got %d: %v", len(result), result)
	}
}

// TestNormalize_StopWords тестирует удаление стоп-слов
func TestNormalize_StopWords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		phrase   string
		expected []string
	}{
		{
			name:     "common stop words",
			phrase:   "the and a an",
			expected: []string{},
		},
		{
			name:     "mixed stop words and normal words",
			phrase:   "the cat and dog",
			expected: []string{"cat", "dog"},
		},
		{
			name:     "stop words at beginning",
			phrase:   "the quick brown",
			expected: []string{"quick", "brown"},
		},
		{
			name:     "stop words at end",
			phrase:   "quick brown the",
			expected: []string{"quick", "brown"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := NewService()
			ctx := context.Background()

			result, err := svc.Normalize(ctx, tt.phrase)

			if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d words, got %d: %v", len(tt.expected), len(result), result)
			}
			for i, word := range tt.expected {
				if i >= len(result) || result[i] != word {
					t.Errorf("expected '%s' at position %d, got '%s'", word, i, getResultAt(result, i))
				}
			}
		})
	}
}

// TestNormalize_Deduplication тестирует удаление дубликатов
func TestNormalize_Deduplication(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		phrase   string
		expected []string
	}{
		{
			name:     "exact duplicates",
			phrase:   "cat cat dog",
			expected: []string{"cat", "dog"},
		},
		{
			name:     "case insensitive duplicates",
			phrase:   "Cat CAT dog",
			expected: []string{"cat", "dog"},
		},
		{
			name:     "stemmed duplicates",
			phrase:   "running run jump",
			expected: []string{"run", "jump"},
		},
		{
			name:     "multiple duplicates",
			phrase:   "the the cat cat cat dog",
			expected: []string{"cat", "dog"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := NewService()
			ctx := context.Background()

			result, err := svc.Normalize(ctx, tt.phrase)

			if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d words, got %d: %v", len(tt.expected), len(result), result)
			}
			for i, word := range tt.expected {
				if i >= len(result) || result[i] != word {
					t.Errorf("expected '%s' at position %d, got '%s'", word, i, getResultAt(result, i))
				}
			}
		})
	}
}

// TestNormalize_Stemming тестирует стемминг слов
func TestNormalize_Stemming(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"running", "running", "run"},
		{"jumped", "jumped", "jump"},
		{"quickly", "quickly", "quick"},
		{"cats", "cats", "cat"},
		{"dogs", "dogs", "dog"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := NewService()
			ctx := context.Background()

			result, err := svc.Normalize(ctx, tt.input)

			if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if len(result) != 1 {
				t.Errorf("expected 1 word, got %d: %v", len(result), result)
			}
			if result[0] != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result[0])
			}
		})
	}
}

// TestNormalize_Numbers тестирует обработку цифр
func TestNormalize_Numbers(t *testing.T) {
	t.Parallel()
	svc := NewService()
	ctx := context.Background()
	phrase := "xkcd123 hello456 world"

	result, err := svc.Normalize(ctx, phrase)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if len(result) != 3 {
		t.Errorf("expected 3 tokens, got %d: %v", len(result), result)
	}
}

// TestNormalize_SpecialCharacters тестирует разделение по специальным символам
func TestNormalize_SpecialCharacters(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		phrase   string
		expected []string
	}{
		{
			name:     "commas and spaces",
			phrase:   "hello, world, test",
			expected: []string{"hello", "world", "test"},
		},
		{
			name:     "hyphens",
			phrase:   "hello-world test",
			expected: []string{"hello", "world", "test"},
		},
		{
			name:     "multiple separators",
			phrase:   "hello,world!test;planet",
			expected: []string{"hello", "world", "test", "planet"},
		},
		{
			name:     "dots",
			phrase:   "dr. mr. ms",
			expected: []string{"dr", "mr", "ms"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := NewService()
			ctx := context.Background()

			result, err := svc.Normalize(ctx, tt.phrase)

			if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d words, got %d: %v", len(tt.expected), len(result), result)
			}
		})
	}
}

// TestNormalize_CaseInsensitive тестирует приведение к нижнему регистру
func TestNormalize_CaseInsensitive(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		phrase   string
		expected []string
	}{
		{
			name:     "all uppercase",
			phrase:   "HELLO WORLD",
			expected: []string{"hello", "world"},
		},
		{
			name:     "mixed case",
			phrase:   "HeLLo WoRLd",
			expected: []string{"hello", "world"},
		},
		{
			name:     "title case",
			phrase:   "Hello World",
			expected: []string{"hello", "world"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := NewService()
			ctx := context.Background()

			result, err := svc.Normalize(ctx, tt.phrase)

			if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d words, got %d: %v", len(tt.expected), len(result), result)
			}
			for i, word := range tt.expected {
				if i >= len(result) || result[i] != word {
					t.Errorf("expected '%s' at position %d, got '%s'", word, i, getResultAt(result, i))
				}
			}
		})
	}
}

// TestNormalize_RealWorld тестирует реальные фразы
func TestNormalize_RealWorld(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		phrase   string
		expected []string
	}{
		{
			name:     "xkcd comic search",
			phrase:   "a computer science comic",
			expected: []string{"comput", "scienc", "comic"},
		},
		{
			name:     "programming phrase",
			phrase:   "the quick brown fox jumps over the lazy dog",
			expected: []string{"quick", "brown", "fox", "jump", "lazi", "dog"},
		},
		{
			name:     "technical terms",
			phrase:   "machine learning and artificial intelligence",
			expected: []string{"machin", "learn", "artifici", "intellig"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := NewService()
			ctx := context.Background()

			result, err := svc.Normalize(ctx, tt.phrase)

			if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d words, got %d: %v", len(tt.expected), len(result), result)
			}
			for i, word := range tt.expected {
				if i >= len(result) || result[i] != word {
					t.Errorf("expected '%s' at position %d, got '%s'", word, i, getResultAt(result, i))
				}
			}
		})
	}
}

// TestNormalize_ContextNil тестирует с nil контекстом
func TestNormalize_ContextNil(t *testing.T) {
	t.Parallel()
	svc := NewService()

	result, err := svc.Normalize(nil, "hello world")

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 words, got %d: %v", len(result), result)
	}
}

// TestNormalize_NewService тестирует создание сервиса
func TestNewService(t *testing.T) {
	t.Parallel()
	svc := NewService()

	if svc == nil {
		t.Error("expected non-nil service")
	}
}

// getResultAt безопасно получает элемент по индексу
func getResultAt(result []string, i int) string {
	if i < len(result) {
		return result[i]
	}
	return ""
}
