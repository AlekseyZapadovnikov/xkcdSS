package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"yadro.com/course/api/core"
	"yadro.com/course/api/mocks"
)

// TestHandleWords_Success тестирует успешную нормализацию слов
func TestHandleWords_Success(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	server := createTestServer(t, mockUC)

	expectedResult := core.WordsResult{
		Words: []string{"test", "word"},
		Total: 2,
	}
	mockUC.EXPECT().Words(mock.Anything, "test phrase").Return(expectedResult, nil)

	req := httptest.NewRequest("GET", "/api/words?phrase=test+phrase", nil)
	w := httptest.NewRecorder()

	server.handleWords(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp wordsResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Words) != 2 {
		t.Errorf("expected 2 words, got %d", len(resp.Words))
	}
	if resp.Total != 2 {
		t.Errorf("expected total 2, got %d", resp.Total)
	}
}

// TestHandleWords_MissingPhrase тестирует отсутствие обязательного параметра phrase
func TestHandleWords_MissingPhrase(t *testing.T) {
	t.Parallel()
	server := createTestServer(t, nil)
	req := httptest.NewRequest("GET", "/api/words", nil)
	w := httptest.NewRecorder()

	server.handleWords(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp errorResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Error != "phrase is required" {
		t.Errorf("expected error 'phrase is required', got '%s'", resp.Error)
	}
}

// TestHandleWords_PhraseTooLong тестирует слишком длинную фразу
func TestHandleWords_PhraseTooLong(t *testing.T) {
	t.Parallel()
	server := createTestServer(t, nil)
	// Создаём строку длиным 4097 символов (превышает maxPhraseSize=4096)
	longPhrase := "a"
	for i := 0; i < 4097; i++ {
		longPhrase += "a"
	}
	req := httptest.NewRequest("GET", "/api/words?phrase="+longPhrase, nil)
	w := httptest.NewRecorder()

	server.handleWords(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestHandleWords_UseCaseError тестирует ошибки из use case
func TestHandleWords_UseCaseError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{
			name:       "bad arguments",
			err:        core.ErrBadArguments,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "upstream canceled",
			err:        core.ErrUpstreamCanceled,
			wantStatus: http.StatusBadGateway,
		},
		{
			name:       "context deadline exceeded",
			err:        context.DeadlineExceeded,
			wantStatus: http.StatusGatewayTimeout,
		},
		{
			name:       "internal error",
			err:        errors.New("some internal error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockUC := mocks.NewMockUserUseCase(t)
			mockUC.EXPECT().Words(mock.Anything, "test").Return(core.WordsResult{}, tt.err)
			server := createTestServer(t, mockUC)

			req := httptest.NewRequest("GET", "/api/words?phrase=test", nil)
			w := httptest.NewRecorder()

			server.handleWords(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

// TestHandleWords_EmptyResult тестирует пустой результат
func TestHandleWords_EmptyResult(t *testing.T) {
	t.Parallel()
	mockUC := mocks.NewMockUserUseCase(t)
	server := createTestServer(t, mockUC)

	expectedResult := core.WordsResult{
		Words: []string{},
		Total: 0,
	}
	mockUC.EXPECT().Words(mock.Anything, "empty").Return(expectedResult, nil)

	req := httptest.NewRequest("GET", "/api/words?phrase=empty", nil)
	w := httptest.NewRecorder()

	server.handleWords(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp wordsResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Words) != 0 {
		t.Errorf("expected 0 words, got %d", len(resp.Words))
	}
	if resp.Total != 0 {
		t.Errorf("expected total 0, got %d", resp.Total)
	}
}
